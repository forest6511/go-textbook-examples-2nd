#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
# 速さの測定は、ほかの処理が動いていないときに BENCH=1 bash out/regen.sh
# 短いモジュール名にするため、一時ディレクトリの example.com/hello に写して動かす
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"
work="$(mktemp -d)"
cp -R first shipping linecount remind poll join store exercises "$work/"
cp -R broken/boundary "$work/boundary"
cd "$work"
printf 'module example.com/hello\n\ngo 1.27.0\n' >go.mod

save() { fold -s -w 69 | sed 's/ *$//' | expand -t 8 >"$root/out/$1.txt"; }
go test ./first | save first
go test -v ./shipping | save shipping
go test -v -run 'TestFee/ちょうど無料' ./shipping | save one
go test -cover ./first | save cover
go test ./linecount ./remind ./poll | save packages
if [ -n "${BENCH:-}" ]; then
  go test -bench=. -benchmem ./join | tr '\t' ' ' | tr -s ' ' | save bench
fi
go test -v ./store | save store
go test ./exercises/... | save exercises

# わざと失敗する例。失敗しなかったら止める
if go test ./boundary >boundary.log; then
  echo "boundary が失敗しなかった" >&2
  exit 1
fi
save boundary <boundary.log
