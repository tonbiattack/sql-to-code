# 03 DISTINCT 解答・解説

## SQLとの対応

```sql
SELECT DISTINCT department, city
FROM employees;
```

DISTINCTはSELECTリストの値の組で重複を判定します。この課題では `(department, city)` が複合キーです。
`id` はSELECTリストにないので、比較に使いません。

## アルゴリズム

1. `map[DepartmentCity]struct{}` を「見たことのある組」の集合として使う。
2. 各従業員の `(Department, City)` を作り、未登録なら結果へ追加して登録する。

`DepartmentCity` は比較可能な構造体なので、そのままマップのキーにできます。

## 計算量

- 時間: 平均 O(N)
- 追加メモリ: O(U)（Uは異なる組の数）

## 注意点

- `id` まで含めてしまうと、同じ部署・都市の行がすべて残ってしまいます。
- 出力順は問われませんが、入力順に保つ実装はデバッグしやすいです。
- 列が増えた場合は、比較可能なキー構造体を作るか、文字列へエンコードするなどの工夫が必要です。
