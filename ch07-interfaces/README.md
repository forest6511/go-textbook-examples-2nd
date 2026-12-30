# 第7章 インターフェース

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- 必要なメソッドを並べて、インターフェースを作る
- 満たしていないときのコンパイルエラーを読む
- 標準ライブラリの `io.Writer` と `fmt.Stringer` を使う
- `any` から元の型を取り出す
- テスト用の実装に差し替える

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch07-interfaces
go run ./writer
```

`broken` の中は、わざとエラーにした例です。エラーの読み方を本で説明しています。

## 本との対応

### 章の最初

- [broken/onlyfile/main.go](broken/onlyfile/main.go): `cd broken && go run ./onlyfile`
- [out/broken-onlyfile.txt](out/broken-onlyfile.txt): 実行結果

### 7-1 書き込めるものなら何でも受け取る

- [writer/main.go](writer/main.go): `go run ./writer`
- [out/writer.txt](out/writer.txt): 実行結果

### 7-2 自分で作る

- [define/main.go](define/main.go): `go run ./define`
- [out/define.txt](out/define.txt): 実行結果
- [broken/missing/main.go](broken/missing/main.go): `cd broken && go run ./missing`
- [out/broken-missing.txt](out/broken-missing.txt): 実行結果
- [broken/pointer/main.go](broken/pointer/main.go): `cd broken && go run ./pointer`
- [out/broken-pointer.txt](out/broken-pointer.txt): 実行結果

### 7-3 標準ライブラリのインターフェースを使う

- [stringer/main.go](stringer/main.go): `go run ./stringer`
- [out/stringer.txt](out/stringer.txt): 実行結果
- [readwrite/main.go](readwrite/main.go): `go run ./readwrite`
- [out/readwrite.txt](out/readwrite.txt): 実行結果

### 7-5 何でも入る any

- [broken/anyadd/main.go](broken/anyadd/main.go): `cd broken && go run ./anyadd`
- [out/broken-anyadd.txt](out/broken-anyadd.txt): 実行結果
- [assertion/main.go](assertion/main.go): `go run ./assertion`
- [out/assertion.txt](out/assertion.txt): 実行結果
- [assertpanic/main.go](assertpanic/main.go): `go run ./assertpanic`
- [out/assertpanic.txt](out/assertpanic.txt): 実行結果
- [anyvalue/main.go](anyvalue/main.go): `go run ./anyvalue`
- [out/anyvalue.txt](out/anyvalue.txt): 実行結果

### 7-6 nil なのに nil と等しくない

- [nilinterface/main.go](nilinterface/main.go): `go run ./nilinterface`
- [out/nilinterface.txt](out/nilinterface.txt): 実行結果
- [nilfixed/main.go](nilfixed/main.go): `go run ./nilfixed`
- [out/nilfixed.txt](out/nilfixed.txt): 実行結果

### 7-7 アプリの部品: Store インターフェース

- [store/bookmark.go](store/bookmark.go)
- [store/store.go](store/store.go)
- [store/memory.go](store/memory.go)
- [store/main.go](store/main.go): `go run ./store`
- [out/store.txt](out/store.txt): 実行結果

### 演習の答え

- [exercises/ex1/main.go](exercises/ex1/main.go): `go run ./exercises/ex1`
- [out/ex1.txt](out/ex1.txt): 実行結果
- [exercises/ex2/main.go](exercises/ex2/main.go): `go run ./exercises/ex2`
- [out/ex2.txt](out/ex2.txt): 実行結果
- [exercises/ex3/main.go](exercises/ex3/main.go): `go run ./exercises/ex3`
- [out/ex3.txt](out/ex3.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
