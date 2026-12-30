# 第11章 テスト

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- テストを書いて動かし、失敗の出力を読む
- テーブル駆動テストで、多くの値を試す
- ファイル・外部とのやり取り・待ち時間のあるコードをテストする
- カバレッジとベンチマークを読む
- `Store` の決まりを、どの実装でも使えるテストにする

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch11-testing
go test ./first
```

テストは、まとめて動かせます。

```bash
go test ./...
```

## 本との対応

### 章の最初

- [first/shipping.go](first/shipping.go)

### 11-1 最初のテスト

- [first/shipping_test.go](first/shipping_test.go): `go test ./first`
- [out/first.txt](out/first.txt): 実行結果

### 11-2 テーブル駆動テスト

- [shipping/shipping.go](shipping/shipping.go)
- [shipping/shipping_test.go](shipping/shipping_test.go): `go test ./shipping`
- [out/boundary.txt](out/boundary.txt): 実行結果
- [out/one.txt](out/one.txt): 実行結果

### 11-3 ファイルを使うコード

- [linecount/linecount.go](linecount/linecount.go)
- [linecount/linecount_test.go](linecount/linecount_test.go): `go test ./linecount`

### 11-4 外部とのやり取りを差し替える

- [remind/remind.go](remind/remind.go)
- [remind/remind_test.go](remind/remind_test.go): `go test ./remind`

### 11-5 待ち時間のあるコード

- [poll/poll.go](poll/poll.go)
- [poll/poll_test.go](poll/poll_test.go): `go test ./poll`
- [out/packages.txt](out/packages.txt): 実行結果

### 11-6 どこまでテストするか

- [out/cover.txt](out/cover.txt): 実行結果

### 11-7 速さを測るベンチマーク

- [join/join.go](join/join.go)
- [join/join_test.go](join/join_test.go): `go test ./join`
- [out/bench.txt](out/bench.txt): 実行結果

### 11-8 使い方を示す Example

- [shipping/example_test.go](shipping/example_test.go): `go test ./shipping`

### 11-9 アプリの部品: Store の決まりをテストにする

- [store/store_test.go](store/store_test.go): `go test ./store`
- [store/memory_test.go](store/memory_test.go): `go test ./store`
- [out/store.txt](out/store.txt): 実行結果

### 演習の答え

- [exercises/ex1/leap.go](exercises/ex1/leap.go)
- [exercises/ex1/leap_test.go](exercises/ex1/leap_test.go): `go test ./exercises/ex1`
- [exercises/ex2/greet.go](exercises/ex2/greet.go)
- [exercises/ex2/greet_test.go](exercises/ex2/greet_test.go): `go test ./exercises/ex2`
- [exercises/ex3/retry.go](exercises/ex3/retry.go)
- [exercises/ex3/retry_test.go](exercises/ex3/retry_test.go): `go test ./exercises/ex3`
- [out/exercises.txt](out/exercises.txt): 実行結果

[全部の章の一覧に戻る](../README.md)
