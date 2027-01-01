// このファイルは solutions/11-exists のテストです。
// 注文の有無で顧客が振り分けられ、結果が ID 昇順で返り、両入力を変更しないことを確認します。
package solution11

import (
	"reflect"
	"testing"

	exercise11 "github.com/tonbiattack/sql-to-code/exercises/11-exists"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestCustomersWithOrders は EXISTS の共有テストケース（exercises/11-exists の cases.go）で CustomersWithOrders を検証します。
// 確認内容:
//   - 注文が1件以上ある顧客だけが返り、注文が複数あっても顧客は1行だけであること（Semi Join）
//   - どの顧客にも対応しない注文は無視されること
//   - 結果が ID 昇順の並び順であること（EqualOrdered で順序まで比較）
//   - 関数が両方の入力スライスを変更しないこと
func TestCustomersWithOrders(t *testing.T) {
	// exercises 側と共有するテストケースをすべて実行します。
	for _, tc := range exercise11.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 両入力を複写してから解答に渡します。複写しておくことで「入力を変更しないこと」を後で比べられます。
			customers := testutil.Clone(tc.Customers)
			orders := testutil.Clone(tc.Orders)
			got := CustomersWithOrders(customers, orders)
			// 順序付きで比較します。EXISTS の結果は ID 昇順であり、入力順とは限らない点も検証されます。
			if !testutil.EqualOrdered(got, tc.WantWith) {
				t.Fatalf("CustomersWithOrders() = %#v, want %#v", got, tc.WantWith)
			}
			// 解答を呼んだあとの両入力が、渡す前の入力と変わっていないことを確認します。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("CustomersWithOrders() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("CustomersWithOrders() modified orders: %#v", orders)
			}
		})
	}
}

// TestCustomersWithoutOrders は NOT EXISTS の共有テストケース（exercises/11-exists の cases.go）で CustomersWithoutOrders を検証します。
// 確認内容:
//   - 注文が1件もない顧客だけが返ること（注文が全体で0件なら全顧客が返る）
//   - 注文が複数ある顧客はこの結果に含まれないこと
//   - 結果が ID 昇順の並び順であること（EqualOrdered で順序まで比較）
//   - 関数が両方の入力スライスを変更しないこと
func TestCustomersWithoutOrders(t *testing.T) {
	// exercises 側と共有するテストケースをすべて実行します。
	for _, tc := range exercise11.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 両入力を複写してから解答に渡します。複写しておくことで「入力を変更しないこと」を後で比べられます。
			customers := testutil.Clone(tc.Customers)
			orders := testutil.Clone(tc.Orders)
			got := CustomersWithoutOrders(customers, orders)
			// 順序付きで比較します。NOT EXISTS の結果も ID 昇順であることが仕様です。
			if !testutil.EqualOrdered(got, tc.WantNot) {
				t.Fatalf("CustomersWithoutOrders() = %#v, want %#v", got, tc.WantNot)
			}
			// 解答を呼んだあとの両入力が、渡す前の入力と変わっていないことを確認します。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("CustomersWithoutOrders() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("CustomersWithoutOrders() modified orders: %#v", orders)
			}
		})
	}
}
