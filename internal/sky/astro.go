// Package sky は、指定した日時と場所から見える夜空を 360 度のパノラマ画像として描く。
package sky

import (
	"math"
	"time"
)

// Observer は観測地点。緯度は北、経度は東を正とする（度）。
type Observer struct {
	Lat, Lon float64
}

// Equatorial は赤道座標（度）。
type Equatorial struct {
	RA, Dec float64
}

// Horizontal は地平座標（度）。Az は北を 0、東を 90 とする。
type Horizontal struct {
	Alt, Az float64
}

func rad(d float64) float64 { return d * math.Pi / 180 }
func deg(r float64) float64 { return r * 180 / math.Pi }

func wrap360(d float64) float64 {
	d = math.Mod(d, 360)
	if d < 0 {
		d += 360
	}
	return d
}

// daysSinceJ2000 は 2000-01-01 12:00 UT からの経過日数を返す。
func daysSinceJ2000(t time.Time) float64 {
	return t.Sub(time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)).Hours() / 24
}

// SiderealTime は地方恒星時（度）を返す。
func (o Observer) SiderealTime(t time.Time) float64 {
	return wrap360(280.46061837 + 360.98564736629*daysSinceJ2000(t) + o.Lon)
}

// Horizontal は赤道座標を、恒星時 lst（度）における地平座標へ変換する。
func (o Observer) Horizontal(eq Equatorial, lst float64) Horizontal {
	sinH, cosH := math.Sincos(rad(lst - eq.RA))
	sinD, cosD := math.Sincos(rad(eq.Dec))
	sinL, cosL := math.Sincos(rad(o.Lat))
	alt := math.Asin(sinD*sinL + cosD*cosL*cosH)
	az := math.Atan2(-cosD*sinH, sinD*cosL-cosD*sinL*cosH)
	return Horizontal{Alt: deg(alt), Az: wrap360(deg(az))}
}

// Equatorial は Horizontal の逆変換。
func (o Observer) Equatorial(h Horizontal, lst float64) Equatorial {
	sinA, cosA := math.Sincos(rad(h.Az))
	sinH, cosH := math.Sincos(rad(h.Alt))
	sinL, cosL := math.Sincos(rad(o.Lat))
	dec := math.Asin(sinH*sinL + cosH*cosL*cosA)
	ha := math.Atan2(-cosH*sinA, sinH*cosL-cosH*sinL*cosA)
	return Equatorial{RA: wrap360(lst - deg(ha)), Dec: deg(dec)}
}

// eclipticToEquatorial は黄道座標（度）を赤道座標へ変換する。
func eclipticToEquatorial(lon, lat float64) Equatorial {
	const obliquity = 23.439
	sinE, cosE := math.Sincos(rad(obliquity))
	sinLon, cosLon := math.Sincos(rad(lon))
	sinLat, cosLat := math.Sincos(rad(lat))
	ra := math.Atan2(sinLon*cosLat*cosE-sinLat*sinE, cosLon*cosLat)
	dec := math.Asin(sinLat*cosE + cosLat*sinE*sinLon)
	return Equatorial{RA: wrap360(deg(ra)), Dec: deg(dec)}
}

// Sun は太陽の位置を返す。誤差はおよそ 0.01 度。
func Sun(t time.Time) Equatorial {
	d := daysSinceJ2000(t)
	g := rad(357.529 + 0.98560028*d)
	lon := 280.459 + 0.98564736*d + 1.915*math.Sin(g) + 0.020*math.Sin(2*g)
	return eclipticToEquatorial(lon, 0)
}

// Moon は観測地点から見た月の位置を返す。
// 天体暦（Astronomical Almanac）の略算式で、誤差はおよそ 0.3 度。
func (o Observer) Moon(t time.Time) Horizontal {
	T := daysSinceJ2000(t) / 36525
	sin := func(a, b float64) float64 { return math.Sin(rad(a + b*T)) }
	cos := func(a, b float64) float64 { return math.Cos(rad(a + b*T)) }

	lon := 218.32 + 481267.881*T +
		6.29*sin(135.0, 477198.87) - 1.27*sin(259.3, -413335.36) +
		0.66*sin(235.7, 890534.22) + 0.21*sin(269.9, 954397.74) -
		0.19*sin(357.5, 35999.05) - 0.11*sin(186.5, 966404.03)
	lat := 5.13*sin(93.3, 483202.02) + 0.28*sin(228.2, 960400.89) -
		0.28*sin(318.3, 6003.15) - 0.17*sin(217.6, -407332.21)
	parallax := 0.9508 + 0.0518*cos(135.0, 477198.87) + 0.0095*cos(259.3, -413335.36) +
		0.0078*cos(235.7, 890534.22) + 0.0028*cos(269.9, 954397.74)

	h := o.Horizontal(eclipticToEquatorial(lon, lat), o.SiderealTime(t))
	h.Alt -= parallax * math.Cos(rad(h.Alt)) // 地球の中心ではなく地表から見る分の補正
	return h
}

// vector は地平座標の単位ベクトル（東, 北, 天頂）。
func (h Horizontal) vector() vec {
	sinAz, cosAz := math.Sincos(rad(h.Az))
	sinAlt, cosAlt := math.Sincos(rad(h.Alt))
	return vec{cosAlt * sinAz, cosAlt * cosAz, sinAlt}
}

type vec struct{ x, y, z float64 }

func (a vec) dot(b vec) float64   { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec) scale(k float64) vec { return vec{a.x * k, a.y * k, a.z * k} }
func (a vec) add(b vec) vec       { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec) cross(b vec) vec     { return vec{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x} }
func (a vec) unit() vec           { return a.scale(1 / math.Sqrt(a.dot(a))) }
