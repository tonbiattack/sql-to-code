// このファイルは exercise と solution の両方で共有するテストケースを定義する。
// テストデータ自体が「何を確認するケースか」をコメントで明示し、学習者が仕様を確認できるようにする。
// intPtr は、期待値の OrderID（*int）に値を入れたポインタを作るための小さな補助関数である。

package exercise06

// intPtr は int の値を取り、そのポインタ（*int）を返す補助関数である。
// 日本語: テストの期待値で「order_id が101の行」を書くとき、nil ではなく値を持つポインタが必要なため、この関数で作る。
// SQL の NULL に相当する行はポインタなし（nil）で表すのと対になる表現である。
func intPtr(v int) *int {
	return &v
}

// TestCase is a shared test case used by both the exercise and the solution.
// 日本語: 1つのテストケースのまとまりである。
// Name はケースの説明、Customers / Orders は2つの入力テーブル（LEFT JOIN では customers が駆動側）、Want は期待する結合結果の行を表す。
type TestCase struct {
	Name      string          // ケース名（テスト実行時にサブテスト名として表示される）
	Customers []Customer      // 入力（customers テーブルの行の集合。LEFT JOIN の駆動側＝全行を残す側）
	Orders    []Order         // 入力（orders テーブルの行の集合。customer_id で索引して引く側）
	Want      []CustomerOrder // 期待する出力（customer_id 昇順、次に order_id 昇順・NULL は最後に並んだ結合行）
}

// TestCases returns the shared test cases.
// 日本語: 全テストケースの一覧を返す。
// 各ケースが境界条件の何を確認するかを、各ケースの前に日本語コメントで説明する。
func TestCases() []TestCase {
	return []TestCase{
		// ケース1: 注文がない顧客が NULL 行として残ることの基本動作の確認。
		// Aki は注文101が一致して1行出る。Ren は注文がなく、OrderID = nil（SQL の NULL）の行として1行残る。
		// これが INNER JOIN との最大の違いである（内部結合なら Ren は消える）。
		{
			Name: "keeps customers without orders",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 2, Name: "Ren"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
			},
			Want: []CustomerOrder{
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(101)},
				{CustomerID: 2, CustomerName: "Ren", OrderID: nil},
			},
		},
		// ケース2: 1人の顧客に複数の注文がある場合の確認（1対多の結合は多対側の数だけ行を作る）。
		// Aki の注文が101 と103 の2件あるため、Aki の行が2行出る。入力順が逆でも、出力は order_id 昇順に並ぶ（ORDER BY の確認）。
		{
			Name: "one customer with multiple orders",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{
				{ID: 103, CustomerID: 1},
				{ID: 101, CustomerID: 1},
			},
			Want: []CustomerOrder{
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(101)},
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(103)},
			},
		},
		// ケース3: どの顧客にも一致しない注文が無視されることの確認。
		// customer_id=9 の注文102 は出力されない。駆動側が customers であるため、余分な注文は結果に入らない。
		{
			Name: "orders of unknown customers are ignored",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
				{ID: 102, CustomerID: 9},
			},
			Want: []CustomerOrder{
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(101)},
			},
		},
		// ケース4: 注文が1件もない場合の確認。
		// 全顧客が NULL 行として残り、入力順とは異なる customer_id 昇順に並ぶことを確認する（ORDER BY の確認も兼ねる）。
		{
			Name: "no orders at all",
			Customers: []Customer{
				{ID: 2, Name: "Ren"},
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{},
			Want: []CustomerOrder{
				{CustomerID: 1, CustomerName: "Aki", OrderID: nil},
				{CustomerID: 2, CustomerName: "Ren", OrderID: nil},
			},
		},
		// ケース5: customers が空の場合の確認（境界条件）。
		// 駆動側の行が0件なら、注文があっても結合結果は空になる（NULL 行も生まれない）。
		{
			Name:      "empty customers",
			Customers: []Customer{},
			Orders:    []Order{{ID: 101, CustomerID: 1}},
			Want:      []CustomerOrder{},
		},
		// ケース6: 顧客行の重複が結果の重複として保持されることの確認。
		// 同じ顧客 (1, "Aki") が2行あるため、同じ注文101 との結合行が2行生成される。
		// 駆動側を「顧客IDで一意化」してしまう実装は、このケースで落ちる。
		{
			Name: "duplicate customer rows are preserved",
			Customers: []Customer{
				{ID: 1, Name: "Aki"},
				{ID: 1, Name: "Aki"},
			},
			Orders: []Order{
				{ID: 101, CustomerID: 1},
			},
			Want: []CustomerOrder{
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(101)},
				{CustomerID: 1, CustomerName: "Aki", OrderID: intPtr(101)},
			},
		},
	}
}
