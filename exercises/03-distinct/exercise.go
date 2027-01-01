// このファイルは演習用の型と未実装の関数を定義する。
// DISTINCT による重複行の排除を、Go の map（集合）で「すでに見た組かどうか」を判定して再現する土台である。

package exercise03

// Employee is a row of the employees table.
// 日本語: employees テーブルの1行を表す型である。
// SQL の employees(id, department, city) の各列が Go のフィールドに対応する。id は重複判定には使わない。
type Employee struct {
	ID         int    // SQL の id 列（DISTINCT の対象ではないため、重複判定には使わない）
	Department string // SQL の department 列（重複判定の複合キーの一方）
	City       string // SQL の city 列（重複判定の複合キーの他方）
}

// DepartmentCity is one distinct (department, city) pair.
// 日本語: DISTINCT の結果の1行、すなわち「重複のない (department, city) の組」1つを表す型である。
// 入力行から2列を取り出し、同じ組が何行あっても1行だけ出力するために使う。
type DepartmentCity struct {
	Department string // SQL の department 列
	City       string // SQL の city 列
}

// DistinctDepartmentCities returns the distinct (department, city) pairs.
//
// SQL:
//
//	SELECT DISTINCT department, city FROM employees;
//
// The SQL query has no ORDER BY, so the order of the result is not specified.
//
// 日本語: SQL の「SELECT DISTINCT department, city FROM employees;」を再現する関数である。
// 対応する SQL の意味: department と city の組が重複する行を取り除き、異なる組だけを1行ずつ出力する。id は無視する。
// 実装方針: map を集合（Set）として使い、「すでに見た組」をキーで記録する。新しく見た組だけを結果に追加し、2回目以降はスキップする。
// 学習ポイント:
//   - なぜ map を使うのか: 組（複合キー）で重複を判定するには、探索が速いハッシュ集合が向く。DepartmentCity（構造体）は比較可能なので map のキーにできる。線形探索で全行と比較する O(N²) ではなく O(N) の解法になる。
//   - 重複の判定は「department と city の組（複合キー）」で行う。一方だけが同じ行は別の行として残す。
//   - ORDER BY がないため出力順は保証されない（map の反復順にも依存しない設計にする。テストも順序なしで比較する）。
//   - 空入力では空の結果を返し、入力を変更しないこと。
func DistinctDepartmentCities(employees []Employee) []DepartmentCity {
	// TODO（学習者）: ここに実装を書く。panic を置き換えること。
	// map[DepartmentCity]struct{} などを行集合として使い、新しい組だけを結果に積むのが素直な実装である。
	panic("not implemented")
}
