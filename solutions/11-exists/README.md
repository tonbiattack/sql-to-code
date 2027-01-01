# 11 EXISTS / NOT EXISTS 解答・解説

## SQLとの対応

```sql
SELECT c.id, c.name
FROM customers AS c
WHERE EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
ORDER BY c.id;

SELECT c.id, c.name
FROM customers AS c
WHERE NOT EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
ORDER BY c.id;
```

EXISTSは相関サブクエリで、外側の顧客ごとに関連する注文が存在するかを問います。
結果は「顧客1行につき、関連行の有無」だけなので、注文が複数あっても顧客は複製されません（Semi Join）。
NOT EXISTSはその否定（Anti Join）です。

## アルゴリズム

1. `orders` の `CustomerID` を集合（`map[int]struct{}`）にまとめる。
2. 各顧客について、IDが集合に含まれるかどうかで振り分ける。
3. 結果を `ID` 昇順にソートする。

## 計算量

- 時間: 平均 O(N + M + K log K)（N=顧客数、M=注文数、K=結果件数）
- 追加メモリ: O(M + K)

## 注意点

- EXISTSは「存在するか」だけを見るので、注文の数だけ顧客を増やすINNER JOINとは結果が異なります。
- NOT EXISTSは「NOT IN」と似ていますが、NULLの扱いが異なります。サブクエリにNULLが含まれる場合、`NOT IN` は空の結果になり得ます。EXISTS/NOT EXISTSはこの罠を避けやすい書き方です。
- 注文が1件もない場合、NOT EXISTSは全顧客を返します（集合が空なので）。
