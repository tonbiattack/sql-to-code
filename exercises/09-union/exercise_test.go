// このファイルは UnionNames と UnionAllNames のテストである。
// UNION の重複除去と UNION ALL の重複保持、順序を問わないこと、入力を変更しないことを確認する。
package exercise09

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestUnionNames は UNION 相当の結果（重複除去済み）を検証する。
// 結果の順序は仕様で定めないため、多重集合として期待値と比較する。
func TestUnionNames(t *testing.T) {
	// 共有テストケースを1件ずつサブテストとして実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// ケースの入力を複製してから関数に渡す。
			// これにより、関数が入力を変更したかどうかを後で比較できる。
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			// 対象関数（UNION 相当）を実行し、重複を除いた名前の集合を取得する。
			got := UnionNames(customers, suppliers)
			// 順序を無視して（多重集合として）期待値と比較する。UNION の順序は定めないためである。
			if !testutil.EqualUnordered(got, tc.WantUnion) {
				t.Fatalf("UnionNames() = %#v, want (unordered) %#v", got, tc.WantUnion)
			}
			// どちらの入力も変更されていないことを確認する。
			// SQL の SELECT が元のテーブルを書き換えないことに対応する。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("UnionNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("UnionNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}

// TestUnionAllNames は UNION ALL 相当の結果（重複を保持）を検証する。
// 重複の数が期待値と一致することも含め、多重集合として比較する。
func TestUnionAllNames(t *testing.T) {
	// 共有テストケースを1件ずつサブテストとして実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// ケースの入力を複製してから関数に渡す。
			// これにより、関数が入力を変更したかどうかを後で比較できる。
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			// 対象関数（UNION ALL 相当）を実行し、重複を残した連結結果を取得する。
			got := UnionAllNames(customers, suppliers)
			// 順序を無視して（多重集合として）期待値と比較する。
			// 重複が保持されているかどうかは、多重集合の比較で初めて検証できる。
			if !testutil.EqualUnordered(got, tc.WantAll) {
				t.Fatalf("UnionAllNames() = %#v, want (unordered) %#v", got, tc.WantAll)
			}
			// どちらの入力も変更されていないことを確認する。
			// 例えば append で入力の裏配列を書き換えてしまう実装を検出する。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("UnionAllNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("UnionAllNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}
