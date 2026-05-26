package parser

import (
	"strings"
	"testing"

	"github.com/xwb1989/sqlparser"
)

func BenchmarkParseSQL_Simple(b *testing.B) {
	sql := "SELECT actual_beds, planned_rate, department FROM emr WHERE department = '内科' AND status = 'active'"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ParseSQL(sql)
	}
}

func BenchmarkParseSQL_Complex(b *testing.B) {
	sql := "SELECT COUNT(*) AS total, AVG(rate) AS avg_rate, SUM(amount) FROM quality_metrics WHERE department = '心内科' AND period >= '2024-01-01' AND status = 'active'"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ParseSQL(sql)
	}
}

func BenchmarkExtractFields(b *testing.B) {
	sql := "SELECT id, name, rate, count, amount, date FROM users WHERE department = '内科'"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ExtractFields(selectStmt)
	}
}

func BenchmarkExtractTables(b *testing.B) {
	sql := "SELECT u.id, o.total FROM users u JOIN orders o ON u.id = o.user_id WHERE u.active = 1"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ExtractTables(selectStmt)
	}
}

func BenchmarkExtractConditions(b *testing.B) {
	sql := "SELECT * FROM users WHERE department = '内科' AND status = 'active' AND period >= '2024-01-01' AND category IN ('A', 'B', 'C')"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ExtractConditions(selectStmt)
	}
}

func BenchmarkInferType(b *testing.B) {
	fields := []string{"id", "name", "rate", "count", "date", "is_active", "amount", "total_count"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, f := range fields {
			_ = inferType(f)
		}
	}
}

func BenchmarkParseSQL_10KB(b *testing.B) {
	// Generate ~10KB SQL
	sql := "SELECT "
	for i := 0; i < 50; i++ {
		if i > 0 {
			sql += ", "
		}
		sql += strings.Repeat("field", 10) + "_" + string(rune('a'+i%26)) + " AS " + strings.Repeat("alias", 10)
	}
	sql += " FROM " + strings.Repeat("very_long_table_name", 5) + " WHERE "
	for i := 0; i < 20; i++ {
		if i > 0 {
			sql += " AND "
		}
		sql += strings.Repeat("condition", 5) + "_" + string(rune('0'+i%10)) + " = '" + strings.Repeat("value", 10) + "'"
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ParseSQL(sql)
	}
}