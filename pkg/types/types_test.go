package types

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewSQLField(t *testing.T) {
	field := NewSQLField("actual_beds", "emr", "beds", "int", 0)
	if field.Name != "actual_beds" {
		t.Errorf("expected Name 'actual_beds', got '%s'", field.Name)
	}
	if field.Table != "emr" {
		t.Errorf("expected Table 'emr', got '%s'", field.Table)
	}
	if field.Alias != "beds" {
		t.Errorf("expected Alias 'beds', got '%s'", field.Alias)
	}
	if field.Type != "int" {
		t.Errorf("expected Type 'int', got '%s'", field.Type)
	}
	if field.Pos != 0 {
		t.Errorf("expected Pos 0, got %d", field.Pos)
	}
}

func TestNewParsedSQL(t *testing.T) {
	fields := []SQLField{
		{Name: "actual_beds", Table: "emr", Alias: "", Type: "int", Pos: 0},
		{Name: "planned_rate", Table: "emr", Alias: "", Type: "float", Pos: 1},
	}
	tables := []string{"emr"}
	conditions := []string{"department = '某科室'"}
	parsed := NewParsedSQL(fields, tables, conditions, "SELECT actual_beds, planned_rate FROM emr WHERE department = '某科室'")

	if len(parsed.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(parsed.Fields))
	}
	if len(parsed.Tables) != 1 {
		t.Errorf("expected 1 table, got %d", len(parsed.Tables))
	}
	if len(parsed.Conditions) != 1 {
		t.Errorf("expected 1 condition, got %d", len(parsed.Conditions))
	}
}

func TestNewToken(t *testing.T) {
	token := NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator")
	if token.Type != TokenKeyword {
		t.Errorf("expected Type 'keyword', got '%s'", token.Type)
	}
	if token.Value != "分母" {
		t.Errorf("expected Value '分母', got '%s'", token.Value)
	}
	if token.SemanticTag != "denominator" {
		t.Errorf("expected SemanticTag 'denominator', got '%s'", token.SemanticTag)
	}
}

func TestNewASTNode(t *testing.T) {
	token := NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator")
	children := []*ASTNode{}
	attrs := map[string]string{"unit": "床位"}
	node := NewASTNode(NodeDenominator, token, children, attrs)

	if node.Type != NodeDenominator {
		t.Errorf("expected Type 'denominator', got '%s'", node.Type)
	}
	if node.Attributes["unit"] != "床位" {
		t.Errorf("expected Attribute 'unit'='床位', got '%s'", node.Attributes["unit"])
	}
	if len(node.Children) != 0 {
		t.Errorf("expected 0 children, got %d", len(node.Children))
	}
}

func TestNewCaliberAST(t *testing.T) {
	token := NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator")
	root := NewASTNode(NodeDenominator, token, nil, nil)
	ast := NewCaliberAST(root, "v1.0", "入径率分母为编制床位")

	if ast.Version != "v1.0" {
		t.Errorf("expected Version 'v1.0', got '%s'", ast.Version)
	}
	if ast.SourceText != "入径率分母为编制床位" {
		t.Errorf("expected SourceText '入径率分母为编制床位', got '%s'", ast.SourceText)
	}
	if ast.Root == nil {
		t.Error("expected non-nil Root")
	}
}

func TestNewFieldMapping(t *testing.T) {
	sqlField := NewSQLField("actual_beds", "emr", "", "int", 0)
	mapping := NewFieldMapping(sqlField, nil, 0.85, StatusAgreed)

	if mapping.MatchScore != 0.85 {
		t.Errorf("expected MatchScore 0.85, got %f", mapping.MatchScore)
	}
	if mapping.Status != StatusAgreed {
		t.Errorf("expected Status 'agreed', got '%s'", mapping.Status)
	}
	if mapping.SQLField.Name != "actual_beds" {
		t.Errorf("expected SQLField.Name 'actual_beds', got '%s'", mapping.SQLField.Name)
	}
}

