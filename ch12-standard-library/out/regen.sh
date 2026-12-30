#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
# ファイルを作る例があるので、一時ディレクトリに写して動かす
set -euo pipefail
cd "$(dirname "$0")/.."
out="$PWD/out"
work="$(mktemp -d)"
cp -R . "$work/src"
cd "$work/src"

save() { fold -s -w 69 | sed 's/ *$//' | expand -t 8 >"$out/$1.txt"; }
for main in */main.go exercises/*/main.go; do
  dir="$(dirname "$main")"
  case "$dir" in flags | store) continue ;; esac
  go run "./$dir" | save "$(basename "$dir")"
done
go run ./flags -name 佐藤 -n 2 a b | save flags

go run ./store add -title Go公式 -url https://go.dev/ -tags "go web" | save add
go run ./store add -title 標準ライブラリ -url https://pkg.go.dev/std >/dev/null
go run ./store list | save list
save json <bookmarks.json
if go run ./store delete 9 2>delete.log; then
  echo "delete が失敗しなかった" >&2
  exit 1
fi
save delete <delete.log

printf 'module example.com/hello\n\ngo 1.27.0\n' >go.mod
go test ./store | save test
