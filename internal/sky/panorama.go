package sky

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"
)

// パノラマは正距円筒図法。左端が北、中央が南、上端が天頂。
const (
	width  = 4096
	height = width / 2
	ppd    = width / 360.0 // 1 度あたりのピクセル数
)

// rgb は明るさに比例する（ガンマ補正前の）色。
type rgb struct{ r, g, b float64 }

func (c rgb) scale(k float64) rgb { return rgb{c.r * k, c.g * k, c.b * k} }
func (c rgb) add(d rgb) rgb       { return rgb{c.r + d.r, c.g + d.g, c.b + d.b} }

type canvas []rgb

func at(h Horizontal) (x, y float64) { return h.Az * ppd, (90 - h.Alt) * ppd }

// stretchAt は高度 alt での横への引き伸ばし。天頂に近いほど大きくなるため、上限を設ける。
func stretchAt(alt float64) float64 { return 1 / math.Max(math.Cos(rad(alt)), 0.02) }

// glow は天球上で丸く見える光を足す。sigma は広がり（度）。
func (c canvas) glow(h Horizontal, col rgb, sigma float64) {
	cx, cy := at(h)
	stretch := stretchAt(h.Alt)
	ry := sigma * ppd * 4
	rx := math.Min(ry*stretch, width/2)
	for y := int(cy - ry); y <= int(cy+ry); y++ {
		if y < 0 || y >= height/2 {
			continue
		}
		for x := int(cx - rx); x <= int(cx+rx); x++ {
			dx := (float64(x) + 0.5 - cx) / stretch / ppd / sigma
			dy := (float64(y) + 0.5 - cy) / ppd / sigma
			i := y*width + (x+width)%width
			c[i] = c[i].add(col.scale(math.Exp(-(dx*dx + dy*dy) / 2)))
		}
	}
}

// Render は時刻 t に o から見える空と、山と湖の風景を描く。
func Render(o Observer, t time.Time) (*image.NRGBA, error) {
	stars, err := loadStars()
	if err != nil {
		return nil, err
	}
	landscape, err := loadLandscape()
	if err != nil {
		return nil, err
	}

	c := make(canvas, width*height)
	lst := o.SiderealTime(t)
	drawBackground(c, o, lst)
	drawFaintStars(c)
	for _, s := range stars {
		drawStar(c, o.Horizontal(s.position(), lst), s)
	}
	drawMoon(c, o, t)

	img := c.develop()
	b := landscape.Bounds()
	draw.Draw(img, image.Rect(0, height/2-b.Dy(), width, height/2), landscape, b.Min, draw.Over)
	drawLake(img)
	return img, nil
}

// parallel は行ごとの処理を CPU の数だけ並行に実行する。
func parallel(rows int, f func(y int)) {
	var wg sync.WaitGroup
	n := runtime.GOMAXPROCS(0)
	for w := range n {
		wg.Go(func() {
			for y := w; y < rows; y += n {
				f(y)
			}
		})
	}
	wg.Wait()
}

// drawBackground は地平線に向かって明るくなる夜空と天の川を描く。
func drawBackground(c canvas, o Observer, lst float64) {
	parallel(height/2, func(y int) {
		alt := 90 - (float64(y)+0.5)/ppd
		haze, horizon := math.Exp(-alt/18), math.Exp(-alt/6.4)
		base := rgb{
			0.0020 + 0.010*haze + 0.030*horizon,
			0.0045 + 0.024*haze + 0.044*horizon,
			0.0150 + 0.056*haze + 0.060*horizon,
		}
		for x := range width {
			eq := o.Equatorial(Horizontal{Alt: alt, Az: (float64(x) + 0.5) / ppd}, lst)
			c[y*width+x] = base.add(milkyWay(eq))
		}
	})
}

