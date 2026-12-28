package sky

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
)

// 星と星座のデータは d3-celestial（BSD-3-Clause, data/LICENSE-d3-celestial）に由来する。
var (
	//go:embed data/stars.json
	starsJSON []byte
	//go:embed data/constellations.json
	constellationsJSON []byte
	//go:embed data/landscape.png
	landscapePNG []byte
)

// star は [赤経, 赤緯, 等級, 色指数 B-V] の順に並ぶ。
type star [4]float64

func (s star) position() Equatorial { return Equatorial{RA: s[0], Dec: s[1]} }
func (s star) magnitude() float64   { return s[2] }
func (s star) colorIndex() float64  { return s[3] }

// constellation は星座の名前と、星を結ぶ折れ線。点は [赤経, 赤緯]。
// 表示したい星座は data/constellations.json を編集して増減できる。
type constellation struct {
	Name  string         `json:"name"`
	Lines [][][2]float64 `json:"lines"`
}

func loadStars() ([]star, error) {
	var stars []star
	if err := json.Unmarshal(starsJSON, &stars); err != nil {
		return nil, fmt.Errorf("stars.json: %w", err)
	}
	return stars, nil
}

func loadConstellations() ([]constellation, error) {
	var list []constellation
	if err := json.Unmarshal(constellationsJSON, &list); err != nil {
		return nil, fmt.Errorf("constellations.json: %w", err)
	}
	return list, nil
}

// loadLandscape は山と木々の透過画像を返す。左端が北、下端が地平線。
func loadLandscape() (image.Image, error) {
	img, err := png.Decode(bytes.NewReader(landscapePNG))
	if err != nil {
		return nil, fmt.Errorf("landscape.png: %w", err)
	}
	return img, nil
}
