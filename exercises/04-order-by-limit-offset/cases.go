// このファイルは exercise と solution の両方で共有するテストケースを定義する。
// テストデータ自体が「何を確認するケースか」をコメントで明示し、学習者が仕様を確認できるようにする。
// base は全ケースで共有する入力（ソート前の元の順序）であり、ソート後にどう並ぶかを確認するための土台である。

package exercise04

// TestCase is a shared test case used by both the exercise and the solution.
// 日本語: 1つのテストケースのまとまりである。
// Name はケースの説明、Input は employees テーブルの入力行、Limit / Offset は SQL の $1 / $2、Want は期待する出力行を表す。
type TestCase struct {
	Name   string            // ケース名（テスト実行時にサブテスト名として表示される）
	Input  []Employee        // 入力（employees テーブルの行の集合、未ソートの順序で与えられる）
	Limit  int               // LIMIT $1（返す最大行数）
	Offset int               // OFFSET $2（先頭から読み飛ばす行数）
	Want   []EmployeeSummary // 期待する出力（ソートし、limit / offset を適用した後の1ページ）
}

// TestCases returns the shared test cases.
// 日本語: 全テストケースの一覧を返す。
// 各ケースが境界条件の何を確認するかを、各ケースの前に日本語コメントで説明する。
func TestCases() []TestCase {
	// 共有する入力 base。ソート後（salary DESC, id ASC）は Ren(700), Mika(600), Aki(600), Sora(500) の順になる。
	// salary=600 で同点の Mika(id=2) と Aki(id=3) があり、第2キー（id 昇順）で順序が決まることを確認できるデータである。
	base := []Employee{
		{ID: 3, Name: "Aki", Salary: 600},
		{ID: 1, Name: "Ren", Salary: 700},
		{ID: 2, Name: "Mika", Salary: 600},
		{ID: 4, Name: "Sora", Salary: 500},
	}
	return []TestCase{
		// ケース1: 複数キーソート（salary 降順、次に id 昇順）の確認。
		// limit=10 で全件を要求し、ソート結果全体が期待どおりかを見る。同点の600は id の小さい Mika が先に来る。
		{
			Name:   "orders by salary desc then id asc",
			Input:  base,
			Limit:  10,
			Offset: 0,
			Want: []EmployeeSummary{
				{ID: 1, Name: "Ren", Salary: 700},
				{ID: 2, Name: "Mika", Salary: 600},
				{ID: 3, Name: "Aki", Salary: 600},
				{ID: 4, Name: "Sora", Salary: 500},
			},
		},
		// ケース2: LIMIT / OFFSET がソート後に適用されることの確認。
		// 先頭1行（Ren）を読飛ばして次の2行を返す。切り取りを先にやると別の行が残ってしまい、順序の意味が変わることを検出する。
		{
			Name:   "applies limit and offset after sorting",
			Input:  base,
			Limit:  2,
			Offset: 1,
			Want: []EmployeeSummary{
				{ID: 2, Name: "Mika", Salary: 600},
				{ID: 3, Name: "Aki", Salary: 600},
			},
		},
		// ケース3: offset が行数を超える場合の確認（境界条件）。
		// 4行しかないテーブルで offset=10 を指定しても、エラーにはならず空の結果が返ることを確認する。
		{
			Name:   "offset past the end",
			Input:  base,
			Limit:  5,
			Offset: 10,
			Want:   []EmployeeSummary{},
		},
		// ケース4: limit == 0 の確認（境界条件）。
		// 返す行数が0なら、元のデータに関係なく空の結果になることを確認する。
		{
			Name:   "limit zero returns no rows",
			Input:  base,
			Limit:  0,
			Offset: 0,
			Want:   []EmployeeSummary{},
		},
		// ケース5: limit / offset が負値の場合の確認。
		// この課題独自の取り決めで、負値は0として扱う。limit=-1 は0とみなされるため、offset の扱いに関わらず結果は空になる。
		{
			Name:   "negative limit and offset are treated as zero",
			Input:  base,
			Limit:  -1,
			Offset: -5,
			Want:   []EmployeeSummary{},
		},
		// ケース6: offset だけが負値の場合の確認。
		// offset=-1 は0として扱われ、先頭から limit=1 行（給与最大の Ren）が返ることを確認する。
		// 「負値の offset は先頭」と「limit が負なら空」（ケース5）を区別して確認するケースである。
		{
			Name: "negative offset starts from the first row",
			Input: []Employee{
				{ID: 2, Name: "Mika", Salary: 600},
				{ID: 1, Name: "Ren", Salary: 700},
			},
			Limit:  1,
			Offset: -1,
			Want: []EmployeeSummary{
				{ID: 1, Name: "Ren", Salary: 700},
			},
		},
		// ケース7: 空入力の確認（境界条件）。
		// 行が0件でも空の結果を返すことを確認する。
		{
			Name:   "empty input",
			Input:  []Employee{},
			Limit:  10,
			Offset: 0,
			Want:   []EmployeeSummary{},
		},
	}
}
