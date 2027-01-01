// このファイルは UNION / UNION ALL 演習で使う共有テストケース（入力と期待出力）を定義する。
// 演習側と解答側の両方のテストで同じケースを使い、重複の扱いの解釈がずれないようにしている。
package exercise09

// TestCase is a shared test case used by both the exercise and the solution.
// TestCase はテスト1件分の「入力と期待出力のセット」を表す。
// Name はサブテスト名、Customers と Suppliers は各テーブルの name 列の値の集合、
// WantUnion は UNION の期待結果、WantAll は UNION ALL の期待結果に対応する。
type TestCase struct {
	Name      string
	Customers []string
	Suppliers []string
	WantUnion []string
	WantAll   []string
}

// TestCases returns the shared test cases.
// TestCases は共有テストケースの一覧を返す。
// 各ケースが「何の境界条件を確認するか」をコメントで示す。
func TestCases() []TestCase {
	return []TestCase{
		// 基本ケース: 入力をまたぐ重複（Ren が両方にある）を確認する。
		// UNION では Ren が1つにまとまるが、UNION ALL では Ren が2回残ることを検証する。
		{
			Name:      "overlapping names",
			Customers: []string{"Aki", "Ren"},
			Suppliers: []string{"Ren", "Mika"},
			WantUnion: []string{"Aki", "Ren", "Mika"},
			WantAll:   []string{"Aki", "Ren", "Ren", "Mika"},
		},
		// 入力内の重複ケース: customers 内にも重複（Aki が2回）があることを確認する。
		// UNION では入力内の重複も除去され、UNION ALL では入力内の重複も保持されることを検証する。
		{
			Name:      "duplicates within each input",
			Customers: []string{"Aki", "Aki", "Ren"},
			Suppliers: []string{"Ren"},
			WantUnion: []string{"Aki", "Ren"},
			WantAll:   []string{"Aki", "Aki", "Ren", "Ren"},
		},
		// 空入力ケース: 両方空なら UNION も UNION ALL も空になることを確認する。
		{
			Name:      "empty inputs",
			Customers: []string{},
			Suppliers: []string{},
			WantUnion: []string{},
			WantAll:   []string{},
		},
		// 片方空のケース: customers が空でも suppliers の内容がそのまま返ることを確認する。
		// UNION と UNION ALL で結果が一致すること（除去すべき重複が無い）もあわせて検証する。
		{
			Name:      "one side empty",
			Customers: []string{},
			Suppliers: []string{"Aki"},
			WantUnion: []string{"Aki"},
			WantAll:   []string{"Aki"},
		},
		// 重なり無しのケース: 共通する名前が無ければ UNION と UNION ALL が一致することを確認する。
		{
			Name:      "disjoint inputs",
			Customers: []string{"Aki"},
			Suppliers: []string{"Mika"},
			WantUnion: []string{"Aki", "Mika"},
			WantAll:   []string{"Aki", "Mika"},
		},
	}
}
