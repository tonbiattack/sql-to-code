# 01 SELECT 解答・解説

## SQLとの対応

```sql
SELECT id, name, department
FROM employees;
```

SQLのSELECTリストは、入力の各行から必要な列だけを取り出す射影（projection）です。
解答では `employees` を1回走査し、`Employee` から `EmployeeSummary` へ詰め替えています。

## アルゴリズム

1. 入力と同じ長さの結果スライスを確保する。
2. 各要素から `ID`・`Name`・`Department` をコピーする。

## 計算量

- 時間: O(N)
- 追加メモリ: O(N)（結果スライス。入力は変更しない）

## 注意点

- `Salary` を落とすだけで、行のフィルタや重複除去は行いません。
- `ORDER BY` がないので、入力順をそのまま使っても、並べ替えても正解です。
- 入力スライスを再利用して書き換えると、呼び出し元のデータを壊すため避けます。
