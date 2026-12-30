#!/usr/bin/env bash
# broken 以外のモジュールで、書式・ビルド・vet・テスト・Lint を確かめる
# broken の例は、エラーになることを確かめる
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"

# broken には、文法の誤りで gofmt が読めない例もある
unformatted="$(git ls-files '*.go' | grep -v '/broken/' | xargs gofmt -l)"
if [ -n "$unformatted" ]; then
  echo "gofmt が必要: $unformatted" >&2
  exit 1
fi

count=0
while read -r mod; do
  dir="$(dirname "$mod")"
  echo "== $dir"
  (
    cd "$dir"
    go build -o /dev/null ./...
    go vet ./...
    go test -race ./...
    golangci-lint run --config "$root/.golangci.yml" ./...
  )
  count=$((count + 1))
done < <(git ls-files '*go.mod' | grep -v '/broken/')
echo "モジュール $count 件: OK"

broken=0
while read -r mod; do
  dir="$(dirname "$mod")"
  while read -r pkg; do
    if (cd "$dir" && go vet "$pkg" && go test "$pkg") >/dev/null 2>&1; then
      echo "エラーになるはずの例が通った: $dir $pkg" >&2
      exit 1
    fi
    broken=$((broken + 1))
  done < <(cd "$dir" && find . \( -name main.go -o -name '*_test.go' \) -exec dirname {} \; | sort -u)
done < <(git ls-files '*go.mod' | grep '/broken/')
echo "broken の例 $broken 件: 予定どおりエラー"
