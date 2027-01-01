# SQL to Code — 初期仕様書

## 1. 目的

SQLで表現できるデータ操作を、アプリケーションコードで再現する実装課題集を作る。
SQLの意味、データ構造、計算量、DBとアプリケーションの責務分担を学習することが目的。

- SQLを読んで、同じ結果を返す関数を実装する。
- JOIN、集計、集合演算、ウィンドウ関数などを段階的に理解する。
- 正しさだけでなく、アルゴリズムによる性能差を学ぶ。

## 2. 初期スコープ

- Gitで取得できる、ローカル実行型の課題集。
- 最初の実装言語は Go を暫定採用する。標準ライブラリを中心に実装し、将来は他言語の課題も追加できる構成にする。
- 各課題には SQL、入力データ、期待出力、未実装関数、自動テストを用意する。
- 解答・解説は課題本体と分離する。
- MVPは基本〜中級の12課題。上級課題と性能比較は段階的に追加する。

### 非対象

ゲーム化、Web UI、ランキング、アカウント管理、オンライン採点、任意のSQLを解析・変換するツール、DBエンジンの完全実装は初期対象外。
学習者の解答でDB・SQLエンジン・ORMに処理を委譲することも不可。テスト用の参照実装としてSQLを使うことは将来検討する。

## 3. 学習フロー

1. 課題のREADMEでSQLと要件を読む。
2. 指定された型・関数シグネチャでSQLと等価なロジックを書く。
3. `go test ./exercises/...` または対象課題のテストを実行する。
4. 解答・解説を確認し、計算量や注意点を振り返る。
5. 性能比較がある課題は `go test -bench=. <対象パッケージ>` で比較する。

## 4. 課題カタログ

### MVP

| ID | SQL機能 | 実装内容 | 主な学習ポイント |
| --- | --- | --- | --- |
| 01 | SELECT | 構造体から必要な列を射影 | DTO・データ変換 |
| 02 | WHERE | 条件に合う行を抽出 | 述語・境界値 |
| 03 | DISTINCT | 重複行を排除 | Set・複合キー |
| 04 | ORDER BY / LIMIT / OFFSET | 複数列ソートとページング | 比較関数・安定性 |
| 05 | INNER JOIN | 2つの入力を結合 | 1対多・多対多 |
| 06 | LEFT JOIN | 未一致の左行も残す | NULL・外部結合 |
| 07 | GROUP BY / COUNT / SUM / AVG | グループ単位で集計 | Map・集計状態 |
| 08 | HAVING | 集計後の条件で絞り込む | WHEREとの違い |
| 09 | UNION / UNION ALL | 結果集合を統合 | 重複の扱い |
| 10 | INTERSECT / EXCEPT | 集合の積・差 | Set |
| 11 | EXISTS / NOT EXISTS | 関連行の有無で絞り込む | Semi/Anti Join |
| 12 | ROW_NUMBER / RANK | グループ内順位を算出 | パーティション・同順位 |

### 拡張候補

- FULL OUTER JOIN、複合キーJOIN、複数テーブルJOIN、自己JOIN
- CASE、NULLIF、COALESCE、NULLを含む三値論理
- DENSE_RANK、LAG/LEAD、累積SUM、移動平均
- 相関サブクエリ、CTE、再帰CTE（組織階層・グラフ探索）
- Nested Loop Join / Hash Join / Sort Merge Join の実装とベンチマーク
- 実務ケース: API横断JOIN、キャッシュとDBの突合、重複検知、マスターデータ付与

## 5. 課題フォーマット

各課題で次を明示する。

1. タイトル・難易度・学習目標
2. 対応するSQL、テーブル定義と入力型
3. 実装対象の関数シグネチャ
4. サンプル入力と期待出力
5. NULL、重複、空入力、順序、欠損などの仕様
6. 制約（入力件数、許可ライブラリ、入力変更可否）
7. 自動テスト（基本ケース・境界条件・回帰）
8. 別ファイルの解説（SQLとの対応、時間/空間計算量、実務で使う条件）

