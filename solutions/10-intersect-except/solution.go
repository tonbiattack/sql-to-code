// このファイルは INTERSECT / EXCEPT の解答です。
// INTERSECT は両入力に共通する名前、EXCEPT は左入力にだけある名前を、どちらも重複除去して返します。
package solution10

// IntersectNames returns the distinct names that appear in both inputs.
//
// SQL:
//
//	SELECT name FROM customers
//	INTERSECT
//	SELECT name FROM suppliers;
//
// 日本語の説明:
// 対応する SQL は INTERSECT（集合の積）です。customers と suppliers の両方に現れる名前だけを返します。
// 実装方針は suppliers を集合（map）にしてから customers を走査することです。
// さらに seen の集合で結果の重複を除去します。customers 側の重複を残すと INTERSECT ALL 相当になってしまうためです。
// 計算量の目安は時間 O(N + M)、追加メモリ O(N + M) です。
func IntersectNames(customers, suppliers []string) []string {
	// inSuppliers は suppliers の名前の集合です。「右側にあるか」を O(1) で判定するための索引です。
	// suppliers 内の重複は集合にまとめることで自然に消えます。
	inSuppliers := make(map[string]struct{}, len(suppliers))
	for _, name := range suppliers {
		inSuppliers[name] = struct{}{}
	}

	// seen はすでに出力した名前の集合です。INTERSECT は重複を1つにまとめるため、二重に必要です。
	seen := make(map[string]struct{}, len(customers))
	result := make([]string, 0)
	// customers を走査し、右側の集合にもある名前だけを候補にします。
	for _, name := range customers {
		// suppliers に無い名前は積（共通部分）ではないためスキップします。
		if _, ok := inSuppliers[name]; !ok {
			continue
		}
		// すでに出力済みの名前は重複としてスキップします。
		if _, ok := seen[name]; ok {
			continue
		}
		// 両方の条件を満たした名前を集合へ登録し、結果へ追加します。
		seen[name] = struct{}{}
		result = append(result, name)
	}
	return result
}

// ExceptNames returns the distinct names that appear in customers but not in suppliers.
//
// SQL:
//
//	SELECT name FROM customers
//	EXCEPT
//	SELECT name FROM suppliers;
//
// 日本語の説明:
// 対応する SQL は EXCEPT（集合の差）です。customers にあり suppliers に無い名前だけを返します。
// 実装の骨格は INTERSECT と同じで、右側の集合への所属判定を反転させるだけです。
// 結果の重複は seen の集合で除去します。suppliers が空の場合、条件に弾かれる名前が無くなり、
// customers の重複除去結果がそのまま返ることも含めて、境界条件はこの判定だけで決まります。
// 計算量の目安は時間 O(N + M)、追加メモリ O(N + M) です。
func ExceptNames(customers, suppliers []string) []string {
	// inSuppliers は suppliers の名前の集合です。EXCEPT では「右側にある名前を除外する」ために使います。
	inSuppliers := make(map[string]struct{}, len(suppliers))
	for _, name := range suppliers {
		inSuppliers[name] = struct{}{}
	}

	// seen はすでに出力した名前の集合です。EXCEPT も重複を1つにまとめるため必要です。
	seen := make(map[string]struct{}, len(customers))
	result := make([]string, 0)
	// customers を走査し、右側の集合に無い名前だけを候補にします。
	for _, name := range customers {
		// suppliers にある名前は差集合から除外し、その他の名前だけを残します。
		if _, ok := inSuppliers[name]; ok {
			continue
		}
		// すでに出力済みの名前は重複としてスキップします。
		if _, ok := seen[name]; ok {
			continue
		}
		// 差集合に含まれる初出の名前を集合へ登録し、結果へ追加します。
		seen[name] = struct{}{}
		result = append(result, name)
	}
	return result
}