func TestNewDiscrepancyEntry(t *testing.T) {
	sqlField := NewSQLField("actual_beds", "emr", "", "int", 0)
	entry := NewDiscrepancyEntry(sqlField, "编制床位", "实际床位", "字段口径不一致", DiscrepancyPending)

	if entry.SQLField.Name != "actual_beds" {
		t.Errorf("expected SQLField.Name 'actual_beds', got '%s'", entry.SQLField.Name)
	}
	if entry.ExpectedCaliber != "编制床位" {
		t.Errorf("expected ExpectedCaliber '编制床位', got '%s'", entry.ExpectedCaliber)
	}
	if entry.ActualCaliber != "实际床位" {
		t.Errorf("expected ActualCaliber '实际床位', got '%s'", entry.ActualCaliber)
	}
	if entry.Status != DiscrepancyPending {
		t.Errorf("expected Status 'pending', got '%s'", entry.Status)
	}
}

func TestNewComparisonReport(t *testing.T) {
	sqlField := NewSQLField("actual_beds", "emr", "", "int", 0)
	entries := []*DiscrepancyEntry{
		NewDiscrepancyEntry(sqlField, "编制床位", "实际床位", "字段口径不一致", DiscrepancyPending),
	}
	report := NewComparisonReport("D001", "C001", entries, "存在1处口径差异")

	if report.DepartmentCode != "D001" {
		t.Errorf("expected DepartmentCode 'D001', got '%s'", report.DepartmentCode)
	}
	if report.DiseaseCode != "C001" {
		t.Errorf("expected DiseaseCode 'C001', got '%s'", report.DiseaseCode)
	}
	if len(report.Entries) != 1 {
		t.Errorf("expected 1 entry, got %d", len(report.Entries))
	}
	if report.Version != "1.0.0" {
		t.Errorf("expected Version '1.0.0', got '%s'", report.Version)
	}
}

func TestComparisonReportToJSON(t *testing.T) {
	sqlField := NewSQLField("actual_beds", "emr", "", "int", 0)
	entries := []*DiscrepancyEntry{
		NewDiscrepancyEntry(sqlField, "编制床位", "实际床位", "字段口径不一致", DiscrepancyPending),
	}
	report := NewComparisonReport("D001", "C001", entries, "存在1处口径差异")

	jsonBytes, err := report.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	// Verify it's valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	if parsed["department_code"] != "D001" {
		t.Errorf("expected department_code 'D001', got '%v'", parsed["department_code"])
	}
}

func TestNewDiscrepancyStats(t *testing.T) {
	sqlField := NewSQLField("field1", "emr", "", "int", 0)
	entries := []*DiscrepancyEntry{
		NewDiscrepancyEntry(sqlField, "a", "b", "d1", DiscrepancyAgreed),
		NewDiscrepancyEntry(sqlField, "a", "b", "d2", DiscrepancyAgreed),
		NewDiscrepancyEntry(sqlField, "a", "b", "d3", DiscrepancyPending),
		NewDiscrepancyEntry(sqlField, "a", "b", "d4", DiscrepancyRejected),
	}

	stats := NewDiscrepancyStats(entries)

	if stats.Total != 4 {
		t.Errorf("expected Total 4, got %d", stats.Total)
	}
	if stats.Agreed != 2 {
		t.Errorf("expected Agreed 2, got %d", stats.Agreed)
	}
	if stats.Pending != 1 {
		t.Errorf("expected Pending 1, got %d", stats.Pending)
	}
	if stats.Rejected != 1 {
		t.Errorf("expected Rejected 1, got %d", stats.Rejected)
	}
	if stats.AgreedRate != 50.0 {
		t.Errorf("expected AgreedRate 50.0, got %f", stats.AgreedRate)
	}
}

