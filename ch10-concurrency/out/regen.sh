#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
# get・timeout・checker はインターネットにつながる
set -euo pipefail
cd "$(dirname "$0")/.."

for main in */main.go exercises/*/main.go; do
  dir="$(dirname "$main")"
  [ "$dir" = deadlock ] && continue
  # 紙面の幅に合わせて折り返す（言葉は変えない）
  go run "./$dir" | fold -s -w 69 | sed 's/ *$//' >"out/$(basename "$dir").txt"
done

# わざと失敗する例。失敗しなかったら止める
work="$(mktemp -d)"
if go run ./deadlock >"$work/deadlock" 2>&1; then
  echo "deadlock がエラーにならなかった" >&2
  exit 1
fi
head -n 3 "$work/deadlock" >out/deadlock.txt

if go run -race ./race >"$work/race" 2>&1; then
  echo "race が見つからなかった" >&2
  exit 1
fi
# 最初の報告から、毎回変わるアドレスと置き場所を省く
awk '/^WARNING/{f=1} f&&/^$/&&++n==2{exit} f' "$work/race" |
  sed -E "s|$PWD/||; s/ at 0x[0-9a-f]+//; s/ \\+0x[0-9a-f]+$//" >out/race-report.txt
