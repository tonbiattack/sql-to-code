// 04 ORDER BY / LIMIT / OFFSET の解答です。複数キーのソートとページング（LIMIT・OFFSET）を Go で実装します。
package solution04

import (
	"sort"

	exercise04 "github.com/tonbiattack/sql-to-code/exercises/04-order-by-limit-offset"
)

// TopEmployees returns a page of employees ordered by salary DESC, id ASC.
//
// SQL:
//
//	SELECT id, name, salary
//	FROM employees
//	ORDER BY salary DESC, id ASC
//	LIMIT $1 OFFSET $2;
//
// TopEmployees は上記 SQL に対応します（$1 は limit、$2 は offset です）。
// 実装方針: まず入力をコピーしてからソートし、LIMIT / OFFSET はソート後の並びに適用します。
// 学習ポイント:
//   - ORDER BY salary DESC, id ASC は比較関数で表します。第1キーの給与が降順、第2キーの ID が昇順です。
//     第2キーがあることで、同給与の行の順序が一意に決まります（これがないと LIMIT で返る行が実行ごとに変わり得ます）。
//   - LIMIT / OFFSET は「ソートした後に切り出す」順序が重要です。先に切り出すと上位の行を取りこぼします。
//   - ソートはコピーに対して行います。入力 employees を直接ソートすると呼び出し元の順序を壊してしまいます。
//
// 境界条件:
//   - limit または offset が負の場合は0として扱います（この課題独自の取り決めです）。
//   - limit == 0、または offset が行数以上の場合は空の結果を返します。
//   - offset + limit が行数を超える場合は末尾で切り詰めます（範囲外アクセスを防ぎます）。
//
// 空入力: 空の結果スライスを返します。
// 計算量: 時間 O(N log N)（ソートが主です）、追加メモリ O(N)（コピーと結果のため）。
func TopEmployees(employees []exercise04.Employee, limit, offset int) []exercise04.EmployeeSummary {
	// 負の limit は0として扱います（仕様の取り決め）。負のままでは後の切り出し計算が壊れるため、先に補正します。
	if limit < 0 {
		limit = 0
	}
	// 負の offset も0として扱います（先頭から読み始めます）。
	if offset < 0 {
		offset = 0
	}
	// 返す行が0件と確定する場合は、ソート前に早期に空を返します。
	// limit == 0（0件要求）と、offset が行数以上（読み飛ばしきって残りがない）の2ケースです。
	// 空入力（len == 0）のときも offset >= len となりここで返ります。
	if limit == 0 || offset >= len(employees) {
		return []exercise04.EmployeeSummary{}
	}

	// 入力をコピーします。ソートで入力の順序を変更しないための保護です。
	sorted := make([]exercise04.Employee, len(employees))
	copy(sorted, employees)
	// ORDER BY salary DESC, id ASC に対応する比較関数です。
	sort.Slice(sorted, func(i, j int) bool {
		// 第1キー: 給与の降順です。給与が違う場合だけ、この比較で順序を決めます（大きい方を前にします）。
		if sorted[i].Salary != sorted[j].Salary {
			return sorted[i].Salary > sorted[j].Salary
		}
		// 第2キー: 給与が同じ場合は ID の昇順です。ID は一意のため、これで順序が完全に決まります。
		return sorted[i].ID < sorted[j].ID
	})

	// LIMIT の終端を決めます。既定では末尾まで（len(sorted)）です。
	end := len(sorted)
	// offset + limit が末尾を超える場合は、末尾で切り詰めます（スライス範囲外を防ぐためです）。
	// limit < end-offset と書くことで、offset + limit のオーバーフローも避けられます。
	if limit < end-offset {
		end = offset + limit
	}
	// 切り出し範囲 [offset:end] の分だけ結果を事前に確保します。
	result := make([]exercise04.EmployeeSummary, 0, end-offset)
	// ソート済みスライスからページ分（offset から limit 件）だけを抜き出します。
	// これが LIMIT $1 OFFSET $2 の切り出しに対応します。
	for _, e := range sorted[offset:end] {
		// SELECT リスト（id, name, salary）だけをコピーして出力行を作ります（射影です）。
		result = append(result, exercise04.EmployeeSummary{
			ID:     e.ID,
			Name:   e.Name,
			Salary: e.Salary,
		})
	}
	// ページ分の結果を返します。順序は ORDER BY のとおりです。
	return result
}
