// このファイルは solutions/10-intersect-except のテストです。
// IntersectNames の積と ExceptNames の差が、どちらも重複除去されて返ること、および両入力を変更しないことを確認します。
package solution10

import (
	"reflect"
	"testing"

	exercise10 "github.com/tonbiattack/sql-to-code/exercises/10-intersect-except"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestIntersectNames は INTERSECT の共有テストケース（exercises/10-intersect-except の cases.go）で IntersectNames を検証します。
// 確認内容:
//   - 両入力に共通する名前だけが返り、各入力内の重複が結果に残らないこと
//   - 片方の入力が空、または重なりが無ければ空の結果になること
//   - 結果の順序は仕様で定められないため、順不同（多重集合）で比較すること
//   - 関数が両方の入力スライスを変更しないこと
func TestIntersectNames(t *testing.T) {
	// exercises 側と共有するテストケースをすべて実行します。
	for _, tc := range exercise10.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 両入力を複写してから解答に渡します。複写しておくことで「入力を変更しないこと」を後で比べられます。
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			got := IntersectNames(customers, suppliers)
			// INTERSECT の結果順には保証がないため、順不同で比較します。重複が除去されていることも検証されます。
			if !testutil.EqualUnordered(got, tc.WantIntersect) {
				t.Fatalf("IntersectNames() = %#v, want (unordered) %#v", got, tc.WantIntersect)
			}
			// 解答を呼んだあとの両入力が、渡す前の入力と変わっていないことを確認します。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("IntersectNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("IntersectNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}

// TestExceptNames は EXCEPT の共有テストケース（exercises/10-intersect-except の cases.go）で ExceptNames を検証します。
// 確認内容:
//   - customers にあり suppliers に無い名前だけが返り、結果の重複が除去されること
//   - suppliers が空なら customers の重複除去結果が返り、customers が空なら空になること
//   - 結果の順序は仕様で定められないため、順不同（多重集合）で比較すること
//   - 関数が両方の入力スライスを変更しないこと
func TestExceptNames(t *testing.T) {
	// exercises 側と共有するテストケースをすべて実行します。
	for _, tc := range exercise10.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 両入力を複写してから解答に渡します。複写しておくことで「入力を変更しないこと」を後で比べられます。
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			got := ExceptNames(customers, suppliers)
			// EXCEPT の結果順には保証がないため、順不同で比較します。重複が除去されていることも検証されます。
			if !testutil.EqualUnordered(got, tc.WantExcept) {
				t.Fatalf("ExceptNames() = %#v, want (unordered) %#v", got, tc.WantExcept)
			}
			// 解答を呼んだあとの両入力が、渡す前の入力と変わっていないことを確認します。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("ExceptNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("ExceptNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}
