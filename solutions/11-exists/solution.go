// このファイルは EXISTS / NOT EXISTS の解答です。
// 注文の有無で顧客を振り分けます。EXISTS は Semi Join、NOT EXISTS は Anti Join に対応します。
package solution11

import (
	"sort"

	exercise11 "github.com/tonbiattack/sql-to-code/exercises/11-exists"
)

// customersByExistence は EXISTS と NOT EXISTS の共通実装です。
// wantExisting が true なら関連行がある顧客（EXISTS）、false なら無い顧客（NOT EXISTS）を返します。
// 判定の真理値を引数に切り出すことで、2つの公開関数で同じ走査ロジックを共有しています。
func customersByExistence(customers []exercise11.Customer, orders []exercise11.Order, wantExisting bool) []exercise11.Customer {
	// hasOrder は「注文を持っている顧客ID」の集合です。
	// EXISTS は注文の中身ではなく、関連行が1件でも存在するかだけを見るため、
	// 注文を数えずに顧客IDの集合へまとめるのが要点です。注文が複数あっても集合には1つしか入りません。
	hasOrder := make(map[int]struct{}, len(orders))
	for _, o := range orders {
		hasOrder[o.CustomerID] = struct{}{}
	}

	// 顧客を1人ずつ見て、集合にIDがあるかどうかで振り分けます。
	// 顧客の行は、注文の件数にかかわらず最大で1回だけ結果へ入ります。これが Semi / Anti Join の本質です。
	result := make([]exercise11.Customer, 0)
	for _, c := range customers {
		// EXISTS の判定そのものです。相関サブクエリ WHERE o.customer_id = c.id が1行でも見つかるかを表します。
		_, exists := hasOrder[c.ID]
		// wantExisting と一致するときだけ採用します。EXISTS は exists=true、NOT EXISTS は exists=false を望みます。
		// 顧客に対応しない注文（IDが誰にも一致しないもの）は集合に入っても判定に使われず、自然に無視されます。
		if exists == wantExisting {
			result = append(result, c)
		}
	}
	// ORDER BY c.id に対応します。入力の並びに依存せず、ID昇順で結果を返します。
	// 比較関数は「左側のIDが右側より小さいか」を返し、昇順に並べ替えます。
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result
}

// CustomersWithOrders returns customers that have at least one order.
//
// SQL:
//
//	SELECT c.id, c.name
//	FROM customers AS c
//	WHERE EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
//	ORDER BY c.id;
//
// 日本語の説明:
// 対応する SQL は相関サブクエリ EXISTS です。注文が1件以上ある顧客だけを返します（Semi Join）。
// INNER JOIN と違う点は、注文が複数あっても顧客は1行だけ出力されることです。
// 共通実装に wantExisting=true を渡すことで、EXISTS の意味を表します。
// 計算量の目安は時間 O(N + M + K log K)、追加メモリ O(M + K) です（N は顧客数、M は注文数、K は結果件数）。
func CustomersWithOrders(customers []exercise11.Customer, orders []exercise11.Order) []exercise11.Customer {
	return customersByExistence(customers, orders, true)
}

// CustomersWithoutOrders returns customers that have no order.
//
// SQL:
//
//	SELECT c.id, c.name
//	FROM customers AS c
//	WHERE NOT EXISTS (SELECT 1 FROM orders AS o WHERE o.customer_id = c.id)
//	ORDER BY c.id;
//
// 日本語の説明:
// 対応する SQL は NOT EXISTS です。関連する注文が1件もない顧客だけを返します（Anti Join）。
// 注文が1件もない入力では集合が空になり、全顧客がこの条件を通ります。
// 共通実装に wantExisting=false を渡すことで、NOT EXISTS の意味を表します。
// NOT IN とは NULL の扱いが異なりますが、この課題の入力に NULL は含まれません。
func CustomersWithoutOrders(customers []exercise11.Customer, orders []exercise11.Order) []exercise11.Customer {
	return customersByExistence(customers, orders, false)
}
