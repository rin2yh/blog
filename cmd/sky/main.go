// sky は、指定した日時に見える夜空のパノラマ画像と星座の線をテーマの assets へ書き出す。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"time"

	"blog/internal/sky"
)

func main() {
	at := flag.String("at", "2026-12-28T23:00", "日本時間の日時 (YYYY-MM-DDThh:mm)")
	lat := flag.Float64("lat", 35.68, "緯度（北を正とする）")
	lon := flag.Float64("lon", 139.77, "経度（東を正とする）")
	out := flag.String("out", "themes/hoshizora/assets/sky", "出力先のディレクトリ")
	flag.Parse()

	if err := run(*at, sky.Observer{Lat: *lat, Lon: *lon}, *out); err != nil {
		fmt.Fprintln(os.Stderr, "sky:", err)
		os.Exit(1)
	}
}

func run(at string, o sky.Observer, out string) error {
	t, err := time.ParseInLocation("2006-01-02T15:04", at, time.FixedZone("JST", 9*60*60))
	if err != nil {
		return err
	}
	panorama, err := sky.Render(o, t)
	if err != nil {
		return err
	}
	figures, err := sky.Figures(o, t)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := writeJPEG(filepath.Join(out, "panorama.jpg"), panorama); err != nil {
		return err
	}
	// 記事ページの上部と、ビューアが動くまでの背景に使う南の空
	if err := writeJPEG(filepath.Join(out, "band.jpg"), panorama.SubImage(image.Rect(1250, 700, 3450, 1100))); err != nil {
		return err
	}
	data, err := json.Marshal(figures)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "constellations.json"), append(data, '\n'), 0o644)
}

func writeJPEG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 92}); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
