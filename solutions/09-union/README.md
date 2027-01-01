# 09 UNION / UNION ALL 解答・解説

## SQLとの対応

```sql
SELECT name FROM customers
UNION
SELECT name FROM suppliers;
```

UNIONは両方の結果を統合し、重複を1つにまとめます（集合演算）。UNION ALLは重複を残したまま連結します（多重集合）。

## アルゴリズム

### UnionNames

1. `map[string]struct{}` を重複判定に使う。
2. `customers` → `suppliers` の順に走査し、未登録の名前だけを結果へ追加する。

### UnionAllNames

1. 両入力の長さの合計で結果スライスを確保する。
2. `customers` と `suppliers` を順に append する。

## 計算量

- `UnionNames`: 時間 O(N + M)、追加メモリ O(U)（Uは異なる名前の数）
- `UnionAllNames`: 時間 O(N + M)、追加メモリ O(N + M)

## 注意点

- UNIONは「各入力内の重複」も除去します。片方の入力だけを重複除去する実装では不十分です。
- UNION ALLは入力の順序を保つ実装が自然ですが、SQLの結果順は保証されないため、テストは順不同で比較します。
- 複数列を統合する場合は、比較可能なキー構造体をマップのキーにします。
