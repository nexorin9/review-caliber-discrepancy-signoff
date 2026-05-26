package parser

import (
	"strings"
	"testing"

	"github.com/xwb1989/sqlparser"
	"review-caliber-discrepancy-signoff/pkg/types"
)

func TestParseSQL_BasicSelect(t *testing.T) {
	sql := "SELECT actual_beds, planned_rate FROM emr WHERE department = '某科室'"

	result, err := ParseSQL(sql)
	if err != nil {
		t.Fatalf("ParseSQL failed: %v", err)
	}

	if len(result.Fields) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(result.Fields))
	}

	if result.Fields[0].Name != "actual_beds" {
		t.Errorf("Expected first field 'actual_beds', got '%s'", result.Fields[0].Name)
	}

	if result.Fields[1].Name != "planned_rate" {
		t.Errorf("Expected second field 'planned_rate', got '%s'", result.Fields[1].Name)
	}

	if len(result.Tables) != 1 || result.Tables[0] != "emr" {
		t.Errorf("Expected table 'emr', got %v", result.Tables)
	}

	if len(result.Conditions) == 0 {
		t.Error("Expected at least one condition from WHERE clause")
	}
}

func TestParseSQL_WithAlias(t *testing.T) {
	sql := "SELECT t.actual_beds AS beds, t.planned_rate AS rate FROM clinical_pathway t WHERE t.department = '内科'"

	result, err := ParseSQL(sql)
	if err != nil {
		t.Fatalf("ParseSQL failed: %v", err)
	}

	if len(result.Fields) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(result.Fields))
	}

	if result.Fields[0].Alias != "beds" {
		t.Errorf("Expected first field alias 'beds', got '%s'", result.Fields[0].Alias)
	}

	if result.Fields[1].Alias != "rate" {
		t.Errorf("Expected second field alias 'rate', got '%s'", result.Fields[1].Alias)
	}
}

func TestParseSQL_MultipleConditions(t *testing.T) {
	sql := "SELECT patient_count, readmission_rate FROM quality_metrics WHERE department = '心内科' AND period >= '2024-01-01' AND status = 'active'"

	result, err := ParseSQL(sql)
	if err != nil {
		t.Fatalf("ParseSQL failed: %v", err)
	}

	if len(result.Fields) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(result.Fields))
	}

	if len(result.Tables) != 1 || result.Tables[0] != "quality_metrics" {
		t.Errorf("Expected table 'quality_metrics', got %v", result.Tables)
	}
}

func TestParseSQL_InvalidSQL(t *testing.T) {
	invalidSQL := "This is not a SQL query"

	_, err := ParseSQL(invalidSQL)
	if err == nil {
		t.Error("Expected error for invalid SQL, got nil")
	}
}

func TestParseSQL_NonSelectStatement(t *testing.T) {
	insertSQL := "INSERT INTO table (col) VALUES (1)"

	_, err := ParseSQL(insertSQL)
	if err == nil {
		t.Error("Expected error for non-SELECT statement, got nil")
	}
}

func TestParseSQL_EmptyWhereClause(t *testing.T) {
	sql := "SELECT count(*) FROM emr"

	result, err := ParseSQL(sql)
	if err != nil {
		t.Fatalf("ParseSQL failed: %v", err)
	}

	if len(result.Conditions) != 0 {
		t.Errorf("Expected 0 conditions for empty WHERE, got %d", len(result.Conditions))
	}
}

func TestExtractFields_Simple(t *testing.T) {
	sql := "SELECT id, name, rate FROM users"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	fields := ExtractFields(selectStmt)

	if len(fields) != 3 {
		t.Errorf("Expected 3 fields, got %d", len(fields))
	}

	expected := []string{"id", "name", "rate"}
	for i, exp := range expected {
		if fields[i].Name != exp {
			t.Errorf("Field %d: expected '%s', got '%s'", i, exp, fields[i].Name)
		}
	}
}

func TestExtractFields_WithAggregation(t *testing.T) {
	sql := "SELECT COUNT(*) AS total, AVG(rate) AS avg_rate, SUM(amount) FROM billing"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	fields := ExtractFields(selectStmt)

	if len(fields) < 3 {
		t.Errorf("Expected at least 3 fields, got %d", len(fields))
	}
}

func TestExtractTables_Simple(t *testing.T) {
	sql := "SELECT * FROM users WHERE active = 1"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	tables := ExtractTables(selectStmt)

	if len(tables) != 1 || tables[0] != "users" {
		t.Errorf("Expected ['users'], got %v", tables)
	}
}

