# 05 INNER JOIN 解答・解説

## SQLとの対応

```sql
SELECT o.id AS order_id, c.name AS customer_name
FROM orders AS o
INNER JOIN customers AS c
  ON o.customer_id = c.id
ORDER BY o.id, c.name;
```

INNER JOINは結合条件を満たす組み合わせだけを返します。解答では `customers` をIDごとのスライスにまとめ（ハッシュ結合）、`orders` を走査して一致する顧客名を集めています。

## アルゴリズム

1. `map[int][]Customer` を作り、顧客をIDで引けるようにする。
2. 各注文について、`CustomerID` に対応する顧客をすべて結果へ追加する。
3. 結果を `order_id` 昇順、次に `customer_name` 昇順で並べ替える。

## 計算量

- 時間: 平均 O(N + M + K log K)（N=注文数、M=顧客数、K=結果件数。K log K はソート）
- 追加メモリ: O(M + K)

## 注意点

- 顧客IDが一意なら各注文は最大1行ですが、重複を許すと1つの注文が複数行になります。マップの値をスライスにしておくと両方に対応できます。
- 未一致の注文は自然に落ちます（INNER JOINの意味）。
- ネストループでも書けますが、O(N×M) になります。ハッシュ結合との差を体感するのがこの課題の狙いです。
