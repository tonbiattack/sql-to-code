// このファイルは exercise と solution の両方で共有するテストケースを定義する。
// テストデータ自体が「何を確認するケースか」をコメントで明示し、学習者が仕様を確認できるようにする。

package exercise05

// TestCase is a shared test case used by both the exercise and the solution.
// 日本語: 1つのテストケースのまとまりである。
// Name はケースの説明、Orders / Customers は2つの入力テーブル、Want は期待する結合結果の行を表す。
type TestCase struct {
	Name      string          // ケース名（テスト実行時にサブテスト名として表示される）
	Orders    []Order         // 入力（orders テーブルの行の集合。結合の駆動側）
	Customers []Customer      // 入力（customers テーブルの行の集合。ID で索引して引く側）
	Want      []OrderCustomer // 期待する出力（order_id 昇順、次に customer_name 昇順に並んだ結合行）
}

// TestCases returns the shared test cases.
// 日本語: 全テストケースの一覧を返す。
// 各ケースが境界条件の何を確認するかを、各ケースの前に日本語コメントで説明する。
func TestCases() []TestCase {
	return []TestCase{
		// ケース1: 一致する注文だけが結合され、一致しない注文は除外されることの確認。
		// customer_id=9 の注文103 は顧客が見つからないため出力されず、101 と102 だけが残る（内部結合の基本動作）。
		{
			Name: "joins matching orders and drops unmatched ones",
			Orders: []Order{
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 2},
				{ID: 103, CustomerID: 9},
			},
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			Want: []OrderCustomer{
				{OrderID: 101, CustomerName: "Aki"},
				{OrderID: 102, CustomerName: "Ren"},
			},
		},
		// ケース2: 1人の顧客に複数の注文がある場合の確認（1対多の結合は多対側の数だけ行を作る）。
		// Aki の注文が101 と103 の2件あるため、Aki の行が2回現れる。入力順がバラバラでも、出力は order_id 昇順に並ぶ（ORDER BY の確認）。
		{
			Name: "one customer with many orders",
			Orders: []Order{
				{ID: 103, CustomerID: 1},
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 2},
			},
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			Want: []OrderCustomer{
				{OrderID: 101, CustomerName: "Aki"},
				{OrderID: 102, CustomerName: "Ren"},
				{OrderID: 103, CustomerName: "Aki"},
			},
		},
		// ケース3: 注文がない顧客は出力されないことの確認。
		// Ren には注文がないため、内部結合の結果には Ren の行は含まれない（LEFT JOIN との違いを確認するケース）。
		{
			Name: "customers without orders produce no rows",
			Orders: []Order{
				{ID: 101, CustomerID: 1},
			},
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			Want: []OrderCustomer{
				{OrderID: 101, CustomerName: "Aki"},
			},
		},
		// ケース4: orders が空の場合の確認（境界条件）。
		// 駆動側の行が0件なら、結合結果も0件になる。
		{
			Name:      "empty orders",
			Orders:    []Order{},
			Customers: []Customer{{ID: 1, Name: "Aki"}},
			Want:      []OrderCustomer{},
		},
		// ケース5: customers が空の場合の確認（境界条件）。
		// 注文はあっても相手行が1つもなければ、内部結合の結果は空になる（全件が未一致で除外される）。
		{
			Name:      "empty customers",
			Orders:    []Order{{ID: 101, CustomerID: 1}},
			Customers: []Customer{},
			Want:      []OrderCustomer{},
		},
		// ケース6: 顧客行の重複が結果の重複として保持されることの確認。
		// 同じ顧客 (1, "Aki") が2行あるため、対応する注文101 との組み合わせが2行生成される。
		// 顧客IDが一意という前提で map[ID]Customer（1件だけ保持）にすると、このケースで落ちる。
		// ハッシュ結合でも「ID → 顧客行の一覧（スライス）」として保持する必要がある。
		{
			Name: "duplicate customer rows produce duplicate results",
			Orders: []Order{
				{ID: 101, CustomerID: 1},
			},
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 1, Name: "Aki"},
			},
			Want: []OrderCustomer{
				{OrderID: 101, CustomerName: "Aki"},
				{OrderID: 101, CustomerName: "Aki"},
			},
		},
	}
}
