// このファイルは solutions/08-having のテストです。
// DepartmentsWithAtLeast が HAVING 条件でグループを絞り、department 昇順で返し、入力を変更しないことを確認します。
package solution08

import (
	"reflect"
	"testing"

	exercise08 "github.com/tonbiattack/sql-to-code/exercises/08-having"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestDepartmentsWithAtLeast は HAVING の共有テストケース（exercises/08-having の cases.go）で解答を検証します。
// 確認内容:
//   - 集計後の件数がしきい値以上のグループだけが残ること
//   - 件数がしきい値と等しい境界のグループも残ること（>= の境界確認）
//   - しきい値が0以下では全グループが残り、どのグループも満たさなければ空になること
//   - 結果が department 昇順の並び順であること（EqualOrdered で順序まで比較）
//   - 関数が入力スライスを変更しないこと
func TestDepartmentsWithAtLeast(t *testing.T) {
	// exercises 側と共有するテストケースをすべて実行します。
	for _, tc := range exercise08.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 入力を複写してから解答に渡します。複写しておくことで「入力を変更しないこと」を後で比べられます。
			input := testutil.Clone(tc.Input)
			// しきい値 MinCount は SQL のプレースホルダ $1 に対応します。
			got := DepartmentsWithAtLeast(input, tc.MinCount)
			// 順序付きで比較します。HAVING の結果も department 昇順であることが仕様です。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("DepartmentsWithAtLeast() = %#v, want %#v", got, tc.Want)
			}
			// 解答を呼んだあとの入力が、渡す前の入力と変わっていないことを確認します。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("DepartmentsWithAtLeast() modified its input: %#v", input)
			}
		})
	}
}
