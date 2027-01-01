// このファイルは solutions/07-group-by のテストです。
// AggregateByDepartment が部署ごとの集計を department 昇順で返し、入力を変更しないことを確認します。
package solution07

import (
	"reflect"
	"testing"

	exercise07 "github.com/tonbiattack/sql-to-code/exercises/07-group-by"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestAggregateByDepartment は GROUP BY の共有テストケース（exercises/07-group-by の cases.go）で解答を検証します。
// 確認内容:
//   - 各部署の COUNT(*)・SUM(salary)・AVG(salary) が期待値と一致すること（小数の平均 600.5 を含むケースあり）
//   - 結果が department 昇順の並び順であること（EqualOrdered で順序まで比較）
//   - 空入力ではグループを作らず空の結果を返すこと
//   - 関数が入力スライスを変更しないこと
func TestAggregateByDepartment(t *testing.T) {
	// exercises 側と共有するテストケースをすべて実行します。
	for _, tc := range exercise07.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 入力を複写してから解答に渡します。複写しておくことで「入力を変更しないこと」を後で比べられます。
			input := testutil.Clone(tc.Input)
			got := AggregateByDepartment(input)
			// 順序付きで比較します。GROUP BY の結果は department 昇順であることが仕様であり、並び順も検証対象です。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("AggregateByDepartment() = %#v, want %#v", got, tc.Want)
			}
			// 解答を呼んだあとの入力が、渡す前の入力と変わっていないことを確認します。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("AggregateByDepartment() modified its input: %#v", input)
			}
		})
	}
}
