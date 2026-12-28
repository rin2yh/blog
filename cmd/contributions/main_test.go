package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func day(date, count, level string) string {
	return `{"date":"` + date + `","contributionCount":` + count + `,"contributionLevel":"` + level + `"}`
}

// body は週ごとの日の並びから API の応答を作る。
func body(weeks ...string) string {
	for i, w := range weeks {
		weeks[i] = `{"contributionDays":[` + w + `]}`
	}
	return `{"data":{"user":{"contributionsCollection":{"contributionCalendar":{"totalContributions":13,"weeks":[` +
		strings.Join(weeks, ",") + `]}}}}}`
}

func TestRun(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer token" {
			t.Errorf("Authorization = %q", got)
		}
		var req struct{ Variables struct{ Login string } }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Variables.Login != "rin2yh" {
			t.Errorf("login = %q, err = %v", req.Variables.Login, err)
		}
		// 年をまたいでも、週をまたいでも 1 本の並びになること
		io.WriteString(w, body(
			day("2026-12-30", "0", "NONE")+","+day("2026-12-31", "1", "FIRST_QUARTILE"),
			day("2027-01-01", "12", "FOURTH_QUARTILE"),
		))
	}))
	defer srv.Close()

	out := filepath.Join(t.TempDir(), "data", "contributions.json")
	if err := run(t.Context(), srv.URL, "token", "rin2yh", out); err != nil {
		t.Fatalf("run() returned error: %v", err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var got calendar
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	want := calendar{User: "rin2yh", Total: 13, Start: "2026-12-30", Days: [][2]int{{0, 0}, {1, 1}, {12, 4}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("run() mismatch (-want +got):\n%s", diff)
	}
}

// 失敗したときはファイルを残さない。残すと、欠けたデータでトップページが描かれてしまう。
func TestRun_Errors(t *testing.T) {
	tests := []struct {
		name   string
		token  string
		status int
		body   string
	}{
		{"トークンが空", "", 200, body(day("2026-12-30", "0", "NONE"))},
		{"HTTPエラー", "token", 401, `{}`},
		{"GraphQLエラー", "token", 200, `{"data":{"user":null},"errors":[{"message":"rate limited"}]}`},
		{"ユーザーが居ない", "token", 200, `{"data":{"user":null}}`},
		{"日付が飛ぶ", "token", 200, body(day("2026-12-30", "0", "NONE") + "," + day("2027-01-01", "0", "NONE"))},
		{"未知の濃さ", "token", 200, body(day("2026-12-30", "0", "FIFTH_QUARTILE"))},
		{"空", "token", 200, body()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			defer srv.Close()

			out := filepath.Join(t.TempDir(), "contributions.json")
			if err := run(t.Context(), srv.URL, tt.token, "rin2yh", out); err == nil {
				t.Error("run() returned nil error, want error")
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Errorf("ファイルが残っています: %v", err)
			}
		})
	}
}
