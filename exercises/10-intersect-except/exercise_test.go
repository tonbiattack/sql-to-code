// このファイルは IntersectNames と ExceptNames のテストである。
// INTERSECT の積と EXCEPT の差、結果の重複除去、順序を問わないこと、入力を変更しないことを確認する。
package exercise10

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestIntersectNames は INTERSECT 相当の結果（両方にある名前）を検証する。
// 結果の順序は仕様で定めないため、多重集合として期待値と比較する。
func TestIntersectNames(t *testing.T) {
	// 共有テストケースを1件ずつサブテストとして実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// ケースの入力を複製してから関数に渡す。
			// これにより、関数が入力を変更したかどうかを後で比較できる。
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			// 対象関数（INTERSECT 相当）を実行し、両方に現れる名前を取得する。
			got := IntersectNames(customers, suppliers)
			// 順序を無視して（多重集合として）期待値と比較する。INTERSECT の順序は定めないためである。
			// 重複が除去されているかどうかも、この比較で検証される。
			if !testutil.EqualUnordered(got, tc.WantIntersect) {
				t.Fatalf("IntersectNames() = %#v, want (unordered) %#v", got, tc.WantIntersect)
			}
			// どちらの入力も変更されていないことを確認する。
			// SQL の SELECT が元のテーブルを書き換えないことに対応する。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("IntersectNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("IntersectNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}

// TestExceptNames は EXCEPT 相当の結果（customers にだけある名前）を検証する。
// 結果の順序は仕様で定めないため、多重集合として期待値と比較する。
func TestExceptNames(t *testing.T) {
	// 共有テストケースを1件ずつサブテストとして実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// ケースの入力を複製してから関数に渡す。
			// これにより、関数が入力を変更したかどうかを後で比較できる。
			customers := testutil.Clone(tc.Customers)
			suppliers := testutil.Clone(tc.Suppliers)
			// 対象関数（EXCEPT 相当）を実行し、suppliers に無い名前を取得する。
			got := ExceptNames(customers, suppliers)
			// 順序を無視して（多重集合として）期待値と比較する。EXCEPT の順序は定めないためである。
			// 重複が除去されているかどうかも、この比較で検証される。
			if !testutil.EqualUnordered(got, tc.WantExcept) {
				t.Fatalf("ExceptNames() = %#v, want (unordered) %#v", got, tc.WantExcept)
			}
			// どちらの入力も変更されていないことを確認する。
			// SQL の SELECT が元のテーブルを書き換えないことに対応する。
			if !reflect.DeepEqual(customers, tc.Customers) {
				t.Fatalf("ExceptNames() modified customers: %#v", customers)
			}
			if !reflect.DeepEqual(suppliers, tc.Suppliers) {
				t.Fatalf("ExceptNames() modified suppliers: %#v", suppliers)
			}
		})
	}
}
