# 12 ROW_NUMBER / RANK 解答・解説

## SQLとの対応

```sql
SELECT department,
       name,
       salary,
       ROW_NUMBER() OVER (PARTITION BY department ORDER BY salary DESC, id ASC) AS row_number,
       RANK()       OVER (PARTITION BY department ORDER BY salary DESC) AS rank
FROM employees
ORDER BY department, row_number;
```

- `PARTITION BY department` → 部署ごとにグループ化する
- `ROW_NUMBER() OVER (... ORDER BY salary DESC, id ASC)` → グループ内で一意な連番
- `RANK() OVER (... ORDER BY salary DESC)` → 同額なら同順位、次の順位は飛ぶ

## アルゴリズム

1. 従業員を部署ごとにまとめる。
2. 部署名を昇順に並べる。
3. 各グループを `salary` 降順、`id` 昇順にソートする。
4. 先頭から順に `row_number = i + 1` を振る。`rank` は、先頭または前の行と給与が異なるときだけ `i + 1` に更新する。
5. 部署順・row_number順のまま結果へ追加する。

## 計算量

- 時間: O(N log N)
- 追加メモリ: O(N)

## 注意点

- `ROW_NUMBER` は同額でも必ず一意な番号になります。同額の並びを決めるために `id` を追加キーにしています。
- `RANK` は同額で同順位になり、次の順位が飛びます（1, 1, 3）。飛ばさない `DENSE_RANK`（1, 1, 2）との違いを確認してください。
- 並び順のキーが同額だけで決まらない場合、結果の順序はSQLでも不定です。仕様で追加キーを明記する必要があります。
- 実務では、ウィンドウ関数をアプリケーションで再現するときは「パーティションごとにソートして走査」が基本形になります。
