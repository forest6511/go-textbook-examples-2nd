#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
set -euo pipefail
cd "$(dirname "$0")/.."

for main in */main.go exercises/*/main.go; do
  dir="$(dirname "$main")"
  [ "$dir" = wrap ] && continue
  # 紙面の幅に合わせて折り返す（言葉は変えない）
  go run "./$dir" | fold -s -w 69 | sed 's/ *$//' >"out/$(basename "$dir").txt"
done

# 終了コード1で終わる例。エラーにならなかったら止める
if go run ./wrap >out/wrap.tmp 2>&1; then
  echo "wrap がエラーにならなかった" >&2
  exit 1
fi
fold -s -w 69 out/wrap.tmp | sed 's/ *$//' >out/wrap.txt
mv out/wrap.tmp "$(mktemp -d)/"
