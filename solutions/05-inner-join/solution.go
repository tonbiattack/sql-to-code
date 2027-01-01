// 05 INNER JOIN の解答です。2つの入力をキーで結合する内部結合を、ハッシュ結合で実装します。
package solution05

import (
	"sort"

	exercise05 "github.com/tonbiattack/sql-to-code/exercises/05-inner-join"
)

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
// Join は上記 SQL に対応します。
// 実装方針（ハッシュ結合）: customers を ID で引ける map にあらかじめまとめておき（ビルド側）、
// orders を走査して各注文に一致する顧客を引いていきます（プローブ側）。
// 学習ポイント:
//   - INNER JOIN は結合条件（ON o.customer_id = c.id）を満たす組み合わせだけを返します。
//     対応する顧客がない注文は出力されませんし、注文がない顧客も出力されません。
//   - map の値を Customer 単体ではなく []Customer（スライス）とすることで、同じ ID の顧客行が複数ある場合にも
//     すべての組み合わせを出力できます（入力の重複を保持する仕様に対応します）。
//   - ネストループで書くこともできますが O(N×M) になります。ハッシュにまとめることで平均 O(N + M) の結合になります。
//     ただし、顧客IDが一意な通常ケースでは各注文は最大1行になります。
//
// 並び順: ORDER BY o.id, c.name に対応するため、注文IDの昇順、次に顧客名の昇順にソートします。
// 空入力: どちらかが空でも空の結果スライスを返します。
// 入力の扱い: 両入力とも変更しません（新しい map と結果スライスを作ります）。
// 計算量: 時間 平均 O(N + M + K log K)（N=注文数、M=顧客数、K=結果件数。K log K はソートです）、追加メモリ O(M + K)。
func Join(orders []exercise05.Order, customers []exercise05.Customer) []exercise05.OrderCustomer {
	// ハッシュ結合のビルド側: customers を ID ごとにまとめた map を作ります。
	// キーは結合キー（顧客ID）、値はその ID を持つ顧客行のスライスです。
	// 容量は顧客数を目安に確保します。
	byID := make(map[int][]exercise05.Customer, len(customers))
	// 顧客を1行ずつ読み、IDをキーに振り分けます。
	for _, c := range customers {
		// 同じ ID が複数回現れても append するだけなので、重複行がすべて保持されます。
		byID[c.ID] = append(byID[c.ID], c)
	}

	// 結果スライスです。結合できた組み合わせだけが入ります。
	result := make([]exercise05.OrderCustomer, 0)
	// プローブ側: 注文を1行ずつ走査し、対応する顧客を map から引いていきます。
	for _, o := range orders {
		// ON o.customer_id = c.id の評価に相当します。map 参照は平均 O(1) です。
		// 対応する顧客がいなければ空のスライスが返り、内側のループは0回実行されます
		// （つまりその注文は出力されません。これが INNER JOIN の「未一致は落とす」動作です）。
		// 同じ ID の顧客が複数いれば、その数だけ組み合わせが生まれます（1対多の複製です）。
		for _, c := range byID[o.CustomerID] {
			// SELECT リスト（o.id AS order_id, c.name AS customer_name）を1行分作ります。
			result = append(result, exercise05.OrderCustomer{
				OrderID:      o.ID,
				CustomerName: c.Name,
			})
		}
	}
	// ORDER BY o.id, c.name に対応します。結合結果を注文ID昇順、次に顧客名昇順に並べ替えます。
	sort.Slice(result, func(i, j int) bool {
		// 第1キー: 注文IDの昇順です。注文IDが違う場合はこの比較で順序を決めます。
		if result[i].OrderID != result[j].OrderID {
			return result[i].OrderID < result[j].OrderID
		}
		// 第2キー: 同注文IDなら顧客名の昇順です（重複した顧客IDが作る行同士の順序を確定します）。
		return result[i].CustomerName < result[j].CustomerName
	})
	// 結合結果を ORDER BY の順序で返します。どちらかの入力が空、または一致がなければ空スライスです。
	return result
}
