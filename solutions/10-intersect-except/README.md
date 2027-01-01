# 10 INTERSECT / EXCEPT 解答・解説

## SQLとの対応

```sql
SELECT name FROM customers
INTERSECT
SELECT name FROM suppliers;

SELECT name FROM customers
EXCEPT
SELECT name FROM suppliers;
```

INTERSECTは両方の結果に共通する行、EXCEPTは左の結果にあって右にない行を返します。どちらも重複を除去します。

## アルゴリズム

### IntersectNames

1. `suppliers` の名前を集合（`map[string]struct{}`）にする。
2. `customers` を走査し、集合に含まれ、かつまだ結果へ入れていない名前を追加する。

### ExceptNames

1. `suppliers` の名前を集合にする。
2. `customers` を走査し、集合に含まれず、かつまだ結果へ入れていない名前を追加する。

## 計算量

- 時間: 平均 O(N + M)
- 追加メモリ: O(N + M)

## 注意点

- 結果の重複を除去するため、`seen` の集合を別に持っています。`customers` 側の重複を残すと `INTERSECT ALL` のような別の意味になります。
- 入力の順序を保つ必要はありませんが、元の順序を保つ実装は結果を確認しやすいです。
- 複数列の集合演算では、列の組を比較可能な構造体にして集合のキーにします。
