# 第10章 並行処理

本のこの章に載せたコードと実行結果です。

## この章で学ぶこと

- goroutineで処理を同時に進め、全部終わるまで待つ
- channelで結果を受け渡す
- データ競合を見つけて、Mutexで防ぐ
- contextで、時間切れと中止を伝える
- 複数のURLを並行に調べるツールを作る

## 動かし方

章のディレクトリに移って、例の名前を付けて実行します。

```bash
cd ch10-concurrency
go run ./sequential
```

## 本との対応

### 章の最初

- [sequential/main.go](sequential/main.go): `go run ./sequential`
- [out/sequential.txt](out/sequential.txt): 実行結果

### 10-1 goroutineで同時に進める

- [nowait/main.go](nowait/main.go): `go run ./nowait`
- [out/nowait.txt](out/nowait.txt): 実行結果
- [waitgroup/main.go](waitgroup/main.go): `go run ./waitgroup`
- [out/waitgroup.txt](out/waitgroup.txt): 実行結果

### 10-2 channelで受け渡す

- [channel/main.go](channel/main.go): `go run ./channel`
- [out/channel.txt](out/channel.txt): 実行結果
- [deadlock/main.go](deadlock/main.go): `go run ./deadlock`
- [out/deadlock.txt](out/deadlock.txt): 実行結果
- [buffered/main.go](buffered/main.go): `go run ./buffered`
- [out/buffered.txt](out/buffered.txt): 実行結果
- [closerange/main.go](closerange/main.go): `go run ./closerange`
- [out/closerange.txt](out/closerange.txt): 実行結果
- [selectfirst/main.go](selectfirst/main.go): `go run ./selectfirst`
- [out/selectfirst.txt](out/selectfirst.txt): 実行結果

### 10-3 データ競合を防ぐ

- [race/main.go](race/main.go): `go run ./race`
- [out/race.txt](out/race.txt): 実行結果
- [out/race-report.txt](out/race-report.txt): 実行結果
- [mutex/main.go](mutex/main.go): `go run ./mutex`
- [out/mutex.txt](out/mutex.txt): 実行結果

### 10-4 contextで中止を伝える

- [get/main.go](get/main.go): `go run ./get`
- [out/get.txt](out/get.txt): 実行結果
- [timeout/main.go](timeout/main.go): `go run ./timeout`
- [out/timeout.txt](out/timeout.txt): 実行結果
- [cancel/main.go](cancel/main.go): `go run ./cancel`
- [out/cancel.txt](out/cancel.txt): 実行結果

### 10-5 goroutineを残さない

- [leak/main.go](leak/main.go): `go run ./leak`
- [out/leak.txt](out/leak.txt): 実行結果
- [limit/main.go](limit/main.go): `go run ./limit`
- [out/limit.txt](out/limit.txt): 実行結果

### 10-6 複数のURLを並行に調べる

- [checker/main.go](checker/main.go): `go run ./checker`
- [out/checker.txt](out/checker.txt): 実行結果

### 10-7 アプリの部品: 同時に使える Store にする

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
