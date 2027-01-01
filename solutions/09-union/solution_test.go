// このファイルは solutions/09-union のテストです。
// UnionNames の重複除去と UnionAllNames の重複保持、および両入力を変更しないことを確認します。
package solution09

import (
	"reflect"
	"testing"

	exercise09 "github.com/tonbiattack/sql-to-code/exercises/09-union"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestUnionNames は UNION の共有テストケース（exercises/09-union の cases.go）で UnionNames を検証します。
// 確認内容:
//   - 両入力に現れる（各入力内・入力間の）重複が1つにまとめられていること
//   - 片方の入力が空でも、もう一方の重複除去結果が返ること
//   - 結果の順序は仕様で定められないため、順不同（多重集合）で比較すること
//   - 関数が両方の入力スライスを変更しないこと
func TestUnionNames(t *testing.T) {
	// exercises 側と共有するテストケースをすべて実行します。
	for _, tc := range exercise09.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 両入力を複写してから解答に渡します。複写しておくことで「入力を変更しないこと」を後で比べられます。
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			got := UnionNames(customers, suppliers)
			// UNION の結果順には保証がないため、順不同で比較します。重複の扱い自体はこの比較で検証されます。
			if !testutil.EqualUnordered(got, tc.WantUnion) {
				t.Fatalf("UnionNames() = %#v, want (unordered) %#v", got, tc.WantUnion)
			}
			// 解答を呼んだあとの両入力が、渡す前の入力と変わっていないことを確認します。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("UnionNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("UnionNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}

// TestUnionAllNames は UNION ALL の共有テストケース（exercises/09-union の cases.go）で UnionAllNames を検証します。
// 確認内容:
//   - 重複（入力内・入力間とも）をすべて保持した連結結果になること
//   - 片方の入力が空でも、もう一方の入力がそのまま返ること
//   - 結果の順序は仕様で定められないため、順不同（多重集合）で比較すること
//   - 関数が両方の入力スライスを変更しないこと
func TestUnionAllNames(t *testing.T) {
	// exercises 側と共有するテストケースをすべて実行します。
	for _, tc := range exercise09.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 両入力を複写してから解答に渡します。複写しておくことで「入力を変更しないこと」を後で比べられます。
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			got := UnionAllNames(customers, suppliers)
			// UNION ALL の結果順にも保証はないため、順不同で比較します。件数と重複の数が一致するかは検証されます。
			if !testutil.EqualUnordered(got, tc.WantAll) {
				t.Fatalf("UnionAllNames() = %#v, want (unordered) %#v", got, tc.WantAll)
			}
			// 解答を呼んだあとの両入力が、渡す前の入力と変わっていないことを確認します。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("UnionAllNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("UnionAllNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}
