// このファイルは AggregateByDepartment のテストである。
// GROUP BY の集計結果・並び順と、入力を変更しないことを確認する。
package exercise07

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestAggregateByDepartment は部署ごとの COUNT・SUM・AVG と department 昇順を検証する。
// あわせて、関数呼び出し後に元の入力が変更されていないことも検証する。
func TestAggregateByDepartment(t *testing.T) {
	// 共有テストケースを1件ずつサブテストとして実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// ケースの Input を複製してから関数に渡す。
			// これにより、関数が入力を変更したかどうかを後で比較できる。
			input := testutil.Clone(tc.Input)
			// 対象関数を実行し、GROUP BY の結果を取得する。
			got := AggregateByDepartment(input)
			// 結果の並び順まで含めて期待値と比較する（ORDER BY department の確認）。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("AggregateByDepartment() = %#v, want %#v", got, tc.Want)
			}
			// 入力が変更されていないことを確認する。
			// SQL の SELECT が元のテーブルを書き換えないことに対応する。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("AggregateByDepartment() modified its input: %#v", input)
			}
		})
	}
}