// milkyWay は天の川の明るさを返す。位置は実際の銀河面、濃淡の模様は演出。
func milkyWay(eq Equatorial) rgb {
	const poleRA, poleDec, centerRA, centerDec = 192.859, 27.128, 266.405, -28.936
	v := Horizontal{Alt: eq.Dec, Az: eq.RA}.vector()
	distance := math.Asin(v.dot(Horizontal{Alt: poleDec, Az: poleRA}.vector())) // 銀河面からの角度
	if math.Abs(distance) > 0.9 {
		return rgb{}
	}
	toCenter := v.dot(Horizontal{Alt: centerDec, Az: centerRA}.vector())
	clouds := noise(v.scale(5), 6)
	detail := noise(v.scale(14).add(vec{7, 3, 1}), 5)
	dust := smoothstep(0.44, 0.70, noise(v.scale(8).add(vec{3, 9, 5}), 6)) * gauss(distance, 0.14)

	m := 0.34 * (1 + 0.5*toCenter) * gauss(distance, 0.28)
	m *= (0.15 + 3*clouds*clouds) * (0.45 + 1.1*detail) * (1 - 0.85*dust)
	return rgb{0.098, 0.110, 0.172}.scale(m)
}

// drawFaintStars は 6 等星より暗い星をまばらに散らす（位置は演出）。
func drawFaintStars(c canvas) {
	r := rand.New(rand.NewPCG(20261228, 1))
	for range 9000 {
		h := Horizontal{Alt: deg(math.Asin(r.Float64())), Az: r.Float64() * 360}
		c.glow(h, starColor(r.Float64()*1.4).scale(0.05+0.16*math.Pow(r.Float64(), 3)), 0.045)
	}
}

func drawStar(c canvas, h Horizontal, s star) {
	if h.Alt < -1 {
		return
	}
	col, m := starColor(s.colorIndex()), s.magnitude()
	if m > 3.4 {
		c.glow(h, col.scale(1.75*math.Pow(1.95, 3.4-m)+0.12), 0.06)
		return
	}
	power := math.Pow(2.1, 2-m) // 2 等星を 1 とした強さ
	c.glow(h, col.scale(4.2*power+1.6), 0.08+0.04*math.Min(power, 3.2))
	c.glow(h, col.scale(0.24*power+0.08), 0.4)
	c.glow(h, col.scale(0.028*power+0.006), 1.3)
}

// starColor は色指数 B-V を色へ変換する。小さいほど青く、大きいほど赤い。
func starColor(bv float64) rgb {
	return rgb{
		0.78 + 0.42*smoothstep(-0.1, 1.3, bv),
		0.90 + 0.06*smoothstep(-0.1, 0.6, bv) - 0.14*smoothstep(0.8, 1.7, bv),
		1.25 - 0.72*smoothstep(0, 1.6, bv),
	}
}

// drawMoon は月を満ち欠けつきで描く。見やすさのため実際の約 6 倍の大きさにしている。
func drawMoon(c canvas, o Observer, t time.Time) {
	const radius = 1.6
	moon := o.Moon(t)
	if moon.Alt < -radius {
		return
	}
	c.glow(moon, rgb{0.75, 0.88, 1.15}.scale(0.16), 3.2)
	c.glow(moon, rgb{0.75, 0.88, 1.15}.scale(0.05), 9)

	m := moon.vector()
	right := vec{m.y, -m.x, 0}.unit() // 月から見て画面の右
	up := right.cross(m)
	sun := o.Horizontal(Sun(t), o.SiderealTime(t)).vector()

	cx, cy := at(moon)
	stretch := stretchAt(moon.Alt)
	r := radius * ppd
	for y := int(cy - r); y <= int(cy+r); y++ {
		if y < 0 || y >= height/2 {
			continue
		}
		for x := int(cx - r*stretch); x <= int(cx+r*stretch); x++ {
			u, v := (float64(x)+0.5-cx)/r/stretch, (cy-float64(y)-0.5)/r
			d := math.Hypot(u, v)
			if d >= 1 {
				continue
			}
			// 月面の法線と太陽の向きから、照らされている側を決める
			n := right.scale(u).add(up.scale(v)).add(m.scale(-math.Sqrt(1 - d*d)))
			lit := smoothstep(-0.05, 0.35, n.dot(sun))
			maria := smoothstep(0.30, 0.68, noise(vec{u*1.9 + 5, v*1.9 + 9, 2.5}, 5))
			i := y*width + (x+width)%width
			edge := smoothstep(1, 0.93, d)
			c[i] = c[i].scale(1 - edge*lit).add(rgb{0.98, 1, 1.04}.scale(edge * lit * (0.45 + 0.85*maria)))
		}
	}
}

