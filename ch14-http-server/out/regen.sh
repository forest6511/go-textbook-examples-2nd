#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
# localhost:8000 を使う。ほかのプログラムが使っているときは始めない
set -euo pipefail
cd "$(dirname "$0")/.."
work="$(mktemp -d)"
pid=""
trap 'if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; fi' EXIT

save() { tr -d '\r' | fold -s -w 69 | sed 's/ *$//' >"out/$1.txt"; }
start() {
  if curl -s -o "$work/check" localhost:8000; then
    echo "localhost:8000 は使用中" >&2
    exit 1
  fi
  go build -o "$work/app" "./$1"
  "$work/app" >"$work/log" 2>&1 &
  pid=$!
  for _ in {1..50}; do
    curl -s -o "$work/check" localhost:8000 && return
    sleep 0.1
  done
  echo "$1 が起動しない" >&2
  exit 1
}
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

go run ./escape | save escape

start hello
show 'curl -i localhost:8000/hello' | save hello
stop

start routes
{
  show 'curl localhost:8000/bookmarks/7'
  show 'curl localhost:8000/bookmarks/new'
  show 'curl "localhost:8000/search?q=go&page=2"'
  show 'curl localhost:8000/none'
  show 'curl -X DELETE localhost:8000/bookmarks/7'
} | save routes
stop

start order
{
  show 'curl -i localhost:8000/wrong'
  show 'curl -i localhost:8000/right'
} | save order
grep superfluous "$work/log" | sed -E 's/^[0-9/]+ [0-9:]+ //' | save order-log
stop

api=localhost:8000/api/bookmarks
start cmd/server
{
  show "curl $api"
  show "curl -d '{\"title\":\"Go公式\",\"url\":\"https://go.dev/\",\"tags\":[\"go\"]}' \\
  $api"
  show "curl $api/1"
} | save api
{
  show "curl -d '{\"title\":\"\"}' $api"
  show "curl -d '{\"titel\":\"Go\"}' $api"
  show "curl $api/9"
  show "curl $api/abc"
} | save api-error
show "curl -i -d title=Go公式 -d url=https://go.dev/ \\
  localhost:8000/bookmarks" | save form
if "$work/app" >"$work/busy" 2>&1; then
  echo "使用中のポートで起動できてしまった" >&2
  exit 1
fi
grep ERROR "$work/busy" | save busy
stop INT
{ head -n 1 "$work/log"; tail -n 4 "$work/log"; } | save server-log
go test ./... | grep -v 'no test files' | save test
