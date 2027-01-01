// このファイルは CustomersWithOrders と CustomersWithoutOrders のテストである。
// EXISTS / NOT EXISTS の絞り込み結果と ID 昇順、入力を変更しないことを確認する。
package exercise11

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestCustomersWithOrders は注文のある顧客だけが ID 昇順で返ることを検証する。
// あわせて、関数呼び出し後に元の入力が変更されていないことも検証する。
func TestCustomersWithOrders(t *testing.T) {
	// 共有テストケースを1件ずつサブテストとして実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// ケースの入力を複製してから関数に渡す。
			// これにより、関数が入力を変更したかどうかを後で比較できる。
			customers := testutil.Clone(tc.Customers)
			orders := testutil.Clone(tc.Orders)
			// 対象関数（EXISTS 相当）を実行し、注文のある顧客を取得する。
			got := CustomersWithOrders(customers, orders)
			// 結果の並び順まで含めて期待値と比較する（ORDER BY c.id の確認）。
			// 注文が複数ある顧客が1行だけ出ることも、この比較で検証される。
			if !testutil.EqualOrdered(got, tc.WantWith) {
				t.Fatalf("CustomersWithOrders() = %#v, want %#v", got, tc.WantWith)
			}
			// どちらの入力も変更されていないことを確認する。
			// SQL の SELECT が元のテーブルを書き換えないことに対応する。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("CustomersWithOrders() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("CustomersWithOrders() modified orders: %#v", orders)
			}
		})
	}
}

// TestCustomersWithoutOrders は注文の無い顧客だけが ID 昇順で返ることを検証する。
// あわせて、関数呼び出し後に元の入力が変更されていないことも検証する。
func TestCustomersWithoutOrders(t *testing.T) {
	// 共有テストケースを1件ずつサブテストとして実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// ケースの入力を複製してから関数に渡す。
			// これにより、関数が入力を変更したかどうかを後で比較できる。
			customers := testutil.Clone(tc.Customers)
			orders := testutil.Clone(tc.Orders)
			// 対象関数（NOT EXISTS 相当）を実行し、注文の無い顧客を取得する。
			got := CustomersWithoutOrders(customers, orders)
			// 結果の並び順まで含めて期待値と比較する（ORDER BY c.id の確認）。
			if !testutil.EqualOrdered(got, tc.WantNot) {
				t.Fatalf("CustomersWithoutOrders() = %#v, want %#v", got, tc.WantNot)
			}
			// どちらの入力も変更されていないことを確認する。
			// SQL の SELECT が元のテーブルを書き換えないことに対応する。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("CustomersWithoutOrders() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("CustomersWithoutOrders() modified orders: %#v", orders)
			}
		})
	}
}
