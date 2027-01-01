// このファイルは SelectEmployees のテストを行う。
// SQL に ORDER BY がないため結果の並び順は問わず、重複の保持と入力を変更しないことを確認する。

package exercise01

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestSelectEmployees は全テストケースについて、SelectEmployees を検証する。
// 確認すること:
//   - 結果が期待どおりの行の多重集合になっていること（順序は問わない。ORDER BY がない SQL のため）
//   - 同じ行が重複していても重複が保持されること（ケース側で確認）
//   - 関数が入力スライスを変更していないこと
func TestSelectEmployees(t *testing.T) {
	// 各テストケースをサブテストとして順に実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 元のケースデータを汚さないよう、入力を複製してから関数に渡す。
			// これにより、後段の「入力が変更されていないか」の比較が意味を持つ。
			input := testutil.Clone(tc.Input)

			// 実装したい関数を呼ぶ。
			got := SelectEmployees(input)

			// 順序なし（多重集合）で比較する。ORDER BY がない SQL では出力順が仕様で定まらないため、
			// 行の並びではなく「同じ行が同じ回数だけ含まれているか」を確認する。
			if !testutil.EqualUnordered(got, tc.Want) {
				t.Fatalf("SelectEmployees() = %#v, want (unordered) %#v", got, tc.Want)
			}

			// 入力が変更されていないことを確認する。SQL の SELECT はテーブルを書き換えないため、
			// Go の関数も入力スライスの中身を書き換えてはいけない。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("SelectEmployees() modified its input: %#v", input)
			}
		})
	}
}
