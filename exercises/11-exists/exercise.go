// このファイルは EXISTS と NOT EXISTS で関連行の有無により顧客を絞り込む演習用の型と未実装関数を定義する。
// customers と orders という2つのテーブルを、相関サブクエリの意味でつなぐ SQL を Go で再現する。
package exercise11

// Customer is a row of the customers table.
// Customer は SQL の customers テーブルの1行に対応する。
// ID は主キー（id 列）で、orders.customer_id と突き合わせるためのキーになる。
// Name は顧客名（name 列）である。
type Customer struct {
	ID   int
	Name string
}

// Order is a row of the orders table.
// Order は SQL の orders テーブルの1行に対応する。
// ID は注文の主キー（id 列）だが、この演習では突き合わせに使わない。
// CustomerID は注文した顧客の ID（customer_id 列）で、Customer.ID と一致するものが関連行になる。
type Order struct {
	ID         int
	CustomerID int
}

// CustomersWithOrders returns customers that have at least one order.
//
// SQL:
//
//	SELECT c.id, c.name
//	FROM customers AS c
//	WHERE EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
//	ORDER BY c.id;

// CustomersWithOrders は注文が1件以上ある顧客だけを返す（EXISTS 相当）。
// SQL の意味: customers の各行について、customer_id がその顧客の id と一致する orders が
// 1件でも存在するかを調べ、存在する顧客だけを残す。結果は customers の列だけ（id, name）で、
// id の昇順に返す。
// 学習ポイントは EXISTS が Semi Join であることである。通常の JOIN は一致した行ごとに
// 顧客行が複製されるが、EXISTS は「有無」だけを見るため、注文が複数あっても顧客は1行だけ出る。
// 実装方針の例: まず orders の CustomerID を集合（map[int]bool）にし、
// 次に customers を走査して ID が集合にある顧客だけを拾い、ID 昇順にソートする。
// どの顧客にも対応しない注文（孤立した orders）は集合に入っても拾われることはない。
// 空入力では空の結果を返し、入力スライス自体は変更しない。
func CustomersWithOrders(customers []Customer, orders []Order) []Customer {
	// 学習者への課題: ここに未実装の本体を書く。
	// 考え方の流れは「orders の CustomerID を集合にする -> customers から集合にあるものを拾う -> ID 昇順に並べる」である。
	panic("not implemented")
}

// CustomersWithoutOrders returns customers that have no order.
//
// SQL:
//
//	SELECT c.id, c.name
//	FROM customers AS c
//	WHERE NOT EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
//	ORDER BY c.id;

// CustomersWithoutOrders は注文が1件も無い顧客だけを返す（NOT EXISTS 相当）。
// SQL の意味: customers の各行について、customer_id がその顧客の id と一致する orders が
// 1件も存在しない顧客だけを残す。結果は customers の列だけ（id, name）で、id の昇順に返す。
// 学習ポイントは NOT EXISTS が Anti Join であることである（CustomersWithOrders の逆）。
// 1件でも注文があればその顧客は除外され、注文が0件の顧客だけが残る。
// 実装方針の例: CustomersWithOrders と同じく orders の CustomerID を集合にし、
// customers から ID が集合に無い顧客だけを拾い、ID 昇順にソートする。
// orders が空なら集合は空になり、すべての顧客が残る。
// 空入力では空の結果を返し、入力スライス自体は変更しない。
func CustomersWithoutOrders(customers []Customer, orders []Order) []Customer {
	// 学習者への課題: ここに未実装の本体を書く。
	// 考え方の流れは「orders の CustomerID を集合にする -> customers から集合に無いものを拾う -> ID 昇順に並べる」である。
	panic("not implemented")
}
