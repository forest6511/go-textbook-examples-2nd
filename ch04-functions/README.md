# 第4章 関数

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- 引数と戻り値のある関数を書く
- 複数の値を返し、エラーを受け取る
- 引数がコピーで渡ることを確かめる
- 関数を変数に入れ、別の関数に渡す
- `defer` で後片付けを予約する

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch04-functions
go run ./before
```

`broken` の中は、わざとエラーにした例です。エラーの読み方を本で説明しています。

## 本との対応

### 章の最初

- [before/main.go](before/main.go): `go run ./before`
- [out/before.txt](out/before.txt): 実行結果

### 4-1 関数を作る

- [basic/main.go](basic/main.go): `go run ./basic`
- [broken/noreturn/main.go](broken/noreturn/main.go): `cd broken && go run ./noreturn`
- [out/broken-noreturn.txt](out/broken-noreturn.txt): 実行結果

### 4-2 複数の値を返す

- [multi/main.go](multi/main.go): `go run ./multi`
- [out/multi.txt](out/multi.txt): 実行結果
- [witherror/main.go](witherror/main.go): `go run ./witherror`
- [out/witherror.txt](out/witherror.txt): 実行結果
- [named/main.go](named/main.go): `go run ./named`
- [out/named.txt](out/named.txt): 実行結果

### 4-3 引数の数を決めない

- [variadic/main.go](variadic/main.go): `go run ./variadic`
- [out/variadic.txt](out/variadic.txt): 実行結果

### 4-4 引数はコピーで渡る

- [copyarg/main.go](copyarg/main.go): `go run ./copyarg`
- [out/copyarg.txt](out/copyarg.txt): 実行結果

### 4-5 関数を値として扱う

- [funcvalue/main.go](funcvalue/main.go): `go run ./funcvalue`
- [out/funcvalue.txt](out/funcvalue.txt): 実行結果
- [funcarg/main.go](funcarg/main.go): `go run ./funcarg`
- [out/funcarg.txt](out/funcarg.txt): 実行結果
- [sortfunc/main.go](sortfunc/main.go): `go run ./sortfunc`
- [out/sortfunc.txt](out/sortfunc.txt): 実行結果

### 4-6 外側の変数を持ち続ける関数

- [closure/main.go](closure/main.go): `go run ./closure`
- [out/closure.txt](out/closure.txt): 実行結果

### 4-7 defer で後片付けを予約する

- [deferfile/main.go](deferfile/main.go): `go run ./deferfile`
- [out/deferfile.txt](out/deferfile.txt): 実行結果
- [deferorder/main.go](deferorder/main.go): `go run ./deferorder`
- [out/deferorder.txt](out/deferorder.txt): 実行結果
- [deferargs/main.go](deferargs/main.go): `go run ./deferargs`
- [out/deferargs.txt](out/deferargs.txt): 実行結果

### よくある失敗

- [broken/count/main.go](broken/count/main.go): `cd broken && go run ./count`
- [out/broken-count.txt](out/broken-count.txt): 実行結果
- [ignored/main.go](ignored/main.go): `go run ./ignored`
- [out/ignored.txt](out/ignored.txt): 実行結果

### 演習

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`

### 演習の答え

- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果
- [exercises/ex3/main.go](exercises/ex3/main.go): `go run ./exercises/ex3`
- [out/ex3.txt](out/ex3.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
