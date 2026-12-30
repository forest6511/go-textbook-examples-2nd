# 第5章 構造体・ポインタ・メソッド

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- 構造体で関係する値をまとめる
- 代入でコピーされる範囲を知る
- ポインタを使って、関数の中から元の値を変える
- 値レシーバとポインタレシーバを選ぶ
- 埋め込みと、名前の大文字・小文字の決まりを使う

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch05-structs-pointers-methods
go run ./lost
```

`broken` の中は、わざとエラーにした例です。エラーの読み方を本で説明しています。

## 本との対応

### 章の最初

- [lost/main.go](lost/main.go): `go run ./lost`
- [out/lost.txt](out/lost.txt): 実行結果

### 5-1 構造体で値をまとめる

- [structs/main.go](structs/main.go): `go run ./structs`
- [out/structs.txt](out/structs.txt): 実行結果
- [assigncopy/main.go](assigncopy/main.go): `go run ./assigncopy`
- [out/assigncopy.txt](out/assigncopy.txt): 実行結果

### 5-2 ポインタで元の値を指す

- [pointer/main.go](pointer/main.go): `go run ./pointer`
- [out/pointer.txt](out/pointer.txt): 実行結果
- [ptrarg/main.go](ptrarg/main.go): `go run ./ptrarg`
- [out/ptrarg.txt](out/ptrarg.txt): 実行結果
- [nilptr/main.go](nilptr/main.go): `go run ./nilptr`
- [out/nilptr.txt](out/nilptr.txt): 実行結果
- [newexpr/main.go](newexpr/main.go): `go run ./newexpr`
- [out/newexpr.txt](out/newexpr.txt): 実行結果

### 5-3 型にメソッドを付ける

- [method/main.go](method/main.go): `go run ./method`
- [out/method.txt](out/method.txt): 実行結果
- [valuerecv/main.go](valuerecv/main.go): `go run ./valuerecv`
- [out/valuerecv.txt](out/valuerecv.txt): 実行結果
- [ptrrecv/main.go](ptrrecv/main.go): `go run ./ptrrecv`
- [out/ptrrecv.txt](out/ptrrecv.txt): 実行結果

### 5-4 New で始まる関数で作る

- [constructor/main.go](constructor/main.go): `go run ./constructor`
- [out/constructor.txt](out/constructor.txt): 実行結果

### 5-5 構造体を埋め込む

- [embed/main.go](embed/main.go): `go run ./embed`
- [out/embed.txt](out/embed.txt): 実行結果
- [broken/inherit/main.go](broken/inherit/main.go): `cd broken && go run ./inherit`
- [out/broken-inherit.txt](out/broken-inherit.txt): 実行結果

### 5-6 大文字と小文字で公開範囲が決まる

- [visible/account/account.go](visible/account/account.go)
- [visible/main.go](visible/main.go): `go run ./visible`
- [out/visible.txt](out/visible.txt): 実行結果

### 5-7 構造体以外の型に付ける

- [named/main.go](named/main.go): `go run ./named`
- [out/named.txt](out/named.txt): 実行結果

### 5-8 アプリの部品: Bookmark 型

- [bookmark/main.go](bookmark/main.go): `go run ./bookmark`
- [out/bookmark.txt](out/bookmark.txt): 実行結果

### 演習

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`

### 演習の答え

- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果
- [exercises/ex3/main.go](exercises/ex3/main.go): `go run ./exercises/ex3`
- [out/ex3.txt](out/ex3.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
