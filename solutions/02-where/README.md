# 02 WHERE 解答・解説

## SQLとの対応

```sql
SELECT id, name, department, salary
FROM employees
WHERE salary >= $1
ORDER BY id;
```

WHEREは行ごとの述語です。解答では各 `Employee` の `Salary` を `minSalary` と比較し、条件を満たす行だけを結果へ追加します。
`ORDER BY id` は絞り込みの後に行うソートに対応します。

## アルゴリズム

1. 入力を1回走査し、`Salary >= minSalary` の行を新しいスライスへコピーする。
2. 結果を `ID` の昇順に並べ替える。

## 計算量

- 時間: O(N log N)（走査 O(N) + ソート O(K log K)、Kは一致行数）
- 追加メモリ: O(K)（結果スライス）

## 注意点

- 境界は `>=` です。`>` にすると `salary == minSalary` の行が落ちます。
- 絞り込み後のスライスだけをソートすれば、入力スライスの順序を変更せずに済みます。
- ソートのキーが一意でない場合は、`ORDER BY` の追加キーを仕様で決めます。この課題は `ID` が一意という前提です。
