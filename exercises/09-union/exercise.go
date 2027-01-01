// このファイルは UNION と UNION ALL で2つの結果集合を統合する演習用の未実装関数を定義する。
// customers と suppliers という2つのテーブルから name 列だけを取り出す SQL を Go で再現する。
package exercise09

// UnionNames returns the distinct names that appear in either input.
//
// SQL:
//
//	SELECT name FROM customers
//	UNION
//	SELECT name FROM suppliers;
//
// UNION removes duplicates, including duplicates within each input.
// The order of the result is not specified.
//
// UnionNames は UNION 相当で、どちらか一方に現れる名前を重複なく返す。
// SQL の意味: 左の SELECT と右の SELECT の結果集合を統合し、重複行を1つにまとめる。
// 学習ポイントは重複の扱いである。UNION は単なる連結ではなく集合演算であり、
// 入力側に同じ名前が複数あっても、入力をまたいでも、結果では1つだけにする。
// 実装方針の例: map[string]bool のような集合に両入力の名前を入れ、
// 最後に集合の中身をスライスに展開する。結果の順序は仕様で定めないため問わない。
// 入力を変更せず、空入力では空の結果を返す。
func UnionNames(customers, suppliers []string) []string {
	// 学習者への課題: ここに未実装の本体を書く。
	// 考え方の流れは「名前を集合に入れる（重複は自動でまとまる） -> 集合をスライスにする」である。
	panic("not implemented")
}

// UnionAllNames returns every name from both inputs, keeping duplicates.
//
// SQL:
//
//	SELECT name FROM customers
//	UNION ALL
//	SELECT name FROM suppliers;
//
// The order of the result is not specified.
//
// UnionAllNames は UNION ALL 相当で、両入力の名前を重複を残したまま返す。
// SQL の意味: 左の SELECT と右の SELECT の結果をそのまま連結する。
// 学習ポイントは UNION との対比である。UNION ALL は重複除去をしないため、
// 同じ名前が何回現れてもその回数だけ結果に残り、多重集合として扱える。
// 実装方針の例: customers と suppliers を新しいスライスにコピーして連結する。
// 結果の順序は仕様で定めないため問わないが、元の入力スライスを変更してはいけない。
// 片方が空ならもう一方の内容がそのまま返り、両方空なら空の結果を返す。
func UnionAllNames(customers, suppliers []string) []string {
	// 学習者への課題: ここに未実装の本体を書く。
	// 考え方の流れは「新しいスライスに customers をコピー -> suppliers を続けてコピー」である。
	panic("not implemented")
}
