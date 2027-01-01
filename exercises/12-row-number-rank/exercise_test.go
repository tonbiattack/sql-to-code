// このファイルは RankEmployees のテストである。
// ROW_NUMBER と RANK の値・同順位の扱い・結果の並び順と、入力を変更しないことを確認する。
package exercise12

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestRankEmployees は部署ごとの連番と順位、飛び番の扱い、department・row_number 順を検証する。
// あわせて、関数呼び出し後に元の入力が変更されていないことも検証する。
func TestRankEmployees(t *testing.T) {
	// 共有テストケースを1件ずつサブテストとして実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// ケースの Input を複製してから関数に渡す。
			// これにより、関数が入力を変更したかどうかを後で比較できる。
			input := testutil.Clone(tc.Input)
			// 対象関数を実行し、部署ごとの順位付け結果を取得する。
			got := RankEmployees(input)
			// 結果の並び順まで含めて期待値と比較する（ORDER BY department, row_number の確認）。
			// RANK の飛び番（1, 1, 3 など）の正確さも、この比較で検証される。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("RankEmployees() = %#v, want %#v", got, tc.Want)
			}
			// 入力が変更されていないことを確認する。
			// 実装が入力スライスをそのままソートしてしまうと、このチェックで検出される。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("RankEmployees() modified its input: %#v", input)
			}
		})
	}
}
