// このファイルは INTERSECT と EXCEPT で名前の集合の積と差を求める演習用の未実装関数を定義する。
// 09 の UNION が「和」であったのに対し、こちらは「両方にあるもの」と「左にだけあるもの」を扱う。
package exercise10

// IntersectNames returns the distinct names that appear in both inputs.
//
// SQL:
//
//	SELECT name FROM customers
//	INTERSECT
//	SELECT name FROM suppliers;
//
// INTERSECT removes duplicates from the result.
// The order of the result is not specified.
//
// IntersectNames は INTERSECT 相当で、両方の入力に現れる名前を重複なく返す。
// SQL の意味: 左の SELECT と右の SELECT の結果集合の積集合を求める。
// 学習ポイントは重複の扱いである。INTERSECT は集合演算であり、結果の重複は除去される。
// そのため入力側に同じ名前が何回あっても、結果には1つだけ現れる（EXCEPT ALL のような多重集合版は扱わない）。
// 実装方針の例: まず suppliers の名前を集合に入れ、次に customers を走査して
// その集合にある名前だけを拾う。あわせて「拾い済み」の集合で結果の重複を防ぐ。
// 結果の順序は仕様で定めないため問わない。入力を変更せず、空入力では空の結果を返す。
func IntersectNames(customers, suppliers []string) []string {
	// 学習者への課題: ここに未実装の本体を書く。
	// 考え方の流れは「suppliers を集合にする -> customers から集合にある名前を拾う（重複は除く）」である。
	panic("not implemented")
}

// ExceptNames returns the distinct names that appear in customers but not in suppliers.
//
// SQL:
//
//	SELECT name FROM customers
//	EXCEPT
//	SELECT name FROM suppliers;
//
// EXCEPT removes duplicates from the result.
// The order of the result is not specified.
//
// ExceptNames は EXCEPT 相当で、customers にだけ現れる名前を重複なく返す。
// SQL の意味: 左の SELECT の結果集合から、右の SELECT に現れる名前をすべて取り除く（差集合）。
// 学習ポイントは重複の扱いである。EXCEPT も集合演算であり、結果の重複は除去される。
// そのため suppliers が空なら、結果は customers の重複除去結果そのものになる。
// 実装方針の例: suppliers の名前を集合に入れ、customers からその集合に無い名前だけを拾う。
// IntersectNames とは「集合にあるもの/無いもの」の判定が逆になる点が対比ポイントである。
// 結果の順序は仕様で定めないため問わない。入力を変更せず、空入力では空の結果を返す。
func ExceptNames(customers, suppliers []string) []string {
	// 学習者への課題: ここに未実装の本体を書く。
	// 考え方の流れは「suppliers を集合にする -> customers から集合に無い名前を拾う（重複は除く）」である。
	panic("not implemented")
}