### 例: INNER JOIN

**SQL**

```sql
SELECT o.id AS order_id, c.name AS customer_name
FROM orders AS o
INNER JOIN customers AS c
  ON o.customer_id = c.id
ORDER BY o.id, c.name;
```

**入力**

- orders: (101, 1), (102, 2), (103, 9)
- customers: (1, "Aki"), (2, "Ren")

**出力**

- (101, "Aki"), (102, "Ren")

```go
type Order struct {
    ID         int
    CustomerID int
}
type Customer struct {
    ID   int
    Name string
}
type OrderCustomer struct {
    OrderID      int
    CustomerName string
}
func Join(orders []Order, customers []Customer) []OrderCustomer {
    // TODO: SQLと等価な結果を返す
    panic("not implemented")
}
```

課題の顧客IDが一意という制約を明記する。別の発展課題では複数一致を許し、全組み合わせが出力されることを確認する。
結合自体は Hash Join なら平均 O(N+M+K)（Kは結果件数）、追加で ORDER BY に対応するソートコストがかかる。

## 6. SQL互換性・判定方針

- SQLの構文パーサーは実装しない。課題ごとのSQLと等価な関数を実装する。
- PostgreSQLに近い意味論を基準とするが、方言・NULL順序などの差異は各課題で明示する。
- ORDER BYのない結果は順不同。テストは、重複を維持した多重集合として比較する。
- ORDER BYがある場合は順序も比較する。同順位の並びが必要なら追加のソートキーをSQLと仕様に明記する。
- NULL対応課題ではポインタや明示的なNullable型を使う。NULLを0や空文字で代用しない。
- NULL同士の等価JOINは成立しない。NULLを含む条件、集計、集合演算、外部結合は各SQL演算の意味に合わせる。
- COUNT(*)とCOUNT(列)、空集合でのSUM/AVGなどの差を明示する。未導入のNULLや数値オーバーフローは入力制約で除外する。
- 入力を破壊しないことを原則とする。

## 7. ディレクトリ構成案

```text
README.md
docs/
  SPEC.md
  CONTRIBUTING_EXERCISES.md
go.mod
exercises/
  01-select/
    README.md
    exercise.go
    exercise_test.go
  05-inner-join/
    README.md
    exercise.go
    exercise_test.go
solutions/
  01-select/
    solution.go
    solution_test.go
    README.md
  05-inner-join/
    solution.go
    solution_test.go
    README.md
.github/workflows/
  ci.yml
```

課題の未実装関数は初期状態で合格しないことが正常。CIでは解答の正当性に加え、課題のコンパイル、必須ファイルの検証を実行する。可能なら共通テストケースを課題・解答で再利用し、期待結果の乖離を防ぐ。

## 8. 性能・品質

- まずSQLと等価な結果を返すことを優先する。
- 必要に応じてMap、Set、ソート、二分探索などを比較する。
- ベンチマークでは決定的な入力（固定seed）を使い、データ生成時間を除き、allocs/op・B/opを測定する。
- 実時間を一律の合格条件にせず、入力サイズごとの傾向と理論計算量を解説する。
- DB JOINより常にアプリケーションJOINが有利とは限らない。転送量・整合性・メモリ・DBの最適化を踏まえて説明する。

## 9. MVP完了条件

- [ ] READMEから目的、対象者、実行方法が分かる。
- [ ] 独立した12課題をローカルで実行できる。
- [ ] SQL、入出力例、未実装コード、正常系と境界条件のテストが揃う。
- [ ] 解答と解説を課題とは別に参照できる。
- [ ] 全解答のテストがCIで成功する。
- [ ] JOIN課題では重複・欠損・空入力の仕様と計算量が明確。
- [ ] DBや外部サービスなしで学習できる。

## 10. 将来の方針

課題集としての価値を優先し、Go版が安定してからTypeScript・Rust・Python等の対応や追加課題を検討する。UIやゲーム化は必須ではない。