// develop は明るさを画面の色へ変換する。
func (c canvas) develop() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	tone := func(v float64) uint8 {
		v *= 1.75
		v *= (1 + v*0.25) / (1 + v*0.9) // 明るい星の白飛びをなだらかに抑える
		return uint8(math.Min(math.Pow(v, 1/2.2), 1)*255 + 0.5)
	}
	parallel(height/2, func(y int) {
		for x := range width {
			p := c[y*width+x]
			img.SetNRGBA(x, y, color.NRGBA{tone(p.r), tone(p.g), tone(p.b), 255})
		}
	})
	return img
}

// drawLake は地平線より上の景色を反転し、揺らぎを加えて暗く映す。
func drawLake(img *image.NRGBA) {
	const samples = 9
	water := rgb{5, 9, 23}
	parallel(height/2, func(row int) {
		depth := (float64(row) + 0.5) / ppd // 水平線から下への角度
		fade := math.Exp(-depth / 11)
		for x := range width {
			v := Horizontal{Alt: -depth, Az: float64(x) / ppd}.vector()
			// 水面までの距離に応じて波を細かくする
			p := v.scale(1 / math.Max(-v.z, 0.004))
			ripple := noise(vec{p.x * 1.5, p.y * 1.5, 0}, 4) - 0.5
			var sum rgb
			for s := range samples {
				spread := (float64(s)/(samples-1) - 0.5) * 0.35
				src := height/2 - 1 - int((depth*(1+spread)+ripple*1.4)*ppd)
				src = min(max(src, 0), height/2-1)
				q := img.NRGBAAt((x+int(ripple*10)+width)%width, src)
				sum = sum.add(rgb{float64(q.R), float64(q.G), float64(q.B)})
			}
			col := sum.scale(0.82 * fade / samples).add(water.scale(1 - 0.82*fade))
			img.SetNRGBA(x, height/2+row, color.NRGBA{uint8(col.r), uint8(col.g), uint8(col.b), 255})
		}
	})
}

func gauss(x, sigma float64) float64 { return math.Exp(-x * x / (sigma * sigma)) }

func smoothstep(from, to, x float64) float64 {
	x = math.Min(math.Max((x-from)/(to-from), 0), 1)
	return x * x * (3 - 2*x)
}

// noise は 0〜1 のなめらかな乱数を、細かさを変えて octaves 回重ねたもの。
func noise(p vec, octaves int) float64 {
	sum, amp, total := 0.0, 0.5, 0.0
	for range octaves {
		sum += amp * valueNoise(p)
		total += amp
		p, amp = p.scale(2.03).add(vec{1.7, 9.2, 5.3}), amp/2
	}
	return sum / total
}

func valueNoise(p vec) float64 {
	x, y, z := math.Floor(p.x), math.Floor(p.y), math.Floor(p.z)
	u, v, w := smoothstep(0, 1, p.x-x), smoothstep(0, 1, p.y-y), smoothstep(0, 1, p.z-z)
	corner := func(dx, dy, dz float64) float64 {
		h := uint32(int32(x+dx))*374761393 + uint32(int32(y+dy))*668265263 + uint32(int32(z+dz))*2147483647
		h = (h ^ h>>13) * 1274126177
		return float64(h^h>>16) / math.MaxUint32
	}
	lerp := func(a, b, t float64) float64 { return a + (b-a)*t }
	front := lerp(lerp(corner(0, 0, 0), corner(1, 0, 0), u), lerp(corner(0, 1, 0), corner(1, 1, 0), u), v)
	back := lerp(lerp(corner(0, 0, 1), corner(1, 0, 1), u), lerp(corner(0, 1, 1), corner(1, 1, 1), u), v)
	return lerp(front, back, w)
}
