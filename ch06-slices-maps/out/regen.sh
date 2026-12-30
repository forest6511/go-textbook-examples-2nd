#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
set -euo pipefail
cd "$(dirname "$0")/.."

for main in */main.go exercises/*/main.go; do
  dir="$(dirname "$main")"
  name="$(basename "$dir")"
  [ "$name" = nilmap ] && continue
  go run "./$dir" >"out/$name.txt"
done

# panic で終わる例。最初の2行だけを残す（後ろの行は環境で変わる）
if go run ./nilmap >out/nilmap.txt 2>&1; then
  echo "nilmap が panic しなかった" >&2
  exit 1
fi
sed -n '1,2p' out/nilmap.txt >out/nilmap.tmp
mv out/nilmap.tmp out/nilmap.txt
