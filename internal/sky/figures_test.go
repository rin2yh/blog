package sky

import (
	"slices"
	"testing"
	"time"
)

func TestFiguresFollowSeasons(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	tests := []struct {
		at      time.Time
		visible []string
		hidden  []string
	}{
		{time.Date(2026, 12, 28, 23, 0, 0, 0, jst), []string{"オリオン座", "冬の大三角", "北斗七星"}, []string{"ヘルクレス座", "さそり座"}},
		{time.Date(2026, 5, 10, 21, 0, 0, 0, jst), []string{"北斗七星", "ヘルクレス座", "しし座"}, []string{"オリオン座", "冬の大三角"}},
	}
	for _, tt := range tests {
		t.Run(tt.at.Format("2006-01-02"), func(t *testing.T) {
			figures, err := Figures(tokyo, tt.at)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, f := range figures {
				names = append(names, f.Name)
			}
			for _, name := range tt.visible {
				if !slices.Contains(names, name) {
					t.Errorf("%s が見えるはずです: %v", name, names)
				}
			}
			for _, name := range tt.hidden {
				if slices.Contains(names, name) {
					t.Errorf("%s は地平線の下のはずです: %v", name, names)
				}
			}
		})
	}
}

// 真北をまたぐ星座の yaw が、-180 と 180 の両端に分かれない。
func TestFiguresAreContinuousAcrossNorth(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	figures, err := Figures(tokyo, time.Date(2026, 12, 28, 23, 0, 0, 0, jst))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(figures, func(f Figure) bool { return f.Name == "こぐま座" })
	if i < 0 {
		t.Fatal("こぐま座が見えるはずです")
	}
	var yaws []float64
	for _, line := range figures[i].Lines {
		for _, p := range line {
			yaws = append(yaws, p[0])
		}
	}
	if width := slices.Max(yaws) - slices.Min(yaws); width > 30 {
		t.Errorf("こぐま座の横幅 = %.2f 度: %v", width, yaws)
	}
}