func TestNewDiscrepancyStatsEmpty(t *testing.T) {
	entries := []*DiscrepancyEntry{}
	stats := NewDiscrepancyStats(entries)

	if stats.Total != 0 {
		t.Errorf("expected Total 0, got %d", stats.Total)
	}
	if stats.AgreedRate != 0.0 {
		t.Errorf("expected AgreedRate 0.0, got %f", stats.AgreedRate)
	}
}

func TestJSONSerializationRoundTrip(t *testing.T) {
	sqlField := NewSQLField("actual_beds", "emr", "", "int", 0)
	entries := []*DiscrepancyEntry{
		NewDiscrepancyEntry(sqlField, "编制床位", "实际床位", "字段口径不一致", DiscrepancyPending),
	}
	original := NewComparisonReport("D001", "C001", entries, "存在1处口径差异")

	// Serialize
	jsonBytes, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	// Deserialize
	var parsed ComparisonReport
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// Verify
	if parsed.DepartmentCode != original.DepartmentCode {
		t.Errorf("DepartmentCode mismatch: got '%s', want '%s'", parsed.DepartmentCode, original.DepartmentCode)
	}
	if parsed.DiseaseCode != original.DiseaseCode {
		t.Errorf("DiseaseCode mismatch: got '%s', want '%s'", parsed.DiseaseCode, original.DiseaseCode)
	}
	if len(parsed.Entries) != len(original.Entries) {
		t.Errorf("Entries length mismatch: got %d, want %d", len(parsed.Entries), len(original.Entries))
	}
}

func TestTokenTypeConstants(t *testing.T) {
	// Verify token type constants are distinct
	types := []TokenType{
		TokenKeyword, TokenField, TokenOperator, TokenNumber,
		TokenDate, TokenUnit, TokenText, TokenEOL, TokenUnknown,
	}
	seen := make(map[TokenType]bool)
	for _, tt := range types {
		if seen[tt] {
			t.Errorf("duplicate TokenType: %s", tt)
		}
		seen[tt] = true
	}
}

func TestNodeTypeConstants(t *testing.T) {
	// Verify node type constants are distinct
	types := []NodeType{
		NodeRoot, NodeDenominator, NodeNumerator,
		NodeFormula, NodeCondition, NodeModifier,
	}
	seen := make(map[NodeType]bool)
	for _, nt := range types {
		if seen[nt] {
			t.Errorf("duplicate NodeType: %s", nt)
		}
		seen[nt] = true
	}
}

func TestMappingStatusConstants(t *testing.T) {
	// Verify mapping status constants are distinct
	statuses := []MappingStatus{StatusAgreed, StatusPending, StatusRejected}
	seen := make(map[MappingStatus]bool)
	for _, s := range statuses {
		if seen[s] {
			t.Errorf("duplicate MappingStatus: %s", s)
		}
		seen[s] = true
	}
}

func TestDiscrepancyStatusConstants(t *testing.T) {
	// Verify discrepancy status constants are distinct
	statuses := []DiscrepancyStatus{DiscrepancyAgreed, DiscrepancyPending, DiscrepancyRejected}
	seen := make(map[DiscrepancyStatus]bool)
	for _, s := range statuses {
		if seen[s] {
			t.Errorf("duplicate DiscrepancyStatus: %s", s)
		}
		seen[s] = true
	}
}

func TestComparisonReportGeneratedAt(t *testing.T) {
	entries := []*DiscrepancyEntry{}
	before := time.Now()
	report := NewComparisonReport("D001", "C001", entries, "无差异")
	after := time.Now()

	if report.GeneratedAt.Before(before) || report.GeneratedAt.After(after) {
		t.Errorf("GeneratedAt not in expected range")
	}

	if report.GeneratedBy != "review-caliber-discrepancy-signoff" {
		t.Errorf("expected GeneratedBy 'review-caliber-discrepancy-signoff', got '%s'", report.GeneratedBy)
	}
}
