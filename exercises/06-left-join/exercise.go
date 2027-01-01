// このファイルは演習用の型と未実装の関数を定義する。
// LEFT JOIN（左外部結合）を、Go のハッシュ結合と SQL の NULL を表す nil ポインタで再現する土台である。

package exercise06

// Customer is a row of the customers table.
// 日本語: customers テーブルの1行（顧客1人）を表す型である。
// SQL の customers(id, name) の各列が Go のフィールドに対応する。LEFT JOIN では駆動側（左側のテーブル）になる。
type Customer struct {
	ID   int    // SQL の customers.id 列（顧客を識別する番号。結果の並び順の第1キー）
	Name string // SQL の customers.name 列（顧客名。出力の customer_name になる）
}

// Order is a row of the orders table. CustomerID is NOT NULL in this exercise.
// 日本語: orders テーブルの1行（注文1件）を表す型である。
// SQL の orders(id, customer_id) の各列が Go のフィールドに対応する。CustomerID は NOT NULL（値が必ずある）とし、この課題では NULL 同士の結合は扱わない。
type Order struct {
	ID         int // SQL の orders.id 列（注文を識別する番号。出力の order_id になる）
	CustomerID int // SQL の orders.customer_id 列（どの顧客の注文か。customers.id と一致させる結合キー）
}

// CustomerOrder is one row of the LEFT JOIN result.
// OrderID is nil when the customer has no matching order (SQL NULL).
// 日本語: LEFT JOIN の結果の1行を表す型である。
// 顧客1人と、それに対応する注文1件（または「注文なし」）を組にした出力行である。
// OrderID は *int（ポインタ型）で、一致する注文がない顧客については nil になる。これは SQL の NULL（値がない状態）に相当する。
type CustomerOrder struct {
	CustomerID   int    // SQL の c.id AS customer_id（顧客ID）
	CustomerName string // SQL の c.name AS customer_name（顧客名）
	OrderID      *int   // SQL の o.id AS order_id（注文ID）。一致する注文がない場合は nil（SQL の NULL）
}

// LeftJoin returns every customer together with each of its orders.
// Customers without orders are kept with a nil OrderID.
//
// SQL:
//
//	SELECT c.id AS customer_id, c.name AS customer_name, o.id AS order_id
//	FROM customers AS c
//	LEFT JOIN orders AS o ON o.customer_id = c.id
//	ORDER BY c.id, o.id;
//
// The result is ordered by CustomerID ascending, then OrderID ascending with
// nil (SQL NULL) last, matching PostgreSQL's default NULLS LAST for ASC.
//
// 日本語: SQL の「LEFT JOIN .. ON o.customer_id = c.id」を再現する関数である。
// 対応する SQL の意味: すべての顧客を必ず出力する。各顧客について、一致する注文が1件あればその注文と組にして1行出し、複数あれば注文の数だけ行を出す（1対多）。一致する注文がなければ、order_id が NULL の行を1行出す。逆に、どの顧客にも一致しない注文は出力しない。
// 実装方針: ハッシュ結合——まず注文側を customer_id をキーとする map（注文IDの一覧付き）に索引付けし、次に各顧客を走査して一致する注文を引く。見つからなければ nil の行を出す。最後に ORDER BY（customer_id 昇順、次に order_id 昇順・NULL は同顧客の最後）で並べる。
// 学習ポイント:
//   - なぜ map を使うのか: 各顧客の相手行（注文）を高速に探すため。customer_id → 注文IDの一覧、という形で索引を作ると、駆動側（customers）の走査1回で結合が終わる。
//   - NULL の扱い: OrderID が *int である理由は、SQL の NULL（「注文が存在しない」という状態）を表すためである。0 という値では「ID=0 の注文」と区別できない。
//   - 駆動側は customers: LEFT JOIN は左側（customers）の全行を残す。どの顧客にも一致しない注文は自然に無視される。
//   - 重複の扱い: 顧客行が重複していれば、その行数分だけ結合して結果にも重複が保持される。
//   - 並び順: customer_id 昇順、次に order_id 昇順。NULL（nil）の行は同じ顧客の一致行より後ろに置く（PostgreSQL の NULLS LAST に合わせる取り決め）。
//   - 空入力（customers が空）では空の結果を返し、入力を変更しないこと。
func LeftJoin(customers []Customer, orders []Order) []CustomerOrder {
	// TODO（学習者）: ここに実装を書く。panic を置き換えること。
	// 注文を customer_id で索引した map を作り、各顧客で引いて、見つからなければ nil の行を出し、最後に customer_id / order_id（NULL は最後）でソートするのが素直な実装である。
	panic("not implemented")
}
