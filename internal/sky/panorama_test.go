package sky

import (
	"testing"
	"time"
)

// 月がほぼ天頂にあると横へ大きく引き伸ばされるが、画像の外へはみ出さない。
func TestDrawMoonNearZenith(t *testing.T) {
	at := time.Date(2026, 12, 28, 23, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	o := Observer{Lat: 6.88, Lon: -146.90}
	if alt := o.Moon(at).Alt; alt < 89.9 {
		t.Fatalf("月の高度 = %.2f, 天頂付近を想定", alt)
	}
	drawMoon(make(canvas, width*height), o, at)
}
