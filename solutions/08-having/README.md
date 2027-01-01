# 08 HAVING 解答・解説

## SQLとの対応

```sql
SELECT department,
       COUNT(*) AS employee_count,
       SUM(salary) AS total_salary
FROM employees
GROUP BY department
HAVING COUNT(*) >= $1
ORDER BY department;
```

HAVINGはグループ化と集計の**後**に適用される条件です。WHEREが行を絞るのに対し、HAVINGはグループを絞ります。
解答では、集計が終わった部署の件数を見て `count < minCount` のグループを除外しています。

## アルゴリズム

1. 部署ごとに件数と合計を集計する。
2. 部署名を昇順に並べる。
3. 各グループについて `count >= minCount` を満たすものだけを結果へ追加する。

## 計算量

- 時間: 平均 O(N + G log G)
- 追加メモリ: O(G)

## 注意点

- `HAVING COUNT(*) >= $1` は集計後の値に対する条件です。行ごとの条件（例: `salary >= 600`）をHAVINGに書くと、行数や合計の意味が変わります。
- `COUNT(*)` と `COUNT(列)` はNULLの扱いが異なります。この課題の入力はNULLを含まないため同じ結果になりますが、NULLがある場合は区別が必要です。
- 条件に合うグループがない場合、空の結果を返します。グループを1つだけ返す、といった補完はしません。
