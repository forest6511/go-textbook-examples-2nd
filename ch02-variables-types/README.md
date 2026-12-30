# 第2章 変数と型

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- `var` と `:=` で変数を作る
- 整数・小数・文字列の性質を知り、思わぬ結果を避ける
- 型を変換し、文字列と数値を行き来する
- 定数と演算子を使う
- 値と型を表示して確かめる

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch02-variables-types
go run ./vars
```

`broken` の中は、わざとエラーにした例です。エラーの読み方を本で説明しています。

## 本との対応

### 章の最初

- [broken/mismatch/main.go](broken/mismatch/main.go): `cd broken && go run ./mismatch`
- [out/broken-mismatch.txt](out/broken-mismatch.txt): 実行結果

### 2-1 変数を作る

- [vars/main.go](vars/main.go): `go run ./vars`
- [out/vars.txt](out/vars.txt): 実行結果
- [broken/outside/main.go](broken/outside/main.go): `cd broken && go run ./outside`
- [out/broken-outside.txt](out/broken-outside.txt): 実行結果

### 2-2 値を入れない変数はゼロ値になる

- [zero/main.go](zero/main.go): `go run ./zero`
- [out/zero.txt](out/zero.txt): 実行結果

### 2-3 整数には範囲がある

- [overflow/main.go](overflow/main.go): `go run ./overflow`
- [out/overflow.txt](out/overflow.txt): 実行結果

### 2-4 小数には誤差がある

- [float/main.go](float/main.go): `go run ./float`
- [out/float.txt](out/float.txt): 実行結果

### 2-5 bool と比較

- [compare/main.go](compare/main.go): `go run ./compare`
- [out/compare.txt](out/compare.txt): 実行結果

### 2-6 文字列はバイトの並び

- [broken/immutable/main.go](broken/immutable/main.go): `cd broken && go run ./immutable`
- [out/broken-immutable.txt](out/broken-immutable.txt): 実行結果
- [runes/main.go](runes/main.go): `go run ./runes`
- [out/runes.txt](out/runes.txt): 実行結果
- [combining/main.go](combining/main.go): `go run ./combining`
- [out/combining.txt](out/combining.txt): 実行結果

### 2-7 型を変換する

- [convert/main.go](convert/main.go): `go run ./convert`
- [out/convert.txt](out/convert.txt): 実行結果
- [strconv/main.go](strconv/main.go): `go run ./strconv`
- [out/strconv.txt](out/strconv.txt): 実行結果

### 2-8 定数を作る

- [constants/main.go](constants/main.go): `go run ./constants`
- [out/constants.txt](out/constants.txt): 実行結果
- [untyped/main.go](untyped/main.go): `go run ./untyped`
- [out/untyped.txt](out/untyped.txt): 実行結果
- [iota/main.go](iota/main.go): `go run ./iota`
- [out/iota.txt](out/iota.txt): 実行結果

### 2-9 演算子を使う

- [arith/main.go](arith/main.go): `go run ./arith`
- [out/arith.txt](out/arith.txt): 実行結果
- [broken/increment/main.go](broken/increment/main.go): `cd broken && go run ./increment`
- [out/broken-increment.txt](out/broken-increment.txt): 実行結果
- [logical/main.go](logical/main.go): `go run ./logical`
- [out/logical.txt](out/logical.txt): 実行結果

### 2-10 値と型を表示して確かめる

- [verbs/main.go](verbs/main.go): `go run ./verbs`
- [out/verbs.txt](out/verbs.txt): 実行結果

### よくある失敗

- [shadow/main.go](shadow/main.go): `go run ./shadow`
- [out/shadow.txt](out/shadow.txt): 実行結果

### 演習

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`
- [exercises/ex2before/main.go](exercises/ex2before/main.go): `go run ./exercises/ex2before`

### 演習の答え

- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果
- [exercises/ex3/main.go](exercises/ex3/main.go): `go run ./exercises/ex3`
- [out/ex3.txt](out/ex3.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
