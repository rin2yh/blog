package sky

import (
	"math"
	"time"
)

// Figure は画面に線を引く星座。点は [yaw, pitch]（度）で、yaw は南を 0、西を正とする。
// 真北をまたぐ星座でも左右を比べられるよう、yaw は最初の点から ±180 度以内の値にする（±180 を超えることがある）。
type Figure struct {
	Name  string         `json:"name"`
	Lines [][][2]float64 `json:"lines"`
}

// Figures は時刻 t に見えている星座の線を返す。山に隠れた星では線を切る。
func Figures(o Observer, t time.Time) ([]Figure, error) {
	list, err := loadConstellations()
	if err != nil {
		return nil, err
	}
	land, err := loadLandscape()
	if err != nil {
		return nil, err
	}
	b := land.Bounds()
	hidden := func(h Horizontal) bool {
		x, y := at(h)
		row := int(y) - (height/2 - b.Dy())
		if row < 0 {
			return false
		}
		if row >= b.Dy() {
			return true
		}
		_, _, _, alpha := land.At(int(x)%width, b.Min.Y+row).RGBA()
		return alpha > 0x8000
	}

	round := func(v float64) float64 { return math.Round(v*100) / 100 }
	lst := o.SiderealTime(t)
	var figures []Figure
	for _, c := range list {
		f := Figure{Name: c.Name}
		total, visible := 0, 0
		var origin float64 // 最初に見えた点の yaw
		for _, line := range c.Lines {
			var run [][2]float64
			flush := func() {
				if len(run) > 1 {
					f.Lines = append(f.Lines, run)
				}
				run = nil
			}
			for _, p := range line {
				total++
				h := o.Horizontal(Equatorial{RA: p[0], Dec: p[1]}, lst)
				if hidden(h) {
					flush()
					continue
				}
				visible++
				yaw := h.Az - 180
				if visible == 1 {
					origin = yaw
				}
				yaw = origin + wrap360(yaw-origin+180) - 180
				run = append(run, [2]float64{round(yaw), round(h.Alt)})
			}
			flush()
		}
		// 半分以上が隠れている星座は、形が分からないので出さない
		if len(f.Lines) > 0 && visible*2 >= total {
			figures = append(figures, f)
		}
	}
	return figures, nil
}
