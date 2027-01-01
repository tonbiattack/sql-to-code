// 06 LEFT JOIN の解答です。左側の行をすべて残す外部結合を、ハッシュ結合と NULL の表現で実装します。
package solution06

import (
	"sort"

	exercise06 "github.com/tonbiattack/sql-to-code/exercises/06-left-join"
)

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
// LeftJoin は上記 SQL に対応します。
// 実装方針（ハッシュ結合）: orders を customer_id ごとにまとめておき（ビルド側）、
// customers を走査して（プローブ側というより「左側の駆動側」）、一致する注文を引いていきます。
// 学習ポイント:
//   - LEFT JOIN は左側（customers）の行をすべて残します。右側（orders）に一致がなければ、
//     右側の列は NULL になります。この課題では NULL を *int の nil で表現します（0などの値で代用しません）。
//     これにより「一致なし」と「注文IDが0」を区別できます。
//   - 注文が複数一致する顧客は注文の数だけ行を作ります（1対多で顧客行が複製されるのが SQL の正しい挙動です）。
//   - どの顧客にも一致しない注文は無視します（LEFT JOIN では右側の孤立行は出力されません）。
//   - 顧客行が重複している場合は、その重複も保持します（入力の行数分だけ結合します）。
//
// 並び順: ORDER BY c.id, o.id に対応します。customer_id の昇順、order_id の昇順（NULL は最後＝NULLS LAST）です。
// 空入力: customers が空なら空の結果を返します。orders が空でも顧客は全員 nil 行として残ります。
// 入力の扱い: 両入力とも変更しません。
// 計算量: 時間 平均 O(N + M + K log K)（N=顧客数、M=注文数、K=結果件数。K log K はソートです）、追加メモリ O(M + K)。
func LeftJoin(customers []exercise06.Customer, orders []exercise06.Order) []exercise06.CustomerOrder {
	// ハッシュ結合のビルド側: orders を customer_id ごとに注文IDのスライスへまとめます。
	// キーは結合キー（CustomerID）、値はその顧客に属する注文IDのリストです。
	// 容量は顧客数を目安に確保します。
	ordersByCustomer := make(map[int][]int, len(customers))
	// 注文を1行ずつ読み、CustomerID をキーに振り分けます。
	for _, o := range orders {
		ordersByCustomer[o.CustomerID] = append(ordersByCustomer[o.CustomerID], o.ID)
	}

	// 結果スライスです。顧客1人につき少なくとも1行が入るため、容量の目安として顧客数を指定します。
	result := make([]exercise06.CustomerOrder, 0, len(customers))
	// 駆動側: 顧客を1行ずつ走査します。LEFT JOIN では左側の行を必ず評価する点が INNER JOIN との決定的な違いです。
	for _, c := range customers {
		// この顧客に一致する注文IDの一覧を引いていきます。なければ空（nil）のスライスになります。
		// ON o.customer_id = c.id の評価に相当します。map 参照は平均 O(1) です。
		ids := ordersByCustomer[c.ID]
		// 一致する注文がない場合は、LEFT JOIN の「右側は NULL」ケースです。
		if len(ids) == 0 {
			// 顧客行は落とさず、OrderID = nil（SQL の NULL）の1行として出力します。
			// ここで顧客を捨ててしまうと INNER JOIN の結果になってしまいます。
			result = append(result, exercise06.CustomerOrder{
				CustomerID:   c.ID,
				CustomerName: c.Name,
				OrderID:      nil,
			})
			// この顧客の処理は終わりです。次の顧客へ進みます。
			continue
		}
		// 一致する注文がある場合は、注文の数だけ行を作ります（1対多の展開です）。
		for _, id := range ids {
			// OrderID は *int 型です。ループ変数のアドレスを直接取るのではなく、
			// イテレーションごとに新しい変数 orderID を作ってそのアドレスを保持することで、
			// 全行が同じ最終値を指してしまう事故を防ぎます。
			orderID := id
			result = append(result, exercise06.CustomerOrder{
				CustomerID:   c.ID,
				CustomerName: c.Name,
				OrderID:      &orderID,
			})
		}
	}

	// ORDER BY c.id, o.id に対応します。customer_id 昇順、次に order_id 昇順（NULL は最後）でソートします。
	sort.Slice(result, func(i, j int) bool {
		// 第1キー: 顧客IDの昇順です。顧客IDが違う場合はこの比較で順序を決めます。
		if result[i].CustomerID != result[j].CustomerID {
			return result[i].CustomerID < result[j].CustomerID
		}
		// 第2キー: 同じ顧客内での order_id の順序を決めます。OrderID は *int（NULL は nil）です。
		a, b := result[i].OrderID, result[j].OrderID
		// どちらかが NULL の場合は、NULL を最後に置きます（PostgreSQL の NULLS LAST の取り決めです）。
		if a == nil || b == nil {
			// a が非NULLで b がNULLのときだけ「a を先に」と返します。
			// 両方NULLのときは false（順序は等しい）を返します。
			return a != nil && b == nil // NULLS LAST
		}
		// 両方とも値がある場合は、注文IDの昇順です。ポインタをデレファレンスして比較します。
		return *a < *b
	})
	// LEFT JOIN の結果を ORDER BY の順序で返します。customers が空なら空スライスです。
	return result
}
