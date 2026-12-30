#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
# localhost:8000 を使う。bm check はインターネットにつながる
set -euo pipefail
cd "$(dirname "$0")/.."
work="$(mktemp -d)"
pid=""
trap 'if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; fi' EXIT

save() { tr -d '\r' | fold -s -w 69 | sed 's/ *$//' >"out/$1.txt"; }
start() {
  (cd "$work" && exec ./server) >>"$work/log" 2>&1 &
  pid=$!
  for _ in {1..50}; do
    curl -s -o "$work/check" localhost:8000 && return
    sleep 0.1
  done
  echo "サーバーが起動しない" >&2
  exit 1
}
stop() {
  kill -INT "$pid"
  wait "$pid" 2>"$work/err" || true
  pid=""
}
show() {
  echo "\$ $1"
  (cd "$work" && eval "$1") 2>"$work/err"
}

if curl -s -o "$work/check" localhost:8000; then
  echo "localhost:8000 は使用中" >&2
  exit 1
fi
go build -o "$work/server" ./cmd/server
go build -o "$work/bm" ./cmd/bm

start
{
  show './bm add -title Go公式 -url https://go.dev/ -tags "go web"'
  show './bm add -title 無いページ -url https://go.dev/no-such-page'
  show 'curl "localhost:8000/api/bookmarks?tag=web"'
} | save shared
show './bm check' | save check
show "curl -i -X POST -H 'Sec-Fetch-Site: cross-site' \\
  localhost:8000/bookmarks/1/delete" | save csrf
curl -s -o "$work/check" localhost:8000/bookmarks/9/edit
stop
tail -n 2 "$work/log" | save log
start
show 'curl localhost:8000/api/bookmarks' | save restart
stop

for target in darwin/arm64 linux/amd64 windows/amd64; do
  GOOS="${target%/*}" GOARCH="${target#*/}" \
    go build -o "$work/server-${target%/*}" ./cmd/server
done
mv "$work/server-windows" "$work/server-windows.exe"
(cd "$work" && file server-darwin server-linux server-windows.exe) |
  sed -E 's/, (dynamically|statically) .*//; s/, [0-9]+ sections//' | save build
go run ./exercises/ex1 | save ex1
{
  show "cd $PWD && go run ./exercises/ex2"
  show "cd $PWD && BM_LIMIT=8 go run ./exercises/ex2"
  show "cd $PWD && BM_LIMIT=0 go run ./exercises/ex2"
  show "cd $PWD && BM_LIMIT=abc go run ./exercises/ex2"
} | sed "s|cd $PWD && ||" | save ex2
go test ./... | grep -v 'no test files' | save test
