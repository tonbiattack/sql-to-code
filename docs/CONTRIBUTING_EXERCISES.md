# 課題のフォーマットと追加手順

## 1課題の構成

1課題は `exercises/<ID>/` と `solutions/<ID>/` の対で作ります。
IDは `NN-slug` 形式（例: `05-inner-join`）です。

| ファイル | 役割 |
| --- | --- |
| `exercises/<ID>/README.md` | 課題の説明。SQL、型、仕様、制約、テスト方法 |
| `exercises/<ID>/exercise.go` | 入力・出力の型と、未実装の関数（`panic("not implemented")`） |
| `exercises/<ID>/cases.go` | 共通テストケース `TestCases()` |
| `exercises/<ID>/exercise_test.go` | テストケースを実行するテスト |
| `solutions/<ID>/solution.go` | 解答。課題パッケージの型を使う |
| `solutions/<ID>/solution_test.go` | 同じテストケースで解答を検証する |
| `solutions/<ID>/README.md` | SQLとの対応、アルゴリズム、計算量の解説 |

## 課題フォーマットで必ず書くこと

READMEには次を明記します。

1. タイトル・難易度・学習目標
2. 対応するSQL、テーブル定義と入力型
3. 実装対象の関数シグネチャ
4. サンプル入力と期待出力
5. NULL、重複、空入力、順序、欠損などの仕様
6. 制約（入力件数、許可ライブラリ、入力変更可否）
7. テストの実行方法
8. 解答・解説へのリンク

## テストケースの方針

- テストケースは `cases.go` の `TestCases()` に置き、課題と解答の両方から使います。
- `ORDER BY` のない結果は `testutil.EqualUnordered` で多重集合として比較します。
- `ORDER BY` がある結果は `testutil.EqualOrdered`（ポインタを含む場合は `EqualOrderedDeep`）で順序も比較します。
- 入力スライスを変更しないことをテストで確認します。
- 空入力・境界値・重複・NULL・未一致など、仕様の分岐を最低1件ずつ含めます。

## 追加手順

1. `exercises/<ID>/` を作り、`exercise.go` に型とシグネチャ、SQLのコメントを書く。本体は `panic("not implemented")` のままにする。
2. `cases.go` に `TestCase` と `TestCases()` を書く。
3. `exercise_test.go` で `TestCases()` を回し、結果と入力非変更を検証する。
4. `solutions/<ID>/` を作り、課題パッケージの型を使って実装する。
5. `solutions/<ID>/solution_test.go` で同じ `TestCases()` を回す。
6. `solutions/<ID>/README.md` にSQLとの対応、アルゴリズム、計算量、実務上の注意を書く。
7. 検証を実行する。

```sh
gofmt -w .
go run ./tools/validate
go vet ./...
go build ./...
go test -run '^$' ./exercises/...
go test ./solutions/... ./internal/...
```

`go run ./tools/validate` は、必須ファイルの有無、12課題のディレクトリ、解答に未実装スタブが残っていないかを確認します。
新しい課題を追加するときは `tools/validate/main.go` の `requiredExercises` にIDを追加します。

## 禁止事項

- 課題・解答でDB、SQLエンジン、ORMに処理を委譲しない。
- 標準ライブラリ以外の依存を追加しない（追加する場合は事前に相談する）。
- 期待結果をテスト側だけ書き換えて実装と乖離させない。
