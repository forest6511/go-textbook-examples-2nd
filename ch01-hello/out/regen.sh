#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
# 読者と同じ example.com/hello のモジュールを一時ディレクトリに作り、その中で実行する
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"
work="$(mktemp -d)"
mkdir "$work/hello" "$work/nomod"
cd "$work/hello"

go version >"$root/out/version.txt"
go mod init example.com/hello 2>"$root/out/init.txt"
cp go.mod "$root/out/gomod.txt"

cp "$root/hello/main.go" .
go run . >"$root/out/hello.txt"
# 紙面の幅に合わせて折り返す（言葉は変えない）
go doc fmt.Println | fmt -w 69 >"$root/out/doc.txt"

# わざとエラーにする例。失敗しなかったら止める
for name in noimport unused; do
  cp "$root/broken/$name/main.go" .
  if go run . >"$root/out/$name.txt" 2>&1; then
    echo "$name がエラーにならなかった" >&2
    exit 1
  fi
done

cp "$root/broken/printf/main.go" .
go run . >"$root/out/printf-run.txt"
if go vet >"$root/out/printf-vet.txt" 2>&1; then
  echo "printf を go vet が見つけなかった" >&2
  exit 1
fi

cp "$root/hello/main.go" "$work/nomod/"
cd "$work/nomod"
if go run . >"$work/nomod.txt" 2>&1; then
  echo "go.mod が無いのに動いた" >&2
  exit 1
fi
fold -s -w 69 "$work/nomod.txt" | sed 's/ *$//' >"$root/out/nomod.txt"

cd "$root"
for n in 1 2 3; do
  go run "./exercises/ex$n" >"out/ex$n.txt"
done
