// このファイルは LeftJoin のテストを行う。
// ORDER BY があるため結果の並び順まで含めて検証し、両方の入力を変更しないことも確認する。

package exercise06

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestLeftJoin は全テストケースについて、LeftJoin を検証する。
// 確認すること:
//   - 結果の行集合に加えて並び順（customer_id 昇順、次に order_id 昇順・NULL は最後）が期待どおりであること
//   - 注文のない顧客が nil（SQL の NULL）の行として残ること、顧客の重複が保持されること（ケース側で確認）
//   - 関数がどちらの入力も変更していないこと
func TestLeftJoin(t *testing.T) {
	// 各テストケースをサブテストとして順に実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 元のケースデータを汚さないよう、両入力を複製してから関数に渡す。
			// これにより、後段の「入力が変更されていないか」の比較が意味を持つ。
			customers := testutil.Clone(tc.Customers)
			orders := testutil.Clone(tc.Orders)

			// 実装したい関数を呼ぶ（customers が駆動側、orders が索引側）。
			got := LeftJoin(customers, orders)

			// 順序あり・ポインタの中身まで含めて比較する（EqualOrderedDeep）。
			// SQL に ORDER BY c.id, o.id があるため並び順も仕様の一部であり、OrderID は *int のため
			// ポインタの同一性ではなく指す値（または nil）で比較する必要がある。
			if !testutil.EqualOrderedDeep(got, tc.Want) {
				t.Fatalf("LeftJoin() = %#v, want %#v", got, tc.Want)
			}

			// 両入力が変更されていないことを確認する。SQL の JOIN は両テーブルを書き換えないため、
			// Go の関数もどちらのスライスも書き換えてはいけない。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("LeftJoin() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("LeftJoin() modified orders: %#v", orders)
			}
		})
	}
}
