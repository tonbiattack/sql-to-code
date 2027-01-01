// 04 ORDER BY / LIMIT / OFFSET の解答コードに対するテストです。複数キーの並び順とページングを確認します。
package solution04

import (
	"reflect"
	"testing"

	exercise04 "github.com/tonbiattack/sql-to-code/exercises/04-order-by-limit-offset"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestTopEmployees は TopEmployees が SQL の ORDER BY + LIMIT / OFFSET として正しく動くかを確認します。
// 確認内容:
//   - 結果が期待値と順序付きで一致すること（ORDER BY があるため、給与降順・ID昇順の並び順も検証します）。
//   - LIMIT / OFFSET がソート後に適用されること、limit == 0 や offset が範囲外で空結果になること、
//     負の limit / offset が0として扱われること、空入力で空結果になること
//     （詳細なケースは exercises/04-order-by-limit-offset/cases.go を参照してください）。
//   - 関数が入力スライスを変更していないこと（コピーしてからソートする実装の確認でもあります）。
func TestTopEmployees(t *testing.T) {
	// exercises 側と共有するテストケースを1件ずつ、名前付きサブテストとして実行します。
	for _, tc := range exercise04.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 入力を深くコピーして渡します。関数が入力を変更した場合に検出できるようにするためです。
			input := testutil.Clone(tc.Input)
			// limit / offset を与えてページングを実行します。
			got := TopEmployees(input, tc.Limit, tc.Offset)
			// ORDER BY がある仕様なので、並び順を含めて期待値と比較します。
			if !testutil.EqualOrdered(got, tc.Want) {
				t.Fatalf("TopEmployees() = %#v, want %#v", got, tc.Want)
			}
			// 入力が変更されていないことを確認します（入力を直接ソートしていないことの検証です）。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("TopEmployees() modified its input: %#v", input)
			}
		})
	}
}
