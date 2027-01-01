// 01 SELECT の解答コードに対するテストです。射影の正しさと入力を変更しないことを確認します。
package solution01

import (
	"reflect"
	"testing"

	exercise01 "github.com/tonbiattack/sql-to-code/exercises/01-select"
	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestSelectEmployees は SelectEmployees が SQL の射影として正しく動くかを確認します。
// 確認内容:
//   - 各ケースについて、出力が期待値と「順序なし（重複を保持する多重集合として）」一致すること
//     （ORDER BY がないため、並び順は問われません。重複した行が落ちていないことも一緒に確認できます）。
//   - 関数が入力スライスを変更していないこと（深いコピーを渡し、実行後に元の期待値と比較します）。
//
// テストケースの詳細（空入力・重複行など）は exercises/01-select/cases.go を参照してください。
func TestSelectEmployees(t *testing.T) {
	// exercises 側と共有するテストケースを1件ずつ実行します（サブテストとして名前付きで実行します）。
	for _, tc := range exercise01.TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 入力を深くコピーしてから渡します。これにより、関数が入力を変更しても検出できますし、
			// テストケース自体（tc.Input）が汚染されることも防げます。
			input := testutil.Clone(tc.Input)
			// 射影関数を実行します。
			got := SelectEmployees(input)
			// ORDER BY がない仕様なので、並び順を無視して比較します。ただし重複は保持される前提です。
			if !testutil.EqualUnordered(got, tc.Want) {
				t.Fatalf("SelectEmployees() = %#v, want (unordered) %#v", got, tc.Want)
			}
			// 入力が変更されていないことを確認します（呼び出し元のデータを壊さないことの検証です）。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("SelectEmployees() modified its input: %#v", input)
			}
		})
	}
}
