// このファイルは演習用の型と未実装の関数を定義する。
// INNER JOIN（内部結合）を、Go のハッシュ結合（map で相手行を引く方式）で再現する土台である。

package exercise05

// Order is a row of the orders table.
// 日本語: orders テーブルの1行（注文1件）を表す型である。
// SQL の orders(id, customer_id) の各列が Go のフィールドに対応する。CustomerID は結合条件（JOIN .. ON）のキーである。
type Order struct {
	ID         int // SQL の orders.id 列（注文を識別する番号。出力の order_id になる）
	CustomerID int // SQL の orders.customer_id 列（どの顧客の注文か。customers.id と一致させる結合キー）
}

// Customer is a row of the customers table.
// 日本語: customers テーブルの1行（顧客1人）を表す型である。
// SQL の customers(id, name) の各列が Go のフィールドに対応する。
type Customer struct {
	ID   int    // SQL の customers.id 列（顧客を識別する番号。結合キー orders.customer_id と照合する）
	Name string // SQL の customers.name 列（顧客名。出力の customer_name になる）
}

// OrderCustomer is one joined row.
// 日本語: 結合結果の1行を表す型である。
// 注文1件と、それに対応する顧客の名前を組にした出力行である。注文がない顧客や、顧客が見つからない注文はこの行にはならない（内部結合）。
type OrderCustomer struct {
	OrderID      int    // SQL の o.id AS order_id（注文ID）
	CustomerName string // SQL の c.name AS customer_name（一致した顧客の名前）
}

// Join returns each order paired with its customer's name.
//
// SQL:
//
//	SELECT o.id AS order_id, c.name AS customer_name
//	FROM orders AS o
//	INNER JOIN customers AS c
//	  ON o.customer_id = c.id
//	ORDER BY o.id, c.name;
//
// Customer.ID is unique in this exercise.
//
// 日本語: SQL の「INNER JOIN .. ON o.customer_id = c.id」を再現する関数である。
// 対応する SQL の意味: 各注文について、customer_id が一致する顧客行を探し、注文IDと顧客名の組を1行ずつ出力する。一致しない注文は出力せず、注文がない顧客も出力しない（＝内部結合は両側で一致した行だけを残す）。
// 実装方針: ハッシュ結合——まず顧客側を ID をキーとする map に索引付け（一覧化）し、次に注文を1件ずつ走査して、map で顧客を引く。最後に ORDER BY（order_id 昇順、次に customer_name 昇順）で並べる。
// 学習ポイント:
//   - なぜ map を使うのか: 結合は「各注文の相手行を高速に探す」操作であり、ID をキーにした map は 1回の検索を平均 O(1) にする。素朴な二重ループは O(N×M) になる。
//   - 未一致の除外: orders.customer_id に対応する顧客がなければ、その注文は INNER JOIN では消える。注文のない顧客も、駆動側（orders）を走査する方式では自然に出力されない。
//   - 重複の扱い: この課題では顧客IDが一意という前提は置かない。同じIDの顧客行が複数あれば、1つの注文に対して複数の組み合わせ（行）が生成される（入力の重複を保持する）。
//   - 並び順: ORDER BY o.id, c.name により、order_id 昇順、同じ注文IDの中では customer_name 昇順に並べる。
//   - 空入力（どちらか一方、または両方が空）では空の結果を返し、入力を変更しないこと。
func Join(orders []Order, customers []Customer) []OrderCustomer {
	// TODO（学習者）: ここに実装を書く。panic を置き換えること。
	// 顧客を ID で索引した map を作り、各注文で引いて組み合わせを作り、最後に order_id / customer_name でソートするのが素直な実装である。
	panic("not implemented")
}
