# 04 ORDER BY / LIMIT / OFFSET 解答・解説

## SQLとの対応

```sql
SELECT id, name, salary
FROM employees
ORDER BY salary DESC, id ASC
LIMIT $1 OFFSET $2;
```

- `ORDER BY salary DESC, id ASC` → `sort.Slice` の比較関数（給与の降順、同値ならIDの昇順）
- `LIMIT` / `OFFSET` → ソート後のスライスに対する `[offset:end]` の切り出し

## アルゴリズム

1. 負の `limit` / `offset` を0に補正し、0件なら早期に返す。
2. 入力をコピーしてからソートする。入力を直接ソートすると呼び出し元の順序が変わるため。
3. `offset + limit` を末尾で切り詰め、その範囲を `EmployeeSummary` へ詰め替える。

## 計算量

- 時間: O(N log N)
- 追加メモリ: O(N)（コピーと結果）

## 注意点

- ソートキーが一意でないと、`LIMIT` で返る行が実行ごとに変わり得ます。`id` を第2キーにして順序を確定させています。
- `OFFSET` は先頭から読み飛ばすため、大きなページ番号では非効率です。実務ではキーセットページネーション（`WHERE (salary, id) < ...`）を検討します。
- 全件ソートせず上位K件だけ必要なら、サイズKのヒープで O(N log K) にできます。
