# 第14章 HTTPサーバー

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- リクエストをメソッドとパスで振り分ける
- ステータスコードと本文を正しい順番で返す
- HTMLの画面を安全に作る
- JSONを受け取って返すAPIを作る
- すべてのリクエストに共通する処理をまとめる
- ハンドラをテストし、サーバーを安全に止める

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch14-http-server
go run ./hello
```

テストは、まとめて動かせます。

```bash
go test ./...
```

サーバーは `localhost:8000` で動きます。止めるときは `Ctrl+C` を押します。

## 本との対応

### 14-1 最小のサーバーを動かす

- [hello/main.go](hello/main.go): `go run ./hello`
- [out/hello.txt](out/hello.txt): 実行結果

### 14-2 リクエストを振り分ける

- [routes/main.go](routes/main.go): `go run ./routes`
- [out/routes.txt](out/routes.txt): 実行結果

### 14-3 レスポンスを返す

- [order/main.go](order/main.go): `go run ./order`
- [out/order.txt](out/order.txt): 実行結果
- [out/order-log.txt](out/order-log.txt): 実行結果

### 14-4 HTMLを作る

- [escape/main.go](escape/main.go): `go run ./escape`
- [out/escape.txt](out/escape.txt): 実行結果

### 14-5 アプリの部品: ブックマークの画面とAPI

- [internal/web/web.go](internal/web/web.go)
- [internal/web/json.go](internal/web/json.go)
- [internal/web/api.go](internal/web/api.go)
- [out/api.txt](out/api.txt): 実行結果
- [out/api-error.txt](out/api-error.txt): 実行結果
- [internal/web/middleware.go](internal/web/middleware.go)
- [internal/web/page.go](internal/web/page.go)
- [out/form.txt](out/form.txt): 実行結果
- [cmd/server/main.go](cmd/server/main.go): `go run ./cmd/server`
- [out/server-log.txt](out/server-log.txt): 実行結果
- [internal/web/api_test.go](internal/web/api_test.go): `go test ./internal/web`
- [internal/web/page_test.go](internal/web/page_test.go): `go test ./internal/web`
- [internal/web/middleware_test.go](internal/web/middleware_test.go): `go test ./internal/web`
- [out/test.txt](out/test.txt): 実行結果

### よくある失敗

- [out/busy.txt](out/busy.txt): 実行結果

### 演習の答え

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [exercises/ex1/main_test.go](exercises/ex1/main_test.go): `go test ./exercises/ex1`

[全部の章の一覧に戻る](../README.md)
