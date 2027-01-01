// このファイルは solutions/12-row-number-rank のテストです。
// RankEmployees が部署ごとに ROW_NUMBER と RANK を正しく付け、department 昇順・ROW_NUMBER 昇順で返し、入力を変更しないことを確認します。
package solution12

import (
	"reflect"
	"testing"

	exercise12 "github.com/tonbiattack/sql-to-code/exercises/12-row-number-rank"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestRankEmployees はウィンドウ関数の共有テストケース（exercises/12-row-number-rank の cases.go）で解答を検証します。
// 確認内容:
//   - ROW_NUMBER が同額でも一意な連番になり、RANK が同額で同順位になり次の順位が飛ぶこと（例: 1, 1, 3）
//   - 順位付けが部署（パーティション）ごとに独立していること
//   - 結果が department 昇順、次に row_number 昇順の並び順であること（EqualOrdered で順序まで比較）
//   - 空入力では空の結果を返すこと
//   - 関数が入力スライスを変更しないこと
func TestRankEmployees(t *testing.T) {
	// exercises 側と共有するテストケースをすべて実行します。
	for _, tc := range exercise12.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 入力を複写してから解答に渡します。複写しておくことで「入力を変更しないこと」を後で比べられます。
			input := testutil.Clone(tc.Input)
			got := RankEmployees(input)
			// 順序付きで比較します。出力順そのものが仕様であり、同順位の行同士の並び（id 昇順）も検証されます。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("RankEmployees() = %#v, want %#v", got, tc.Want)
			}
			// 解答を呼んだあとの入力が、渡す前の入力と変わっていないことを確認します。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("RankEmployees() modified its input: %#v", input)
			}
		})
	}
}
