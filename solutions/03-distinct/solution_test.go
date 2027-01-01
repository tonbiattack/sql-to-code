// 03 DISTINCT の解答コードに対するテストです。複合キーでの重複排除を確認します。
package solution03

import (
	"reflect"
	"testing"

	exercise03 "github.com/tonbiattack/sql-to-code/exercises/03-distinct"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestDistinctDepartmentCities は DistinctDepartmentCities が SQL の DISTINCT として正しく動くかを確認します。
// 確認内容:
//   - 結果が期待値と「順序なし」で一致すること（ORDER BY がないため並び順は問いません）。
//     重複した (department, city) の組が1行に圧縮されていることも、集合として比較することで確認します。
//   - department が同じでも city が違えば別行として残ること、逆も同様であること
//     （複合キーで判定していることの確認です。ケースは exercises/03-distinct/cases.go を参照）。
//   - 関数が入力スライスを変更していないこと。
func TestDistinctDepartmentCities(t *testing.T) {
	// exercises 側と共有するテストケースを1件ずつ、名前付きサブテストとして実行します。
	for _, tc := range exercise03.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 入力を深くコピーして渡します。関数が入力を変更した場合に検出できるようにするためです。
			input := testutil.Clone(tc.Input)
			// 重複排除を実行します。
			got := DistinctDepartmentCities(input)
			// ORDER BY がない仕様なので、並び順を無視して比較します。
			if !testutil.EqualUnordered(got, tc.Want) {
				t.Fatalf("DistinctDepartmentCities() = %#v, want (unordered) %#v", got, tc.Want)
			}
			// 入力が変更されていないことを確認します。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("DistinctDepartmentCities() modified its input: %#v", input)
			}
		})
	}
}
