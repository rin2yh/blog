// contributions は GitHub のコントリビューションの件数を取得し、トップページの
// 流星群が灯す星のデータとして書き出す。
//
//	GITHUB_TOKEN=... go run ./cmd/contributions
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	defaultEndpoint = "https://api.github.com/graphql"
	dateLayout      = "2006-01-02"
	query           = `query($login: String!) {
  user(login: $login) {
    contributionsCollection {
      contributionCalendar {
        totalContributions
        weeks { contributionDays { date contributionCount contributionLevel } }
      }
    }
  }
}`
)

// levels は GitHub の草の濃さに対応する。
var levels = map[string]int{
	"NONE":            0,
	"FIRST_QUARTILE":  1,
	"SECOND_QUARTILE": 2,
	"THIRD_QUARTILE":  3,
	"FOURTH_QUARTILE": 4,
}

// calendar はテーマが読むデータ。Days は Start から 1 日ずつ並ぶ。
type calendar struct {
	User  string   `json:"user"`
	Total int      `json:"total"`
	Start string   `json:"start"` // YYYY-MM-DD
	Days  [][2]int `json:"days"`  // 件数と、0〜4 の濃さ
}

type response struct {
	Data struct {
		User *struct {
			ContributionsCollection struct {
				ContributionCalendar struct {
					TotalContributions int
					Weeks              []struct {
						ContributionDays []struct {
							Date              string
							ContributionCount int
							ContributionLevel string
						}
					}
				}
			}
		}
	}
	Errors []struct{ Message string }
}

func main() {
	user := flag.String("user", "rin2yh", "GitHub のユーザー名")
	out := flag.String("out", "data/contributions.json", "書き出すファイル")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := run(ctx, defaultEndpoint, os.Getenv("GITHUB_TOKEN"), *user, *out); err != nil {
		fmt.Fprintln(os.Stderr, "contributions:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, endpoint, token, user, out string) error {
	if token == "" {
		return errors.New("GITHUB_TOKEN を設定してください")
	}
	body, err := fetch(ctx, endpoint, token, user)
	if err != nil {
		return err
	}
	c, err := parse(user, body)
	if err != nil {
		return err
	}
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %d 日分、%d 件\n", out, len(c.Days), c.Total)
	return nil
}

func fetch(ctx context.Context, endpoint, token, user string) ([]byte, error) {
	payload, err := json.Marshal(map[string]any{
		"query":     query,
		"variables": map[string]string{"login": user},
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API が %s を返しました", res.Status)
	}
	return io.ReadAll(res.Body)
}

// parse は週ごとの応答を日の並びに直す。テーマは日付を Start からの日数で数えるため、
// 抜けや重なりがあればエラーにする。
func parse(user string, body []byte) (calendar, error) {
	var r response
	if err := json.Unmarshal(body, &r); err != nil {
		return calendar{}, err
	}
	if len(r.Errors) > 0 {
		return calendar{}, fmt.Errorf("GitHub API のエラー: %s", r.Errors[0].Message)
	}
	if r.Data.User == nil {
		return calendar{}, fmt.Errorf("ユーザーが見つかりません: %s", user)
	}

	source := r.Data.User.ContributionsCollection.ContributionCalendar
	c := calendar{User: user, Total: source.TotalContributions}
	var next time.Time
	for _, week := range source.Weeks {
		for _, day := range week.ContributionDays {
			date, err := time.Parse(dateLayout, day.Date)
			if err != nil {
				return calendar{}, err
			}
			if c.Start == "" {
				c.Start = day.Date
			} else if !date.Equal(next) {
				return calendar{}, fmt.Errorf("日付が連続していません: %s", day.Date)
			}
			next = date.AddDate(0, 0, 1)

			level, ok := levels[day.ContributionLevel]
			if !ok {
				return calendar{}, fmt.Errorf("未知の濃さです: %q", day.ContributionLevel)
			}
			c.Days = append(c.Days, [2]int{day.ContributionCount, level})
		}
	}
	if len(c.Days) == 0 {
		return calendar{}, errors.New("コントリビューションが空です")
	}
	return c, nil
}
