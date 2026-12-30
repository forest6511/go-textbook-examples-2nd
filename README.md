# Go言語の教科書 第2版 サンプルコード

書籍『Go言語の教科書: 基礎からWebアプリ開発まで』第2版のサンプルコードです。本に載せたコードと実行結果がすべて入っています。

## 準備

Go 1.27 以降が必要です。`go version` で確かめてください。入れ方は、本の 1-1 にあります。

```bash
git clone https://github.com/forest6511/go-textbook-examples-2nd.git
cd go-textbook-examples-2nd
```

## 使い方

本のコードの上には `ch06-slices-maps/share/main.go` のような名前が書いてあります。これが、このページの中の場所です。

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch06-slices-maps
go run ./share
```

本に「（抜粋）」「（続き）」とあるコードは、ファイルの一部です。全体は、このページで見られます。

## 章の一覧

章のページを開くと、本の節・コード・実行結果の対応が見られます。

- [ch01-hello](ch01-hello/) 第1章 Goを動かす
- [ch02-variables-types](ch02-variables-types/) 第2章 変数と型
- [ch03-control-flow](ch03-control-flow/) 第3章 条件分岐と繰り返し
- [ch04-functions](ch04-functions/) 第4章 関数
- [ch05-structs-pointers-methods](ch05-structs-pointers-methods/) 第5章 構造体・ポインタ・メソッド
- [ch06-slices-maps](ch06-slices-maps/) 第6章 スライスとマップ
- [ch07-interfaces](ch07-interfaces/) 第7章 インターフェース
- [ch08-errors](ch08-errors/) 第8章 エラー処理
- [ch09-generics](ch09-generics/) 第9章 ジェネリクス
- [ch10-concurrency](ch10-concurrency/) 第10章 並行処理
- [ch11-testing](ch11-testing/) 第11章 テスト
- [ch12-standard-library](ch12-standard-library/) 第12章 標準ライブラリ
- [ch13-packages](ch13-packages/) 第13章 パッケージとモジュール
- [ch14-http-server](ch14-http-server/) 第14章 HTTPサーバー
- [ch15-database](ch15-database/) 第15章 データベースとREST API
- [ch16-bookmark-app](ch16-bookmark-app/) 第16章 実践: ブックマーク管理アプリ

## ディレクトリの名前

- `broken`: わざとエラーにした例。エラーの読み方を本で説明しています
- `exercises`: 演習の答え
- `out`: 本に載せた実行結果。時刻や処理時間は、実行するたびに変わります

## 注意

学習用のコードです。第16章のアプリにはログインの機能が無いので、自分のパソコンの中だけで動かしてください。

## ライセンス

[MIT License](LICENSE)
