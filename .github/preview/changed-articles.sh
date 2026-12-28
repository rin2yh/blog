#!/usr/bin/env bash
#
# 変更された記事ファイル (content/post/**) を slug と Hugo の URL パス /post/<slug>/ に変換する。
# permalink 設定 `post = '/post/:contentbasename/'` (config/_default/permalinks.toml) に依拠する。
#
#   - リーフバンドル content/post/<slug>/index.md -> /post/<slug>/   (親フォルダ名)
#   - 単一ファイル   content/post/2026/foo.md      -> /post/foo/     (拡張子と言語サフィックスを除去)
#   - セクション    _index.md                     -> スキップ
#   - 削除ファイル                                 -> --diff-filter=d で除外
#
# 見た目に関わるファイル (themes, layouts, assets, config) が変わったときは、代表的なページも加える。
#
# 入力: 環境変数 BASE_SHA, HEAD_SHA
# 出力: 標準出力に [{"slug": "<slug>", "url": "/post/<slug>/"}, ...] の JSON 配列 (重複除去済み)
#
set -euo pipefail

: "${BASE_SHA:?BASE_SHA is required}"
: "${HEAD_SHA:?HEAD_SHA is required}"

# 見た目の変更を確認するための代表的なページ
pages='[]'
if ! git diff --quiet "${BASE_SHA}...${HEAD_SHA}" -- themes layouts assets config; then
  pages='[
    {"slug": "page-home", "url": "/"},
    {"slug": "page-article", "url": "/post/tinygo-conf-2026-report/"},
    {"slug": "page-archives", "url": "/page/archives/"},
    {"slug": "page-about", "url": "/page/about/"}
  ]'
fi

# core.quotepath=false: 非ASCIIファイル名が 8 進数エスケープされて出力されるのを防ぐ
git -c core.quotepath=false diff --name-only --diff-filter=d "${BASE_SHA}...${HEAD_SHA}" -- 'content/post/**' \
| while IFS= read -r f; do
    [[ -z "$f" ]] && continue
    base="$(basename "$f")"
    case "$base" in
      _index.md) continue ;;                            # セクションページ (記事一覧) はスキップ
      index.md)  name="$(basename "$(dirname "$f")")" ;; # リーフバンドル -> 親フォルダ名
      *.md)      name="${base%.md}" ;;                  # 単一ファイル -> 拡張子除去 (単一言語サイト)
      *)         continue ;;                            # バンドル内の画像等の非 Markdown はスキップ
    esac
    printf '%s\n' "$name"
  done \
| jq -Rsc --argjson pages "$pages" '$pages + (split("\n") | map(select(length > 0)) | unique | map({slug: ., url: "/post/\(.)/"}))'
