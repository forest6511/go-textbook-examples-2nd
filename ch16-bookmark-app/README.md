# 第16章 実践: ブックマーク管理アプリ

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- 部品を `main` で組み立て、設定を環境変数から読む
- HTMLとCSSを実行ファイルに含める
- 別のサイトからの送信を拒否する
- リクエストごとにIDを付け、ログをたどれるようにする
- 全体を通すテストを書き、1つの実行ファイルにする

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch16-bookmark-app
go run ./cmd/server
```

テストは、まとめて動かせます。

```bash
go test ./...
```

サーバーは `localhost:8000` で動きます。止めるときは `Ctrl+C` を押します。

## 本との対応

### 16-2 main で組み立てる

- [cmd/server/main.go](cmd/server/main.go): `go run ./cmd/server`

### 16-3 HTMLとCSSを実行ファイルに含める

- [internal/web/web.go](internal/web/web.go)

### 16-4 画面を作る

- [internal/web/templates/index.html](internal/web/templates/index.html)
- [internal/web/page.go](internal/web/page.go)
- [internal/web/api.go](internal/web/api.go)
- [internal/bookmark/filter.go](internal/bookmark/filter.go)
- [internal/bookmark/filter_test.go](internal/bookmark/filter_test.go): `go test ./internal/bookmark`
- [internal/web/templates/form.html](internal/web/templates/form.html)
- [internal/bookmark/errors.go](internal/bookmark/errors.go)
- [internal/bookmark/validate_test.go](internal/bookmark/validate_test.go): `go test ./internal/bookmark`
- [internal/web/static/style.css](internal/web/static/style.css)

### 16-5 安全にする

- [out/csrf.txt](out/csrf.txt): 実行結果

### 16-6 ログをリクエストごとにたどる

- [internal/web/requestid.go](internal/web/requestid.go)
- [out/log.txt](out/log.txt): 実行結果
- [internal/web/requestid_test.go](internal/web/requestid_test.go): `go test ./internal/web`

### 16-7 コマンド版でも同じデータを使う

- [cmd/bm/main.go](cmd/bm/main.go): `go run ./cmd/bm`
- [out/shared.txt](out/shared.txt): 実行結果
- [internal/checker/checker.go](internal/checker/checker.go)
- [out/check.txt](out/check.txt): 実行結果

### 16-8 全体を通すテストを書く

- [internal/web/app_test.go](internal/web/app_test.go): `go test ./internal/web`
- [out/test.txt](out/test.txt): 実行結果

### 16-9 1つの実行ファイルにする

- [out/build.txt](out/build.txt): 実行結果
- [out/restart.txt](out/restart.txt): 実行結果

### 演習の答え

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`
- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
