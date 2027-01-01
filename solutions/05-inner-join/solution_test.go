// 05 INNER JOIN の解答コードに対するテストです。一致する組み合わせだけが出力されることを確認します。
package solution05

import (
	"reflect"
	"testing"

	exercise05 "github.com/tonbiattack/sql-to-code/exercises/05-inner-join"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestJoin は Join が SQL の INNER JOIN として正しく動くかを確認します。
// 確認内容:
//   - 結果が期待値と順序付きで一致すること（ORDER BY o.id, c.name があるため並び順も検証します）。
//   - 対応する顧客がない注文が落ちること、注文がない顧客が出力されないこと。
//   - 同じ顧客IDの行が複数ある場合は重複組み合わせが保持されること、空入力で空結果になること
//     （詳細なケースは exercises/05-inner-join/cases.go を参照してください）。
//   - 関数が両入力（orders と customers の両方）を変更していないこと。
func TestJoin(t *testing.T) {
	// exercises 側と共有するテストケースを1件ずつ、名前付きサブテストとして実行します。
	for _, tc := range exercise05.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 両入力を深くコピーして渡します。関数がどちらかを変更した場合に検出できるようにするためです。
			orders := testutil.Clone(tc.Orders)
			customers := testutil.Clone(tc.Customers)
			// ハッシュ結合を実行します。
			got := Join(orders, customers)
			// ORDER BY がある仕様なので、並び順を含めて期待値と比較します。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("Join() = %#v, want %#v", got, tc.Want)
			}
			// orders が変更されていないことを確認します。
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("Join() modified orders: %#v", orders)
			}
			// customers が変更されていないことも確認します。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("Join() modified customers: %#v", customers)
			}
		})
	}
}
