# 第8章 エラー処理

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- エラーに「何をしていたか」を足して返す
- 決まったエラーかどうかを `errors.Is` で調べる
- エラーの中の情報を `errors.AsType` で取り出す
- 複数のエラーと、後片付けのエラーをまとめる
- panicとエラーを使い分ける

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch08-errors
go run ./bare
```

## 本との対応

### 章の最初

- [bare/main.go](bare/main.go): `go run ./bare`
- [out/bare.txt](out/bare.txt): 実行結果

### 8-2 何をしていたかを足す

- [wrap/main.go](wrap/main.go): `go run ./wrap`
- [out/wrap.txt](out/wrap.txt): 実行結果

### 8-3 決まったエラーかどうかを調べる

- [sentinel/main.go](sentinel/main.go): `go run ./sentinel`
- [out/sentinel.txt](out/sentinel.txt): 実行結果

### 8-4 エラーに情報を持たせる

- [astype/main.go](astype/main.go): `go run ./astype`
- [out/astype.txt](out/astype.txt): 実行結果
- [olderas/main.go](olderas/main.go): `go run ./olderas`

### 8-5 複数のエラーをまとめる

- [join/main.go](join/main.go): `go run ./join`
- [out/join.txt](out/join.txt): 実行結果

### 8-6 後片付けのエラーも返す

- [closeerr/main.go](closeerr/main.go): `go run ./closeerr`
- [out/closeerr.txt](out/closeerr.txt): 実行結果

### 8-7 panicとエラーを使い分ける

- [recover/main.go](recover/main.go): `go run ./recover`
- [out/recover.txt](out/recover.txt): 実行結果

### 8-8 アプリの部品: Store にエラーを組み込む

- [store/errors.go](store/errors.go)
- [store/store.go](store/store.go)
- [store/memory.go](store/memory.go)
- [store/main.go](store/main.go): `go run ./store`
- [out/store.txt](out/store.txt): 実行結果

### 演習

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`

### 演習の答え

- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果
- [exercises/ex3/main.go](exercises/ex3/main.go): `go run ./exercises/ex3`
- [out/ex3.txt](out/ex3.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
