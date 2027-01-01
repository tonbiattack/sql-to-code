// このファイルは EXISTS / NOT EXISTS 演習で使う共有テストケース（入力と期待出力）を定義する。
// 演習側と解答側の両方のテストで同じケースを使い、関連行の有無の解釈がずれないようにしている。
package exercise11

// TestCase is a shared test case used by both the exercise and the solution.
// TestCase はテスト1件分の「入力と期待出力のセット」を表す。
// Name はサブテスト名、Customers と Orders は各テーブルに相当する行の集合、
// WantWith は EXISTS の期待結果（注文のある顧客）、WantNot は NOT EXISTS の期待結果（注文の無い顧客）に対応する。
type TestCase struct {
	Name      string
	Customers []Customer
	Orders    []Order
	WantWith  []Customer
	WantNot   []Customer
}

// TestCases returns the shared test cases.
// TestCases は共有テストケースの一覧を返す。
// 各ケースが「何の境界条件を確認するか」をコメントで示す。
func TestCases() []TestCase {
	return []TestCase{
		// 基本ケース: 注文のある顧客（Aki, Ren）と無い顧客（Mika）を仕分けることを確認する。
		// 入力の customers は ID 順でない（3, 1, 2）ため、結果が ID 昇順（ORDER BY c.id）になることも検証する。
		// Aki の注文が2件あるが、EXISTS の結果では Aki が1行だけ出ることもあわせて確認する。
		{
			Name: "splits customers by the existence of orders",
			Customers: []Customer{
				{ID: 3, Name: "Mika"},
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 1},
				{ID: 103, CustomerID: 2},
			},
			WantWith: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			WantNot: []Customer{
				{ID: 3, Name: "Mika"},
			},
		},
		// 複数注文ケース: 1人の顧客に注文が2件あっても、EXISTS の結果では1行だけ出ることを確認する。
		// もし JOIN のように書くと顧客行が2行に複製されてしまうため、Semi Join であることを検証する。
		{
			Name: "multiple orders still produce one customer row",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 1},
			},
			WantWith: []Customer{
				{ID: 1, Name: "Aki"},
			},
			WantNot: []Customer{},
		},
		// 孤立注文ケース: どの顧客にも存在しない ID（9）を指す注文があっても無視されることを確認する。
		// 対応する顧客がいない orders は、EXISTS の結果にも NOT EXISTS の結果にも影響しないことを検証する。
		{
			Name: "orders of unknown customers are ignored",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 9},
			},
			WantWith: []Customer{
				{ID: 1, Name: "Aki"},
			},
			WantNot: []Customer{},
		},
		// 注文無しケース: orders が空なら EXISTS は空、NOT EXISTS は全員になることを確認する。
		// 入力順と異なる ID 順（2, 1）でも、結果が ID 昇順になることもあわせて検証する。
		{
			Name: "no orders at all",
			Customers: []Customer{
				{ID: 2, Name: "Ren"},
				{ID: 1, Name: "Aki"},
			},
			Orders:   []Order{},
			WantWith: []Customer{},
			WantNot: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
		},
		// 空入力ケース: customers が空なら、orders があっても両方の結果が空になることを確認する。
		// EXISTS / NOT EXISTS は customers 側の行を絞るものであるため、対象行が無ければ結果も空になる。
		{
			Name:      "empty customers",
			Customers: []Customer{},
			Orders:    []Order{{ID: 101, CustomerID: 1}},
			WantWith:  []Customer{},
			WantNot:   []Customer{},
		},
	}
}
