#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
# localhost:8000 を使う。ほかのプログラムが使っているときは始めない
set -euo pipefail
cd "$(dirname "$0")/.."
work="$(mktemp -d)"
pid=""
trap 'if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; fi' EXIT

save() { tr -d '\r' | fold -s -w 69 | sed 's/ *$//' >"out/$1.txt"; }
# & で起動すると INT は無視されるので、受け取る処理の無い例は TERM で止める
stop() {
  kill -"${1:-TERM}" "$pid"
  wait "$pid" 2>"$work/err" || true
  pid=""
}
# コマンドと結果を続けて出す
show() {
  echo "\$ $1"
  eval "$1" 2>"$work/err"
}

for main in open/main.go query/main.go injection/main.go tx/main.go \
  leak/main.go exercises/*/main.go; do
  dir="$(dirname "$main")"
  go run "./$dir" | save "$(basename "$dir")"
done

api=localhost:8000/api/bookmarks
start_app() {
  go build -o "$work/app" ./cmd/server
  (cd "$work" && exec ./app) >>"$work/log" 2>&1 &
  pid=$!
  for _ in {1..50}; do
    curl -s -o "$work/check" localhost:8000 && return
    sleep 0.1
  done
  echo "サーバーが起動しない" >&2
  exit 1
}
if curl -s -o "$work/check" localhost:8000; then
  echo "localhost:8000 は使用中" >&2
  exit 1
fi
start_app
{
  show "curl $api \\
  -d '{\"title\":\"Go公式\",\"url\":\"https://go.dev/\",\"tags\":[\"go\"]}'"
  show "curl -X PUT $api/1 \\
  -d '{\"title\":\"Go\",\"url\":\"https://go.dev/\",\"tags\":[\"go\",\"web\"]}'"
} | save rest1
stop INT
start_app
{
  show "curl $api"
  show "curl -i -X DELETE $api/1"
  show "curl -i $api/1"
} | save rest2
stop INT
go test ./... | grep -v 'no test files' | save test
