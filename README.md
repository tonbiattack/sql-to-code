# SQL to Code

SQLで表現できるデータ操作を、DBに委譲せずアプリケーションコードで再現する実装課題集です。
SQLの意味（JOIN・集計・集合演算・ウィンドウ関数）と、データ構造・計算量・NULLの扱いを、手を動かして学ぶことを目的としています。

## 対象者

- SQLの基本構文は読めるが、アプリケーション側で同じ処理を書いた経験が少ない方
- JOINや集計の裏側のアルゴリズム、計算量を意識したい方
- Goの標準ライブラリだけでデータ処理を書きたい方

## 必要な環境

- Go 1.23 以上
- DB・外部サービス・ネットワーク接続は不要

## 使い方

1. 課題を選び、`exercises/<ID>/README.md` でSQLと要件を読む。
2. `exercises/<ID>/exercise.go` の `panic("not implemented")` を、SQLと等価な実装に置き換える。
3. その課題だけテストする。

```sh
go test ./exercises/01-select
```

4. 解答例と解説は `solutions/<ID>/` にある。全解答のテストは次のコマンドで実行できる。

```sh
go test ./solutions/...
```

初期状態では課題のテストは未実装のため失敗します。これは正常で、CIは「課題のコンパイル」と「解答のテスト」だけを検証します。

## 課題一覧

| ID | SQL機能 | 課題 | 解答 |
| --- | --- | --- | --- |
| 01 | SELECT | [列の射影](exercises/01-select/README.md) | [解答](solutions/01-select/README.md) |
| 02 | WHERE | [条件による行の抽出](exercises/02-where/README.md) | [解答](solutions/02-where/README.md) |
| 03 | DISTINCT | [重複行の排除](exercises/03-distinct/README.md) | [解答](solutions/03-distinct/README.md) |
| 04 | ORDER BY / LIMIT / OFFSET | [複数列ソートとページング](exercises/04-order-by-limit-offset/README.md) | [解答](solutions/04-order-by-limit-offset/README.md) |
| 05 | INNER JOIN | [2つの入力の内部結合](exercises/05-inner-join/README.md) | [解答](solutions/05-inner-join/README.md) |
| 06 | LEFT JOIN | [未一致の行を残す外部結合](exercises/06-left-join/README.md) | [解答](solutions/06-left-join/README.md) |
| 07 | GROUP BY / 集計 | [グループ単位の集計](exercises/07-group-by/README.md) | [解答](solutions/07-group-by/README.md) |
| 08 | HAVING | [集計後の条件で絞り込む](exercises/08-having/README.md) | [解答](solutions/08-having/README.md) |
| 09 | UNION / UNION ALL | [結果集合の統合](exercises/09-union/README.md) | [解答](solutions/09-union/README.md) |
| 10 | INTERSECT / EXCEPT | [集合の積と差](exercises/10-intersect-except/README.md) | [解答](solutions/10-intersect-except/README.md) |
| 11 | EXISTS / NOT EXISTS | [関連行の有無で絞り込む](exercises/11-exists/README.md) | [解答](solutions/11-exists/README.md) |
| 12 | ROW_NUMBER / RANK | [グループ内順位の算出](exercises/12-row-number-rank/README.md) | [解答](solutions/12-row-number-rank/README.md) |

## 判定方針

- PostgreSQLに近い意味論を基準にします。方言やNULL順序の違いは各課題のREADMEに明記します。
- `ORDER BY` のない結果は順不同です。テストは重複を保持した多重集合として比較します。
- `ORDER BY` がある結果は順序も比較します。同順位の並びは追加のソートキーで確定させます。
- NULLはポインタで表現し、0や空文字で代用しません。
- 入力スライスは変更しません。

## リポジトリ構成

```text
README.md
LICENSE
go.mod
docs/
  SPEC.md
  CONTRIBUTING_EXERCISES.md
exercises/
  01-select/
    README.md
    cases.go
    exercise.go
    exercise_test.go
solutions/
  01-select/
    README.md
    solution.go
    solution_test.go
internal/
  testutil/
tools/
  validate/
.github/workflows/
  ci.yml
```

- `exercises/` は学習者が編集する課題です。`cases.go` に共通のテストケースがあります。
- `solutions/` は解答例です。課題側の型とテストケースを再利用するので、期待結果の乖離を防げます。
- `internal/testutil/` は順序あり・順不同の比較ヘルパーです。

## テストとCI

```sh
# 1課題だけ実行
go test ./exercises/05-inner-join

# 解答をすべて実行
go test ./solutions/...

# 課題のテストをコンパイルだけする（実行しない）
go test -run '^$' ./exercises/...

# 構成の検証
go run ./tools/validate
```

CIでは、フォーマット、課題構成の検証、`go vet`、ビルド、課題テストのコンパイル、解答テストを実行します。
未実装課題があること自体はCIの失敗理由にしません。

## 課題の追加

[CONTRIBUTING_EXERCISES.md](docs/CONTRIBUTING_EXERCISES.md) に、課題フォーマットと追加手順をまとめています。

## ライセンス

[MIT License](LICENSE)
