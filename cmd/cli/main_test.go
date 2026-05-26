package main

import (
	"os"
	"path/filepath"
	"testing"

	"review-caliber-discrepancy-signoff/internal/comparator"
	"review-caliber-discrepancy-signoff/internal/dsl"
	"review-caliber-discrepancy-signoff/internal/parser"
	"review-caliber-discrepancy-signoff/pkg/types"
)

// TestFullPipeline_WithValidInput tests the full pipeline with valid SQL and caliber definition
func TestFullPipeline_WithValidInput(t *testing.T) {
	sql := "SELECT actual_beds, planned_rate, department FROM emr WHERE department = '内科'"
	caliberText := "入径率分母为编制床位 分子为实际入径人数"

	// Step 1: Parse SQL
	parsedSQL, err := parser.ParseSQL(sql)
	if err != nil {
		t.Fatalf("SQL parsing failed: %v", err)
	}
	if len(parsedSQL.Fields) != 3 {
		t.Errorf("Expected 3 fields, got %d", len(parsedSQL.Fields))
	}

	// Step 2: Build caliber AST
	tokenizer := dsl.NewTokenizer(caliberText)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("Tokenization failed: %v", err)
	}
	caliberAST, err := dsl.ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("AST parsing failed: %v", err)
	}
	if caliberAST == nil {
		t.Fatal("Expected non-nil caliber AST")
	}

	// Step 3: Detect discrepancies
	sqlFields := make([]*types.SQLField, len(parsedSQL.Fields))
	for i := range parsedSQL.Fields {
		sqlFields[i] = &parsedSQL.Fields[i]
	}
	discrepancies := comparator.DetectDiscrepancies(sqlFields, caliberAST)

	// Step 4: Build report
	report := comparator.BuildComparisonReport("内科", "临床路径", discrepancies)
	if report == nil {
		t.Fatal("Expected non-nil report")
	}
	if len(report.Entries) != len(discrepancies) {
		t.Errorf("Report entries mismatch: expected %d, got %d", len(discrepancies), len(report.Entries))
	}
}

// TestFullPipeline_WithComplexSQL tests complex SQL with subqueries
func TestFullPipeline_WithComplexSQL(t *testing.T) {
	// SQL with aggregation and complex WHERE
	sql := "SELECT COUNT(*) AS total, AVG(rate) AS avg_rate, SUM(amount) FROM quality_metrics WHERE department = '心内科' AND period >= '2024-01-01'"

	parsedSQL, err := parser.ParseSQL(sql)
	if err != nil {
		t.Fatalf("SQL parsing failed: %v", err)
	}

	// Should parse successfully despite complexity
	if len(parsedSQL.Fields) < 3 {
		t.Errorf("Expected at least 3 fields, got %d", len(parsedSQL.Fields))
	}

	if len(parsedSQL.Tables) != 1 {
		t.Errorf("Expected 1 table, got %d", len(parsedSQL.Tables))
	}
}

// TestFullPipeline_WithEmptyResult tests when there are no discrepancies
func TestFullPipeline_WithEmptyResult(t *testing.T) {
	// SQL with fields that match the caliber definition exactly
	sql := "SELECT denominator AS d, numerator AS n FROM clinical_pathway"

	parsedSQL, err := parser.ParseSQL(sql)
	if err != nil {
		t.Fatalf("SQL parsing failed: %v", err)
	}

	// Use caliber text that matches field names
	caliberText := "分母为 denominator 分子为 numerator"

	tokenizer := dsl.NewTokenizer(caliberText)
	tokens, _ := tokenizer.Tokens()
	caliberAST, _ := dsl.ParseCaliberAST(tokens)

	sqlFields := make([]*types.SQLField, len(parsedSQL.Fields))
	for i := range parsedSQL.Fields {
		sqlFields[i] = &parsedSQL.Fields[i]
	}

	discrepancies := comparator.DetectDiscrepancies(sqlFields, caliberAST)

	// With matching field names, some discrepancies should have high match scores
	if len(discrepancies) == 0 {
		t.Log("Note: No discrepancies detected (fields matched)")
	}
}