func TestExtractTables_Join(t *testing.T) {
	sql := "SELECT u.id, o.total FROM users u JOIN orders o ON u.id = o.user_id"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	tables := ExtractTables(selectStmt)

	if len(tables) < 2 {
		t.Errorf("Expected at least 2 tables for JOIN, got %d", len(tables))
	}
}

func TestExtractConditions_Basic(t *testing.T) {
	sql := "SELECT * FROM users WHERE department = '内科'"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	conditions := ExtractConditions(selectStmt)

	if len(conditions) == 0 {
		t.Error("Expected at least one condition")
	}
}

func TestExtractConditions_ComplexAND(t *testing.T) {
	sql := "SELECT * FROM users WHERE department = '内科' AND status = 'active' AND period >= '2024-01-01'"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	conditions := ExtractConditions(selectStmt)

	if len(conditions) < 2 {
		t.Errorf("Expected multiple conditions from AND expressions, got %d", len(conditions))
	}
}

func TestInferType(t *testing.T) {
	testCases := []struct {
		fieldName string
		expected  string
	}{
		{"readmission_rate", "float"},
		{"count", "int"},
		{"created_date", "datetime"},
		{"department_id", "string"},
		{"is_active", "bool"},
		{"department_code", "string"},
		{"some_random_field", "string"},
	}

	for _, tc := range testCases {
		result := inferType(tc.fieldName)
		if result != tc.expected {
			t.Errorf("inferType(%s): expected '%s', got '%s'", tc.fieldName, tc.expected, result)
		}
	}
}

func TestParseSQL_RoundTrip(t *testing.T) {
	// Test that parsing preserves the original SQL
	sql := "SELECT actual_beds, planned_rate FROM emr WHERE department = '某科室'"

	result, err := ParseSQL(sql)
	if err != nil {
		t.Fatalf("ParseSQL failed: %v", err)
	}

	if result.RawSQL != sql {
		t.Errorf("RawSQL mismatch: expected '%s', got '%s'", sql, result.RawSQL)
	}
}

func TestParseSQL_FieldPositions(t *testing.T) {
	sql := "SELECT a, b, c FROM t"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	fields := ExtractFields(selectStmt)

	for i, f := range fields {
		if f.Pos != i {
			t.Errorf("Field %s: expected Pos %d, got %d", f.Name, i, f.Pos)
		}
	}
}

func TestParseSQL_StarExpression(t *testing.T) {
	sql := "SELECT * FROM users"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	fields := ExtractFields(selectStmt)

	// SELECT * should return a single field with name "*"
	if len(fields) != 1 || fields[0].Name != "*" {
		t.Errorf("Expected single '*' field, got %v", fields)
	}
}

func TestParsedSQL_JSONSerialization(t *testing.T) {
	sql := "SELECT actual_beds, planned_rate FROM emr WHERE department = '某科室'"

	result, err := ParseSQL(sql)
	if err != nil {
		t.Fatalf("ParseSQL failed: %v", err)
	}

	jsonBytes, err := result.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	if !strings.Contains(string(jsonBytes), "actual_beds") {
		t.Error("JSON should contain field name 'actual_beds'")
	}
}

func TestParsedSQL_ToJSON(t *testing.T) {
	parsed := types.NewParsedSQL(
		[]types.SQLField{
			*types.NewSQLField("field1", "table1", "", "string", 0),
		},
		[]string{"table1"},
		[]string{"condition1"},
		"SELECT field1 FROM table1 WHERE condition1",
	)

	jsonBytes, err := parsed.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	jsonStr := string(jsonBytes)
	if !strings.Contains(jsonStr, "field1") {
		t.Error("JSON should contain field1")
	}
	if !strings.Contains(jsonStr, "table1") {
		t.Error("JSON should contain table1")
	}
}

func TestExtractTables_LeftJoin(t *testing.T) {
	sql := "SELECT u.id, o.total FROM users u LEFT JOIN orders o ON u.id = o.user_id WHERE u.active = 1"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	tables := ExtractTables(selectStmt)

	if len(tables) < 2 {
		t.Errorf("Expected at least 2 tables for LEFT JOIN, got %d", len(tables))
	}
}

