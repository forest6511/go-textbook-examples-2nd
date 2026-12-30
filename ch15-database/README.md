# 第15章 データベースとREST API

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- `database/sql` でSQLを実行する
- 値を安全に渡し、結果を構造体に読み込む
- トランザクションで、複数の変更をまとめる
- SQLite版の `Store` を作り、共通テストに通す
- REST APIに更新と削除を加える

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch15-database
go run ./open
```

テストは、まとめて動かせます。

```bash
go test ./...
```

サーバーは `localhost:8000` で動きます。止めるときは `Ctrl+C` を押します。

## 本との対応

### 15-1 データベースにつなぐ

- [open/main.go](open/main.go): `go run ./open`
- [out/open.txt](out/open.txt): 実行結果

### 15-2 SQLを実行する

- [query/main.go](query/main.go): `go run ./query`
- [out/query.txt](out/query.txt): 実行結果
- [injection/main.go](injection/main.go): `go run ./injection`
- [out/injection.txt](out/injection.txt): 実行結果

### 15-3 トランザクションでまとめる

- [tx/main.go](tx/main.go): `go run ./tx`
- [out/tx.txt](out/tx.txt): 実行結果

### 15-4 アプリの部品: SQLite版の Store

- [internal/store/sqlite.go](internal/store/sqlite.go)
- [internal/store/sqlite_test.go](internal/store/sqlite_test.go): `go test ./internal/store`
- [out/test.txt](out/test.txt): 実行結果

### 15-5 アプリの部品: REST APIを仕上げる

- [internal/web/web.go](internal/web/web.go)
- [internal/web/change.go](internal/web/change.go)
- [cmd/server/main.go](cmd/server/main.go): `go run ./cmd/server`
- [out/rest1.txt](out/rest1.txt): 実行結果
- [out/rest2.txt](out/rest2.txt): 実行結果
- [internal/web/change_test.go](internal/web/change_test.go): `go test ./internal/web`

### よくある失敗

- [leak/main.go](leak/main.go): `go run ./leak`
- [out/leak.txt](out/leak.txt): 実行結果

### 演習の答え

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`
- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
