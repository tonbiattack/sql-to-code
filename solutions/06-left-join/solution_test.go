// 06 LEFT JOIN の解答コードに対するテストです。未一致の顧客が NULL 行として残ることを確認します。
package solution06

import (
	"reflect"
	"testing"

	exercise06 "github.com/tonbiattack/sql-to-code/exercises/06-left-join"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestLeftJoin は LeftJoin が SQL の LEFT JOIN として正しく動くかを確認します。
// 確認内容:
//   - 結果が期待値と順序付き・深い比較で一致すること（ORDER BY c.id, o.id があるため並び順も、
//     OrderID の *int（NULL は nil）が指す値も含めて検証します）。
//   - 注文がない顧客が OrderID = nil の1行として残ること、注文が複数ある顧客が注文数だけ複製されること、
//     どの顧客にも一致しない注文が無視されること、顧客の重複が保持されること、空入力で空結果になること
//     （詳細なケースは exercises/06-left-join/cases.go を参照してください）。
//   - 関数が両入力（customers と orders の両方）を変更していないこと。
func TestLeftJoin(t *testing.T) {
	// exercises 側と共有するテストケースを1件ずつ、名前付きサブテストとして実行します。
	for _, tc := range exercise06.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 両入力を深くコピーして渡します。関数がどちらかを変更した場合に検出できるようにするためです。
			customers := testutil.Clone(tc.Customers)
			orders := testutil.Clone(tc.Orders)
			// 外部結合を実行します。
			got := LeftJoin(customers, orders)
			// ORDER BY がある仕様なので、*int の中身（NULL の nil を含む）も含めて深く比較します。
			if !testutil.EqualOrderedDeep(got, tc.Want) {
				t.Fatalf("LeftJoin() = %#v, want %#v", got, tc.Want)
			}
			// customers が変更されていないことを確認します。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("LeftJoin() modified customers: %#v", customers)
			}
			// orders が変更されていないことも確認します。
			if !reflect.DeepEqual(orders, tc.Orders) {
				t.Fatalf("LeftJoin() modified orders: %#v", orders)
			}
		})
	}
}
