# 第6章 スライスとマップ

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- スライスを作り、要素を足す・消す
- 別の変数の値まで変わる理由を説明し、防ぐ
- 関数にスライスを渡したとき、何が呼び出し元に伝わるかを見分ける
- マップで値を引き、キーが無い場合を区別する
- スライスとマップを組み合わせて集計する

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch06-slices-maps
go run ./share
```

## 本との対応

### 章の最初

- [share/main.go](share/main.go): `go run ./share`
- [out/share.txt](out/share.txt): 実行結果

### 6-1 配列は代入するとコピーされる

- [array/main.go](array/main.go): `go run ./array`
- [out/array.txt](out/array.txt): 実行結果

### 6-2 スライスを作り、要素を足す

- [slice/main.go](slice/main.go): `go run ./slice`
- [out/slice.txt](out/slice.txt): 実行結果

### 6-4 append で配列が替わることがある

- [grow/main.go](grow/main.go): `go run ./grow`
- [out/grow.txt](out/grow.txt): 実行結果

### 6-6 部分スライスへの append が隣の要素を書き換える

- [overwrite/main.go](overwrite/main.go): `go run ./overwrite`
- [out/overwrite.txt](out/overwrite.txt): 実行結果

### 6-7 slices.Clone で配列を分ける

- [independent/main.go](independent/main.go): `go run ./independent`
- [out/independent.txt](out/independent.txt): 実行結果
- [clonetags/main.go](clonetags/main.go): `go run ./clonetags`
- [out/clonetags.txt](out/clonetags.txt): 実行結果

### 6-8 関数に渡したスライスで変わるもの

- [passing/main.go](passing/main.go): `go run ./passing`
- [out/passing.txt](out/passing.txt): 実行結果

### 6-9 nil スライスと空スライス

- [nilempty/main.go](nilempty/main.go): `go run ./nilempty`
- [out/nilempty.txt](out/nilempty.txt): 実行結果

### 6-10 途中に入れる・途中から消す

- [edit/main.go](edit/main.go): `go run ./edit`
- [out/edit.txt](out/edit.txt): 実行結果

### 6-11 マップで名前から値を引く

- [mapbasic/main.go](mapbasic/main.go): `go run ./mapbasic`
- [out/mapbasic.txt](out/mapbasic.txt): 実行結果

### 6-12 キーが無くてもゼロ値が返る

- [commaok/main.go](commaok/main.go): `go run ./commaok`
- [out/commaok.txt](out/commaok.txt): 実行結果

### 6-13 nil マップには書き込めない

- [nilmap/main.go](nilmap/main.go): `go run ./nilmap`
- [out/nilmap.txt](out/nilmap.txt): 実行結果

### 6-14 マップを決まった順に取り出す

- [mapsorted/main.go](mapsorted/main.go): `go run ./mapsorted`
- [out/mapsorted.txt](out/mapsorted.txt): 実行結果

### 6-15 スライスとマップを選ぶ

- [wordcount/main.go](wordcount/main.go): `go run ./wordcount`
- [out/wordcount.txt](out/wordcount.txt): 実行結果

### 6-16 アプリの部品: ブックマークの一覧とタグの集計

- [bookmark/main.go](bookmark/main.go): `go run ./bookmark`
- [out/bookmark.txt](out/bookmark.txt): 実行結果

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
