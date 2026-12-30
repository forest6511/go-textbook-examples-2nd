# 第1章 Goを動かす

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- GoとVS Codeを準備する
- モジュールを作り、プログラムを実行する
- コンパイルエラーを読んで直す
- 実行ファイルを作る
- `go vet` で誤りを見つけ、`go doc` で使い方を調べる

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch01-hello
go run ./hello
```

`broken` の中は、わざとエラーにした例です。エラーの読み方を本で説明しています。

## 本との対応

### 1-1 Goを入れる

- [out/version.txt](out/version.txt): 実行結果

### 1-3 最初のプログラムを作る

- [out/init.txt](out/init.txt): 実行結果
- [out/gomod.txt](out/gomod.txt): 実行結果
- [hello/main.go](hello/main.go): `go run ./hello`
- [out/hello.txt](out/hello.txt): 実行結果

### 1-6 エラーを読んで直す

- [broken/noimport/main.go](broken/noimport/main.go): `cd broken && go run ./noimport`
- [out/noimport.txt](out/noimport.txt): 実行結果
- [broken/unused/main.go](broken/unused/main.go): `cd broken && go run ./unused`
- [out/unused.txt](out/unused.txt): 実行結果

### 1-7 実行ファイルを作る

- [out/hello.txt](out/hello.txt): 実行結果

### 1-8 go vet で怪しいコードを見つける

- [broken/printf/main.go](broken/printf/main.go): `cd broken && go run ./printf`
- [out/printf-run.txt](out/printf-run.txt): 実行結果
- [out/printf-vet.txt](out/printf-vet.txt): 実行結果

### 1-9 go doc で使い方を調べる

- [out/doc.txt](out/doc.txt): 実行結果

### よくある失敗

- [out/nomod.txt](out/nomod.txt): 実行結果

### 演習

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`

### 演習の答え

- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果
- [exercises/ex3/main.go](exercises/ex3/main.go): `go run ./exercises/ex3`
- [out/ex3.txt](out/ex3.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
