package comparator

import (
	"testing"

	"review-caliber-discrepancy-signoff/internal/dsl"
	"review-caliber-discrepancy-signoff/pkg/types"
)

func BenchmarkDetectDiscrepancies(b *testing.B) {
	// Create test data
	sqlFields := []*types.SQLField{
		types.NewSQLField("actual_beds", "emr", "", "int", 0),
		types.NewSQLField("planned_rate", "emr", "", "float", 1),
		types.NewSQLField("department", "emr", "", "string", 2),
		types.NewSQLField("patient_count", "emr", "", "int", 3),
		types.NewSQLField("readmission_rate", "emr", "", "float", 4),
	}

	tokenizer := dsl.NewTokenizer("入径率分母为编制床位 分子为实际入径人数")
	tokens, _ := tokenizer.Tokens()
	caliberAST, _ := dsl.ParseCaliberAST(tokens)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = DetectDiscrepancies(sqlFields, caliberAST)
	}
}

func BenchmarkCalculateMatchScore(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CalculateMatchScore("actual_beds", "denominator", "编制床位")
	}
}

func BenchmarkAssignStatus(b *testing.B) {
	scores := []float64{0.9, 0.8, 0.7, 0.5, 0.3, 0.0}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, score := range scores {
			_ = AssignStatus(score)
		}
	}
}

func BenchmarkBuildComparisonReport(b *testing.B) {
	discrepancies := []*types.DiscrepancyEntry{
		types.NewDiscrepancyEntry(
			types.NewSQLField("actual_beds", "emr", "", "int", 0),
			"编制床位",
			"actual_beds",
			"字段名称不匹配",
			types.DiscrepancyPending,
		),
		types.NewDiscrepancyEntry(
			types.NewSQLField("planned_rate", "emr", "", "float", 1),
			"计划入径率",
			"planned_rate",
			"字段名称相似",
			types.DiscrepancyPending,
		),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = BuildComparisonReport("内科", "临床路径", discrepancies)
	}
}

func BenchmarkDetectDiscrepancies_Large(b *testing.B) {
	// Create 50 SQL fields
	sqlFields := make([]*types.SQLField, 50)
	for i := 0; i < 50; i++ {
		sqlFields[i] = types.NewSQLField(
			string(rune('a'+i%26))+string(rune('0'+i%10)),
			"table",
			"",
			"string",
			i,
		)
	}

	tokenizer := dsl.NewTokenizer("分母为字段1 分子为字段2 计算方式为求和")
	tokens, _ := tokenizer.Tokens()
	caliberAST, _ := dsl.ParseCaliberAST(tokens)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = DetectDiscrepancies(sqlFields, caliberAST)
	}
}