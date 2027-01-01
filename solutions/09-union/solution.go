// このファイルは UNION / UNION ALL の解答です。
// 2つの名前の入力を統合します。UNION は重複を1つにまとめ、UNION ALL は重複を残して連結します。
package solution09

// UnionNames returns the distinct names that appear in either input.
//
// SQL:
//
//	SELECT name FROM customers
//	UNION
//	SELECT name FROM suppliers;
//
// 日本語の説明:
// 対応する SQL は UNION（集合演算）です。両方の入力に現れる名前を1つにまとめます。
// 実装方針は seen という集合（map）で重複判定をしながら結果を作ることです。
// 入力内の重複も入力間の重複も除去される点が、片方だけを重複除去する実装との違いです。
// 計算量の目安は時間 O(N + M)、追加メモリ O(U)（U は異なる名前の数）です。
func UnionNames(customers, suppliers []string) []string {
	// seen は「すでに出力した名前」の集合です。値の struct{} は空の印であり、中身は持ちません。
	// 容量を両入力の合計として確保し、再確保を避けます。
	seen := make(map[string]struct{}, len(customers)+len(suppliers))
	// result は UNION の結果です。最大で両入力の合計件数までしかなりません。
	result := make([]string, 0, len(customers)+len(suppliers))
	// customers の名前を順に処理します。各入力内の重複はここで初めて弾かれます。
	for _, name := range customers {
		// すでに集合にある名前は重複なのでスキップします（UNION の重複除去に対応）。
		if _, ok := seen[name]; ok {
			continue
		}
		// 初出の名前だけを集合に登録し、結果へ追加します。
		seen[name] = struct{}{}
		result = append(result, name)
	}
	// suppliers の名前を同じ規則で処理します。customers との重複も seen によって除去されます。
	for _, name := range suppliers {
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, name)
	}
	return result
}

// UnionAllNames returns every name from both inputs, keeping duplicates.
//
// SQL:
//
//	SELECT name FROM customers
//	UNION ALL
//	SELECT name FROM suppliers;
//
// 日本語の説明:
// 対応する SQL は UNION ALL（多重集合の連結）です。重複除去は一切しません。
// 実装は単なる連結であり、順序は customers のあとに suppliers が続く形になりますが、
// SQL の結果順には保証がないため、テストは順序を問わず多重集合として比較します。
// 計算量の目安は時間 O(N + M)、追加メモリ O(N + M)（結果分）です。
func UnionAllNames(customers, suppliers []string) []string {
	// 結果の容量を両入力の合計で確保します。重複を残すため長さは正確に合計と等しくなります。
	result := make([]string, 0, len(customers)+len(suppliers))
	// customers の全要素をそのまま複写します（左側の SELECT の結果）。
	// もとの入力スライスとは別スライスになるため、入力は変更されません。
	result = append(result, customers...)
	// suppliers の全要素を続けて複写します（右側の SELECT の結果）。UNION ALL なので重複も保持します。
	result = append(result, suppliers...)
	return result
}
