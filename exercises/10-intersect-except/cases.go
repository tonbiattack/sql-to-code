// このファイルは INTERSECT / EXCEPT 演習で使う共有テストケース（入力と期待出力）を定義する。
// 演習側と解答側の両方のテストで同じケースを使い、集合演算の解釈がずれないようにしている。
package exercise10

// TestCase is a shared test case used by both the exercise and the solution.
// TestCase はテスト1件分の「入力と期待出力のセット」を表す。
// Name はサブテスト名、Customers と Suppliers は各テーブルの name 列の値の集合、
// WantIntersect は INTERSECT の期待結果、WantExcept は EXCEPT の期待結果に対応する。
type TestCase struct {
	Name          string
	Customers     []string
	Suppliers     []string
	WantIntersect []string
	WantExcept    []string
}

// TestCases returns the shared test cases.
// TestCases は共有テストケースの一覧を返す。
// 各ケースが「何の境界条件を確認するか」をコメントで示す。
func TestCases() []TestCase {
	return []TestCase{
		// 基本ケース: 共通する Ren と customers だけの Aki を確認する。
		// INTERSECT が「両方にあるもの」、EXCEPT が「左にだけあるもの」であることを検証する。
		{
			Name:          "overlapping names",
			Customers:     []string{"Aki", "Ren"},
			Suppliers:     []string{"Ren", "Mika"},
			WantIntersect: []string{"Ren"},
			WantExcept:    []string{"Aki"},
		},
		// 入力内の重複ケース: 両入力に重複（Aki が2回、Ren が2回）があることを確認する。
		// INTERSECT も EXCEPT も集合演算であり、結果の重複は除去されることを検証する。
		{
			Name:          "duplicates within each input",
			Customers:     []string{"Aki", "Aki", "Ren"},
			Suppliers:     []string{"Ren", "Ren"},
			WantIntersect: []string{"Ren"},
			WantExcept:    []string{"Aki"},
		},
		// 左が空のケース: customers が空なら INTERSECT も EXCEPT も空になることを確認する。
		// EXCEPT の左辺が空集合なら差集合も空であることを検証する。
		{
			Name:          "empty customers",
			Customers:     []string{},
			Suppliers:     []string{"Aki"},
			WantIntersect: []string{},
			WantExcept:    []string{},
		},
		// 右が空のケース: suppliers が空なら INTERSECT は空、EXCEPT は customers そのものになることを確認する。
		// 引くものが無いため差集合が左辺の集合になる境界条件を検証する。
		{
			Name:          "empty suppliers",
			Customers:     []string{"Aki"},
			Suppliers:     []string{},
			WantIntersect: []string{},
			WantExcept:    []string{"Aki"},
		},
		// 重なり無しのケース: 共通する名前が無いとき INTERSECT が空、EXCEPT が左辺全部になることを確認する。
		{
			Name:          "no overlap",
			Customers:     []string{"Aki"},
			Suppliers:     []string{"Mika"},
			WantIntersect: []string{},
			WantExcept:    []string{"Aki"},
		},
		// 全件一致のケース: 同じ名前だけのとき INTERSECT がその名前、EXCEPT が空になることを確認する。
		// 差集合が空になる境界条件を検証する。
		{
			Name:          "all names overlap",
			Customers:     []string{"Aki"},
			Suppliers:     []string{"Aki"},
			WantIntersect: []string{"Aki"},
			WantExcept:    []string{},
		},
	}
}
