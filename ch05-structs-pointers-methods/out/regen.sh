#!/usr/bin/env bash
# 本に載せる実行結果を作り直す。使い方: bash out/regen.sh
set -euo pipefail
cd "$(dirname "$0")/.."

for main in */main.go exercises/*/main.go; do
  dir="$(dirname "$main")"
  [ "$dir" = nilptr ] && continue
  go run "./$dir" >"out/$(basename "$dir").txt"
done

# panic で終わる例。最初の2行だけを残す（後ろの行は環境で変わる）
if go run ./nilptr >out/nilptr.txt 2>&1; then
  echo "nilptr が panic しなかった" >&2
  exit 1
fi
sed -n '1,2p' out/nilptr.txt | fold -s -w 69 | sed 's/ *$//' >out/nilptr.tmp
mv out/nilptr.tmp out/nilptr.txt

# わざとエラーにする例。読者と同じ example.com/hello のモジュールで実行する。
# エラーにならなかったら止める
root="$PWD"
work="$(mktemp -d)"
cd "$work"
go mod init example.com/hello 2>/dev/null
for main in "$root"/broken/*/main.go; do
  name="$(basename "$(dirname "$main")")"
  cp "$main" .
  if go run . >run.txt 2>&1; then
    echo "$name がエラーにならなかった" >&2
    exit 1
  fi
  # 紙面の幅に合わせて折り返す（言葉は変えない）
  fold -s -w 69 run.txt | sed 's/ *$//' >"$root/out/broken-$name.txt"
done
