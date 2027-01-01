// このファイルは DistinctDepartmentCities のテストを行う。
// ORDER BY がないため結果の並び順は問わず、複合キーでの重複排除と入力を変更しないことを確認する。

package exercise03

import (
	"reflect"
	"testing"

	"github.com/tonbiattack/sql-to-code/internal/testutil"
)

// TestDistinctDepartmentCities は全テストケースについて、DistinctDepartmentCities を検証する。
// 確認すること:
//   - 結果が期待どおりの (department, city) の組の集合になっていること（順序は問わない）
//   - 重複する組が1行にまとまること、一方だけが同じ組は残ること（ケース側で確認）
//   - 関数が入力スライスを変更していないこと
func TestDistinctDepartmentCities(t *testing.T) {
	// 各テストケースをサブテストとして順に実行する。
	for _, tc := range TestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			// 元のケースデータを汚さないよう、入力を複製してから関数に渡す。
			// これにより、後段の「入力が変更されていないか」の比較が意味を持つ。
			input := testutil.Clone(tc.Input)

			// 実装したい関数を呼ぶ。
			got := DistinctDepartmentCities(input)

			// 順序なしで比較する。ORDER BY がない SQL では出力順が仕様で定まらないため、
			// map の反復順などに依存せず、組の集合として一致するかを検証する。
			if !testutil.EqualUnordered(got, tc.Want) {
				t.Fatalf("DistinctDepartmentCities() = %#v, want (unordered) %#v", got, tc.Want)
			}

			// 入力が変更されていないことを確認する。SQL の SELECT DISTINCT はテーブルを書き換えないため、
			// Go の関数も入力スライスの中身を書き換えてはいけない。
			if !reflect.DeepEqual(input, tc.Input) {
				t.Fatalf("DistinctDepartmentCities() modified its input: %#v", input)
			}
		})
	}
}
