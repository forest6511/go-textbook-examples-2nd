# 第13章 パッケージとモジュール

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- パッケージに分け、外に見せる名前を選ぶ
- importのエラーを読んで直す
- `internal` と `cmd` を使った構成にする
- 外部のモジュールを足し、版を管理する
- `go fix` と `govulncheck` でコードを保守する

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch13-packages
go run ./cmd/pricetag
```

`broken` の中は、わざとエラーにした例です。エラーの読み方を本で説明しています。

## 本との対応

### 13-1 パッケージに分ける

- [price/price.go](price/price.go)
- [cmd/pricetag/main.go](cmd/pricetag/main.go): `go run ./cmd/pricetag`
- [out/pricetag.txt](out/pricetag.txt): 実行結果
- [broken/unexported/main.go](broken/unexported/main.go): `cd broken/unexported && go run .`
- [out/broken-unexported.txt](out/broken-unexported.txt): 実行結果

### 13-2 循環するimportを直す

- [broken/cycle/order/order.go](broken/cycle/order/order.go)
- [broken/cycle/customer/customer.go](broken/cycle/customer/customer.go)
- [broken/cycle/main.go](broken/cycle/main.go): `cd broken/cycle && go run .`
- [out/broken-cycle.txt](out/broken-cycle.txt): 実行結果

### 13-3 構成を決める

- [broken/internaluse/main.go](broken/internaluse/main.go): `cd broken/internaluse && go run .`
- [broken/internaluse/shop/internal/secret/secret.go](broken/internaluse/shop/internal/secret/secret.go)
- [out/broken-internaluse.txt](out/broken-internaluse.txt): 実行結果

### 13-4 外部のモジュールを足す

- [external/main.go](external/main.go): `cd external && go run .`
- [external/go.mod](external/go.mod)
- [out/external.txt](out/external.txt): 実行結果

### 13-5 コードを保守する

- [oldstyle/main.go](oldstyle/main.go): `cd oldstyle && go run .`
- [out/fix.txt](out/fix.txt): 実行結果

### 13-6 アプリの部品: コマンド版をパッケージに分ける

- [internal/bookmark/store.go](internal/bookmark/store.go)
- [internal/store/memory.go](internal/store/memory.go)
- [internal/store/file.go](internal/store/file.go)
- [cmd/bm/main.go](cmd/bm/main.go): `go run ./cmd/bm`

### よくある失敗

- [broken/badimport/main.go](broken/badimport/main.go): `cd broken/badimport && go run .`
- [out/broken-badimport.txt](out/broken-badimport.txt): 実行結果

### 演習の答え

- [exercises/ex1/temperature/temperature.go](exercises/ex1/temperature/temperature.go)
- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`
- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/order/order.go](exercises/ex2/order/order.go)
- [exercises/ex2/customer/customer.go](exercises/ex2/customer/customer.go)
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
