# 06 LEFT JOIN 解答・解説

## SQLとの対応

```sql
SELECT c.id AS customer_id, c.name AS customer_name, o.id AS order_id
FROM customers AS c
LEFT JOIN orders AS o ON o.customer_id = c.id
ORDER BY c.id, o.id;
```

LEFT JOINは左側（customers）の行をすべて残します。右側（orders）に一致がなければ、右側の列はNULLになります。
この課題では `o.id` のNULLを `*int` の `nil` で表現します。0などの値で代用しません。

## アルゴリズム

1. 注文を `customer_id` ごとにまとめる。
2. 各顧客について、対応する注文IDがあれば注文の数だけ行を作る。なければ `OrderID = nil` の1行を作る。
3. `customer_id` 昇順、次に `order_id` 昇順（NULLは最後）でソートする。

## 計算量

- 時間: 平均 O(N + M + K log K)（N=顧客数、M=注文数、K=結果件数）
- 追加メモリ: O(M + K)

## 注意点

- 左側の行は必ず残します。フィルタのつもりで注文の有無をチェックして顧客を落とすと、INNER JOINの結果になります。
- 1顧客に複数注文がある場合、顧客行が複製されます。これはSQLのLEFT JOINの正しい挙動です。
- NULLは「値がない」ことを表します。`*int` を使うと、未一致と「注文IDが0」を区別できます。
- 実務では、外部結合の後に `WHERE o.id IS NULL` とすると「注文のない顧客」を抽出できます（この課題の `NOT EXISTS` に相当）。
