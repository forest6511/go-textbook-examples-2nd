# 第3章 条件分岐と繰り返し

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- `if` で分け、早めに `return` して読みやすくする
- `for` の3つの形と `range` を使い分ける
- `break` と `continue` で繰り返しを制御する
- `switch` で多くの場合分けを書く
- キーボードからの入力を読む

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch03-control-flow
go run ./ifelse
```

`broken` の中は、わざとエラーにした例です。エラーの読み方を本で説明しています。

## 本との対応

### 章の最初

- [broken/condition/main.go](broken/condition/main.go): `cd broken && go run ./condition`
- [out/broken-condition.txt](out/broken-condition.txt): 実行結果

### 3-1 if で分ける

- [ifelse/main.go](ifelse/main.go): `go run ./ifelse`
- [out/ifelse.txt](out/ifelse.txt): 実行結果
- [ifinit/main.go](ifinit/main.go): `go run ./ifinit`
- [out/ifinit.txt](out/ifinit.txt): 実行結果
- [broken/scope/main.go](broken/scope/main.go): `cd broken && go run ./scope`
- [out/broken-scope.txt](out/broken-scope.txt): 実行結果
- [early/main.go](early/main.go): `go run ./early`
- [out/early.txt](out/early.txt): 実行結果

### 3-2 for で繰り返す

- [forthree/main.go](forthree/main.go): `go run ./forthree`
- [out/forthree.txt](out/forthree.txt): 実行結果
- [rangeint/main.go](rangeint/main.go): `go run ./rangeint`
- [out/rangeint.txt](out/rangeint.txt): 実行結果

### 3-3 並んだ値を順に取り出す

- [rangeslice/main.go](rangeslice/main.go): `go run ./rangeslice`
- [out/rangeslice.txt](out/rangeslice.txt): 実行結果

### 3-4 繰り返しを途中で変える

- [breakcontinue/main.go](breakcontinue/main.go): `go run ./breakcontinue`
- [out/breakcontinue.txt](out/breakcontinue.txt): 実行結果
- [label/main.go](label/main.go): `go run ./label`
- [out/label.txt](out/label.txt): 実行結果

### 3-5 switch で多くの場合に分ける

- [switchday/main.go](switchday/main.go): `go run ./switchday`
- [out/switchday.txt](out/switchday.txt): 実行結果
- [switchrange/main.go](switchrange/main.go): `go run ./switchrange`
- [out/switchrange.txt](out/switchrange.txt): 実行結果
- [fizzif/main.go](fizzif/main.go): `go run ./fizzif`
- [fizzswitch/main.go](fizzswitch/main.go): `go run ./fizzswitch`
- [out/fizzswitch.txt](out/fizzswitch.txt): 実行結果

### 3-6 繰り返しの変数は毎回新しくなる

- [loopvar/main.go](loopvar/main.go): `go run ./loopvar`
- [out/loopvar.txt](out/loopvar.txt): 実行結果

### 3-7 数当てゲームを作る

- [guess/main.go](guess/main.go): `go run ./guess`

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
