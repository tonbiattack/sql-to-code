# 07 GROUP BY / 集計 解答・解説

## SQLとの対応

```sql
SELECT department,
       COUNT(*) AS employee_count,
       SUM(salary) AS total_salary,
       AVG(salary) AS average_salary
FROM employees
GROUP BY department
ORDER BY department;
```

GROUP BYは同じ `department` の行を1つのグループにまとめ、各グループに対して集計関数を適用します。
解答では `department` をキーにしたマップに「件数」と「合計」を持たせています。

## アルゴリズム

1. 入力を1回走査し、部署ごとに件数と給与合計を加算する。
2. 部署名の一覧を取り出して昇順にソートする。
3. 各部署の平均を `float64(total) / float64(count)` で計算する。

## 計算量

- 時間: 平均 O(N + G log G)（N=行数、G=部署数）
- 追加メモリ: O(G)

## 注意点

- `AVG` を `total / count`（整数除算）にすると小数が切り捨てられます。`float64` に変換してから割ります。
- 空入力ではグループが作られないので、結果は空です。`COUNT` が0の行を勝手に追加しません。
- 平均は件数と合計から求められますが、丸め誤差が問題になる場合は合計を保持する方が安全です。
- グループ化のキーが複数列になる場合は、比較可能な構造体をキーにします。
