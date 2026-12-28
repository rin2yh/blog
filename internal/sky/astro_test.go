package sky

import (
	"math"
	"testing"
	"time"
)

var tokyo = Observer{Lat: 35.68, Lon: 139.77}

func near(t *testing.T, name string, got, want, tolerance float64) {
	t.Helper()
	if diff := math.Abs(math.Remainder(got-want, 360)); diff > tolerance {
		t.Errorf("%s = %.2f, want %.2f (±%.2f)", name, got, want, tolerance)
	}
}

// 期待値は PyEphem 4 で計算した値。
func TestPositions(t *testing.T) {
	sirius := Equatorial{RA: 101.287, Dec: -16.716}
	tests := []struct {
		at                  time.Time
		sidereal            float64
		siriusAlt, siriusAz float64
		moonAlt, moonAz     float64
	}{
		{time.Date(2026, 12, 28, 14, 0, 0, 0, time.UTC), 86.83, 35.73, 162.50, 16.34, 94.29},
		{time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC), 188.07, -6.93, 254.32, -49.35, 66.99},
		{time.Date(2027, 3, 1, 11, 0, 0, 0, time.UTC), 103.80, 37.52, 182.67, -71.33, 70.75},
	}
	for _, tt := range tests {
		t.Run(tt.at.Format("2006-01-02"), func(t *testing.T) {
			lst := tokyo.SiderealTime(tt.at)
			near(t, "恒星時", lst, tt.sidereal, 0.05)

			s := tokyo.Horizontal(sirius, lst)
			near(t, "シリウスの高度", s.Alt, tt.siriusAlt, 0.5)
			near(t, "シリウスの方位", s.Az, tt.siriusAz, 0.5)

			m := tokyo.Moon(tt.at)
			near(t, "月の高度", m.Alt, tt.moonAlt, 0.6)
			near(t, "月の方位", m.Az, tt.moonAz, 1.5)
		})
	}
}

func TestEquatorialIsInverseOfHorizontal(t *testing.T) {
	want := Equatorial{RA: 88.79, Dec: 7.41}
	got := tokyo.Equatorial(tokyo.Horizontal(want, 86.83), 86.83)
	near(t, "赤経", got.RA, want.RA, 1e-6)
	near(t, "赤緯", got.Dec, want.Dec, 1e-6)
}
