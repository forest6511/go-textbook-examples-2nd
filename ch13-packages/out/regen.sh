#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
set -euo pipefail
cd "$(dirname "$0")/.."
out="$PWD/out"
goroot="$(go env GOROOT)"

save() { fold -s -w 69 | sed 's/ *$//' | expand -t 8 >"$out/$1.txt"; }
go run ./cmd/pricetag | save pricetag
for n in 1 2; do go run "./exercises/ex$n" | save "ex$n"; done
(cd external && go run .) | save external
# 1行目と2行目はファイルの置き場所なので省く
(cd oldstyle && go fix -diff ./... || true) | tail -n +3 | save fix

# わざと失敗する例。失敗しなかったら止める
work="$(mktemp -d)"
for dir in broken/*/; do
  name="$(basename "$dir")"
  if (cd "$dir" && go build -o "$work/$name" .) >"$work/$name.log" 2>&1; then
    echo "$name がエラーにならなかった" >&2
    exit 1
  fi
  # Go の置き場所は環境で変わるので GOROOT と書く
  sed "s|$goroot|GOROOT|" "$work/$name.log" | save "broken-$name"
done