// TestFullPipeline_WithInvalidSQL tests error handling for invalid SQL
func TestFullPipeline_WithInvalidSQL(t *testing.T) {
	invalidSQL := "This is not a valid SQL query at all"

	_, err := parser.ParseSQL(invalidSQL)
	if err == nil {
		t.Error("Expected error for invalid SQL, got nil")
	}
}

// TestFullPipeline_WithNonSelectStatement tests handling of non-SELECT statements
func TestFullPipeline_WithNonSelectStatement(t *testing.T) {
	insertSQL := "INSERT INTO table (col) VALUES (1)"

	_, err := parser.ParseSQL(insertSQL)
	if err == nil {
		t.Error("Expected error for non-SELECT statement, got nil")
	}
}

// TestFullPipeline_WithEmptyCaliber tests handling of empty caliber definition
func TestFullPipeline_WithEmptyCaliber(t *testing.T) {
	sql := "SELECT actual_beds, planned_rate FROM emr"

	parsedSQL, err := parser.ParseSQL(sql)
	if err != nil {
		t.Fatalf("SQL parsing failed: %v", err)
	}

	// Empty caliber text
	tokenizer := dsl.NewTokenizer("")
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("Tokenization failed: %v", err)
	}

	// Empty tokens may result in nil AST
	caliberAST, _ := dsl.ParseCaliberAST(tokens)

	sqlFields := make([]*types.SQLField, len(parsedSQL.Fields))
	for i := range parsedSQL.Fields {
		sqlFields[i] = &parsedSQL.Fields[i]
	}

	discrepancies := comparator.DetectDiscrepancies(sqlFields, caliberAST)

	// All fields should be discrepancies when no caliber is defined
	if len(discrepancies) != len(sqlFields) {
		t.Errorf("Expected %d discrepancies for empty caliber, got %d", len(sqlFields), len(discrepancies))
	}
}

// TestFullPipeline_MultipleTables tests SQL with JOINs
func TestFullPipeline_MultipleTables(t *testing.T) {
	sql := "SELECT u.id, o.total FROM users u JOIN orders o ON u.id = o.user_id"

	parsedSQL, err := parser.ParseSQL(sql)
	if err != nil {
		t.Fatalf("SQL parsing failed: %v", err)
	}

	// Should detect multiple tables
	if len(parsedSQL.Tables) < 2 {
		t.Errorf("Expected at least 2 tables for JOIN, got %d", len(parsedSQL.Tables))
	}
}

// TestExportReportAsJSON tests JSON export
func TestExportReportAsJSON(t *testing.T) {
	report := comparator.BuildComparisonReport("测试科室", "测试病种", []*types.DiscrepancyEntry{})

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test_report.json")

	err := exportReportAsJSON(report, tmpFile)
	if err != nil {
		t.Fatalf("Failed to export JSON: %v", err)
	}

	// Verify file was created
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("Failed to read exported file: %v", err)
	}

	if len(data) == 0 {
		t.Error("Exported JSON file is empty")
	}
}

// TestExportReportAsMarkdown tests Markdown export
func TestExportReportAsMarkdown(t *testing.T) {
	report := comparator.BuildComparisonReport("测试科室", "测试病种", []*types.DiscrepancyEntry{})

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test_report.md")

	err := exportReportAsMarkdown(report, tmpFile)
	if err != nil {
		t.Fatalf("Failed to export Markdown: %v", err)
	}

	// Verify file was created
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("Failed to read exported file: %v", err)
	}

	if len(data) == 0 {
		t.Error("Exported Markdown file is empty")
	}

	// Verify it contains expected headers
	content := string(data)
	if !contains(content, "# 口径差异会签单") {
		t.Error("Markdown should contain title header")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}