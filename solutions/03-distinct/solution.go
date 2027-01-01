// 03 DISTINCT の解答です。SQL の DISTINCT 句（重複行の排除）を Go の集合（map）で実装します。
package solution03

import exercise03 "github.com/tonbiattack/sql-to-code/exercises/03-distinct"

// DistinctDepartmentCities returns the distinct (department, city) pairs.
//
// SQL:
//
//	SELECT DISTINCT department, city FROM employees;
//
// DistinctDepartmentCities は上記 SQL に対応します。
// 実装方針: はじめに map を「すでに見た (department, city) の組」の集合として使います。
// 各行について、組が未登録なら結果へ追加して登録し、登録済みなら捨てます（DISTINCT の動作です）。
// 学習ポイント:
//   - DISTINCT の比較単位は SELECT リストの列の組です。この課題では (department, city) という複合キーが単位です。
//   - id は SELECT リストにないため、比較に使いません。id まで含めると同じ部署・都市の行がすべて残ってしまいます。
//   - DepartmentCity は比較可能な構造体（string フィールドだけ）なので、そのまま map のキーにできます。
//     map の値は struct{}（空の構造体）とし、「キーが存在するかどうか」だけを集合として使います。
//
// 並び順: ORDER BY がないため順序は問いませんが、この実装は入力で初めて現れた順を保持します。
// 空入力: 空の結果スライスを返します。
// 入力の扱い: 入力 employees は変更しません。
// 計算量: 時間 平均 O(N)（ハッシュによる参照・登録）、追加メモリ O(U)（U は異なる組の数）。
func DistinctDepartmentCities(employees []exercise03.Employee) []exercise03.DepartmentCity {
	// seen は「すでに結果に入れた組」の集合です。キーの存在だけを見て重複を判定します。
	// 容量は入力長を目安に確保します。値は使わないので struct{}（サイズ0）にします。
	seen := make(map[exercise03.DepartmentCity]struct{}, len(employees))
	// 結果スライスです。異なる組が初めて現れた順に append していきます。
	result := make([]exercise03.DepartmentCity, 0, len(employees))
	// 入力を1行ずつ走査し、組ごとに重複を判定します。
	for _, e := range employees {
		// DISTINCT の対象である (department, city) の組を作ります。id やその他の列は含めません。
		key := exercise03.DepartmentCity{Department: e.Department, City: e.City}
		// 集合にキーがすでに存在するかを調べます（カンマ ok イディオムで存在だけを確認します）。
		if _, ok := seen[key]; ok {
			// 登録済みなら重複した組です。この行は出力せず、次の行へ進みます。
			continue
		}
		// 初めて見る組なので、集合に登録し、結果にも追加します。
		seen[key] = struct{}{}
		result = append(result, key)
	}
	// 異なる組だけを含む結果を返します。空入力なら空スライスです。
	return result
}
