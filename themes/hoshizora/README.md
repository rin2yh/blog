# hoshizora

星空のテーマ。トップページの夜空は一枚絵に見えて、つかむと 360 度回り、触れたあたりの星座が浮かび上がる。

`theme = ['hoshizora', 'stack-liquid-glass']` のように重ねて使う。このテーマは見た目だけを持ち、検索、OGP 画像、リンクカード、目次、共有ボタンは stack-liquid-glass のものを引き継ぐ。

## どこを直すか

| 変えたいもの | 場所 |
| - | - |
| 色、文字の大きさ、余白 | `assets/css/hoshizora.css`（冒頭の変数） |
| 最初に見える向き、画角 | `assets/js/sky.js` |
| 表示する星座 | `internal/sky/data/constellations.json` を編集して空を描き直す |
| 流星の数、速さ、降る間隔 | `assets/js/contributions.js` |
| カテゴリの星の色 | `assets/css/hoshizora.css` の `.star--<カテゴリ名>` |

## 空を描き直す

```sh
mise run sky                                  # 2026-12-28 23:00 の東京
go run ./cmd/sky -at 2027-04-01T21:00         # 日時を変える
```

`assets/sky/` の画像と星座の線が書き換わる。星、月、天の川の位置は計算した実際のもの。6 等星より暗い星と天の川の濃淡、月の大きさは演出で、山と木々は `internal/sky/data/landscape.png` の固定素材。

## GitHub Contributions

トップページの記事一覧の下に、GitHub の草を星に見立てて並べる。画面に入ると流星群が降り、通った日に星が灯る。

データは `data/contributions.json` で、CI がビルドのたびに `cmd/contributions` で作る（リポジトリには含めない）。手元で見るときは `mise run contributions` で取得する。ファイルがなければ、この欄は出ない。毎日の定期デプロイで取得に失敗したときは、デプロイを止めて前日の表示を残す。

## OGP 画像

`params.ogp.skyFrom` 以降の日付の記事は `assets/sky/ogp.jpg` にタイトルを載せる。差し替えると共有済みの記事の画像も変わるため、空を描き直してもこの 1 枚は書き換えない。

## 同梱しているもの

- `assets/js/vendor/photo-sphere-viewer.js`, `assets/css/photo-sphere-viewer.css`: [Photo Sphere Viewer](https://photo-sphere-viewer.js.org/)（MIT）。更新は `mise run sky:viewer`
- `assets/fonts/zen-kurenaido-subset.woff2`: [Zen Kurenaido](https://github.com/googlefonts/zen-kurenaido)（OFL）。サイト名と見出しで使う文字だけを含む。見出しに新しい漢字や英字を足すときは作り直す
