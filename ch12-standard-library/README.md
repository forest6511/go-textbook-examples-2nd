# 第12章 標準ライブラリ

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- ファイルを読み書きする
- 文字列を分け、つなぎ、置き換える
- 時刻を計算し、文字列と変換する
- 構造体とJSONを変換する
- コマンドの引数を読み、ログを出す
- ブックマークをJSONファイルに保存する

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch12-standard-library
go run ./readwrite
```

テストは、まとめて動かせます。

```bash
go test ./...
```

## 本との対応

### 12-1 ファイルを読み書きする

- [readwrite/main.go](readwrite/main.go): `go run ./readwrite`
- [out/readwrite.txt](out/readwrite.txt): 実行結果
- [scanner/main.go](scanner/main.go): `go run ./scanner`
- [out/scanner.txt](out/scanner.txt): 実行結果
- [root/main.go](root/main.go): `go run ./root`
- [out/root.txt](out/root.txt): 実行結果

### 12-2 文字列を扱う

- [text/main.go](text/main.go): `go run ./text`
- [out/text.txt](out/text.txt): 実行結果

### 12-3 時刻を扱う

- [times/main.go](times/main.go): `go run ./times`
- [out/times.txt](out/times.txt): 実行結果

### 12-4 JSONに変える

- [marshal/main.go](marshal/main.go): `go run ./marshal`
- [out/marshal.txt](out/marshal.txt): 実行結果
- [omit/main.go](omit/main.go): `go run ./omit`
- [out/omit.txt](out/omit.txt): 実行結果

### 12-5 JSONを読み込む

- [unmarshal/main.go](unmarshal/main.go): `go run ./unmarshal`
- [out/unmarshal.txt](out/unmarshal.txt): 実行結果
- [oldjson/main.go](oldjson/main.go): `go run ./oldjson`
- [out/oldjson.txt](out/oldjson.txt): 実行結果

### 12-6 重ならない識別子を作る

- [ids/main.go](ids/main.go): `go run ./ids`
- [out/ids.txt](out/ids.txt): 実行結果

### 12-7 コマンドの引数を読む

- [flags/main.go](flags/main.go): `go run ./flags`
- [out/flags.txt](out/flags.txt): 実行結果

### 12-8 ログを出す

- [logs/main.go](logs/main.go): `go run ./logs`
- [out/logs.txt](out/logs.txt): 実行結果

### 12-9 アプリの部品: ファイルに保存してコマンドで使う

- [store/bookmark.go](store/bookmark.go)
- [store/file.go](store/file.go)
- [store/file_test.go](store/file_test.go): `go test ./store`
- [out/test.txt](out/test.txt): 実行結果
- [store/main.go](store/main.go): `go run ./store`
- [out/add.txt](out/add.txt): 実行結果
- [out/list.txt](out/list.txt): 実行結果
- [out/json.txt](out/json.txt): 実行結果
- [out/delete.txt](out/delete.txt): 実行結果

### 演習の答え

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`
- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果
- [exercises/ex3/main.go](exercises/ex3/main.go): `go run ./exercises/ex3`
- [out/ex3.txt](out/ex3.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
