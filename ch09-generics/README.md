# 第9章 ジェネリクス

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- 型だけが違う関数を1つにまとめる
- 制約で、使える型を決める
- 型パラメータを持つ型とメソッドを作る
- 標準ライブラリの `slices` と `maps`、イテレータを使う
- 使わない方がよい場面を見分ける

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch09-generics
go run ./twice
```

`broken` の中は、わざとエラーにした例です。エラーの読み方を本で説明しています。

## 本との対応

### 章の最初

- [twice/main.go](twice/main.go): `go run ./twice`
- [out/twice.txt](out/twice.txt): 実行結果

### 9-1 型を後から決める

- [anylist/main.go](anylist/main.go): `go run ./anylist`
- [out/anylist.txt](out/anylist.txt): 実行結果
- [contains/main.go](contains/main.go): `go run ./contains`
- [out/contains.txt](out/contains.txt): 実行結果
- [broken/mismatch/main.go](broken/mismatch/main.go): `cd broken && go run ./mismatch`
- [out/broken-mismatch.txt](out/broken-mismatch.txt): 実行結果

### 9-2 制約で使える型を決める

- [ordered/main.go](ordered/main.go): `go run ./ordered`
- [out/ordered.txt](out/ordered.txt): 実行結果
- [broken/noorder/main.go](broken/noorder/main.go): `cd broken && go run ./noorder`
- [out/broken-noorder.txt](out/broken-noorder.txt): 実行結果
- [constraint/main.go](constraint/main.go): `go run ./constraint`
- [out/constraint.txt](out/constraint.txt): 実行結果
- [broken/tilde/main.go](broken/tilde/main.go): `cd broken && go run ./tilde`
- [out/broken-tilde.txt](out/broken-tilde.txt): 実行結果

### 9-3 型パラメータを持つ型

- [stack/main.go](stack/main.go): `go run ./stack`
- [out/stack.txt](out/stack.txt): 実行結果
- [method/main.go](method/main.go): `go run ./method`
- [out/method.txt](out/method.txt): 実行結果
- [broken/iface/main.go](broken/iface/main.go): `cd broken && go run ./iface`
- [out/broken-iface.txt](out/broken-iface.txt): 実行結果

### 9-4 標準ライブラリで使う

- [stdlib/main.go](stdlib/main.go): `go run ./stdlib`
- [out/stdlib.txt](out/stdlib.txt): 実行結果
- [iterator/main.go](iterator/main.go): `go run ./iterator`
- [out/iterator.txt](out/iterator.txt): 実行結果

### 9-5 使わない方がよい場面

- [overuse/main.go](overuse/main.go): `go run ./overuse`
- [out/overuse.txt](out/overuse.txt): 実行結果

### 9-6 アプリの部品: 条件で絞り込む Filter

- [bookmark/main.go](bookmark/main.go): `go run ./bookmark`
- [out/bookmark.txt](out/bookmark.txt): 実行結果

### よくある失敗

- [broken/infer/main.go](broken/infer/main.go): `cd broken && go run ./infer`
- [out/broken-infer.txt](out/broken-infer.txt): 実行結果

### 演習の答え

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`
- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果
- [exercises/ex3/main.go](exercises/ex3/main.go): `go run ./exercises/ex3`
- [out/ex3.txt](out/ex3.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