func TestExtractTables_RightJoin(t *testing.T) {
	sql := "SELECT u.id, o.total FROM users u RIGHT JOIN orders o ON u.id = o.user_id"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	tables := ExtractTables(selectStmt)

	if len(tables) < 2 {
		t.Errorf("Expected at least 2 tables for RIGHT JOIN, got %d", len(tables))
	}
}

func TestExtractTables_CrossJoin(t *testing.T) {
	sql := "SELECT * FROM users, orders"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	tables := ExtractTables(selectStmt)

	if len(tables) < 2 {
		t.Errorf("Expected at least 2 tables for CROSS JOIN, got %d", len(tables))
	}
}

func TestExtractConditions_OR(t *testing.T) {
	sql := "SELECT * FROM users WHERE department = '内科' OR department = '外科'"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	conditions := ExtractConditions(selectStmt)

	if len(conditions) < 2 {
		t.Errorf("Expected conditions from OR expression, got %d", len(conditions))
	}
}

func TestExtractConditions_IN(t *testing.T) {
	sql := "SELECT * FROM users WHERE department IN ('内科', '外科', '儿科')"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	conditions := ExtractConditions(selectStmt)

	if len(conditions) == 0 {
		t.Error("Expected at least one condition for IN expression")
	}
}

func TestExtractConditions_ISNULL(t *testing.T) {
	sql := "SELECT * FROM users WHERE department IS NULL"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	conditions := ExtractConditions(selectStmt)

	if len(conditions) == 0 {
		t.Error("Expected at least one condition for IS NULL expression")
	}
}

func TestExtractConditions_NOT(t *testing.T) {
	sql := "SELECT * FROM users WHERE NOT department = '内科'"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	conditions := ExtractConditions(selectStmt)

	if len(conditions) == 0 {
		t.Error("Expected at least one condition for NOT expression")
	}
}

func TestExtractFields_TableQualifier(t *testing.T) {
	sql := "SELECT t.id, t.name FROM users t"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	fields := ExtractFields(selectStmt)

	if len(fields) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(fields))
	}

	// First field should have table qualifier
	if fields[0].Table != "t" {
		t.Errorf("Expected table 't', got '%s'", fields[0].Table)
	}
}

func TestExtractFields_FuncExpr(t *testing.T) {
	sql := "SELECT COUNT(id), SUM(amount), AVG(rate) FROM billing"
	stmt, _ := sqlparser.Parse(sql)
	selectStmt := stmt.(*sqlparser.Select)

	fields := ExtractFields(selectStmt)

	if len(fields) < 3 {
		t.Errorf("Expected 3 fields for aggregate functions, got %d", len(fields))
	}
}

func TestInferType_MorePatterns(t *testing.T) {
	testCases := []struct {
		fieldName string
		expected  string
	}{
		{"total_count", "int"},
		{"patient_num", "int"},
		{"death_total", "int"},
		{"revenue_ratio", "float"},
		{"percentage_rate", "float"},
		{"admission_date", "datetime"},
		{"surgery_time", "datetime"},
		{"record_dt", "datetime"},
		{"user_code", "string"},
		{"item_id", "string"},
		{"active_flag", "bool"},
		{"has_record", "bool"},
	}

	for _, tc := range testCases {
		result := inferType(tc.fieldName)
		if result != tc.expected {
			t.Errorf("inferType(%s): expected '%s', got '%s'", tc.fieldName, tc.expected, result)
		}
	}
}

func TestParseSQL_BasicSelectAlias(t *testing.T) {
	sql := "SELECT actual_beds, planned_rate FROM emr WHERE department = '某科室'"

	result, err := ParseSQL(sql)
	if err != nil {
		t.Fatalf("ParseSQL failed: %v", err)
	}

	if len(result.Fields) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(result.Fields))
	}

	if result.Fields[0].Name != "actual_beds" {
		t.Errorf("Expected first field 'actual_beds', got '%s'", result.Fields[0].Name)
	}

	if result.Fields[1].Name != "planned_rate" {
		t.Errorf("Expected second field 'planned_rate', got '%s'", result.Fields[1].Name)
	}

	if len(result.Tables) != 1 || result.Tables[0] != "emr" {
		t.Errorf("Expected table 'emr', got %v", result.Tables)
	}

	if len(result.Conditions) == 0 {
		t.Error("Expected at least one condition from WHERE clause")
	}
}

func TestAppendTables_Empty(t *testing.T) {
	var tables []string
	result := appendTables(tables, nil)
	if len(result) != 0 {
		t.Errorf("Expected 0 tables, got %d", len(result))
	}
}
