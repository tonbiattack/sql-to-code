// 02 WHERE の解答コードに対するテストです。WHERE の境界値と ORDER BY の並び順を確認します。
package solution02

import (
	"reflect"
	"testing"

	exercise02 "github.com/tonbiattack/sql-to-code/exercises/02-where"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestFilterEmployees は FilterEmployees が SQL の WHERE + ORDER BY として正しく動くかを確認します。
// 確認内容:
//   - 結果が期待値と順序付きで一致すること（ORDER BY id があるため並び順も検証対象です）。
//   - 境界値 salary == minSalary が残ること、一致行なし・空入力で空結果になること
//     （これらは exercises/02-where/cases.go のケースでカバーされます）。
//   - 関数が入力スライスを変更していないこと。
func TestFilterEmployees(t *testing.T) {
	// exercises 側と共有するテストケースを1件ずつ、名前付きサブテストとして実行します。
	for _, tc := range exercise02.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 入力を深くコピーして渡します。関数が入力を変更した場合に検出できるようにするためです。
			input := testutil.Clone(tc.Input)
			// WHERE の閾値（MinSalary）を与えて関数を実行します。
			got := FilterEmployees(input, tc.MinSalary)
			// ORDER BY がある仕様なので、並び順を含めて期待値と比較します。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("FilterEmployees() = %#v, want %#v", got, tc.Want)
			}
			// 入力が変更されていないことを確認します。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("FilterEmployees() modified its input: %#v", input)
			}
		})
	}
}
