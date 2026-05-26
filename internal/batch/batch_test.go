package batch

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"review-caliber-discrepancy-signoff/internal/comparator"
	"review-caliber-discrepancy-signoff/pkg/types"
)

func TestBatchCompare(t *testing.T) {
	// This test uses the actual comparison logic, so we need sample files
	// We'll create temp files for testing

	// Create temp directory
	tmpDir := t.TempDir()

	// Create a sample SQL file
	sqlContent := "SELECT actual_beds, planned_rate FROM emr WHERE department = '内科'"
	sqlPath := filepath.Join(tmpDir, "test.sql")
	if err := os.WriteFile(sqlPath, []byte(sqlContent), 0644); err != nil {
		t.Fatalf("Failed to write SQL file: %v", err)
	}

	// Create a sample caliber file
	caliberContent := "入径率分母为编制床位 分子为实际入径人数"
	caliberPath := filepath.Join(tmpDir, "caliber.txt")
	if err := os.WriteFile(caliberPath, []byte(caliberContent), 0644); err != nil {
		t.Fatalf("Failed to write caliber file: %v", err)
	}

	// Test BatchCompare with single pair
	reports, err := BatchCompare([]string{sqlPath}, []string{caliberPath})
	if err != nil {
		t.Fatalf("BatchCompare failed: %v", err)
	}

	if len(reports) == 0 {
		t.Error("Expected at least one report")
	}
}

func TestBatchCompare_EmptySQLFiles(t *testing.T) {
	_, err := BatchCompare([]string{}, []string{})
	if err == nil {
		t.Error("Expected error for empty SQL files")
	}
}

func TestBatchCompare_EmptyCaliberFiles(t *testing.T) {
	tmpDir := t.TempDir()
	sqlPath := filepath.Join(tmpDir, "test.sql")
	os.WriteFile(sqlPath, []byte("SELECT 1"), 0644)

	_, err := BatchCompare([]string{sqlPath}, []string{})
	if err == nil {
		t.Error("Expected error for empty caliber files")
	}
}

func TestGenerateBatchSummary(t *testing.T) {
	results := []*BatchResult{
		{
			SQLFile:           "sql1.sql",
			CaliberFile:       "caliber1.txt",
			DiscrepancyCount: 5,
			Report: comparator.BuildComparisonReport("内科", "病种1", []*types.DiscrepancyEntry{
				{Status: types.DiscrepancyAgreed},
				{Status: types.DiscrepancyPending},
				{Status: types.DiscrepancyRejected},
			}),
		},
		{
			SQLFile:           "sql2.sql",
			CaliberFile:       "caliber2.txt",
			DiscrepancyCount: 3,
			Report: comparator.BuildComparisonReport("外科", "病种2", []*types.DiscrepancyEntry{
				{Status: types.DiscrepancyAgreed},
				{Status: types.DiscrepancyAgreed},
			}),
		},
		{
			Error:        fmt.Errorf("some error"),
			SQLFile:      "sql3.sql",
			CaliberFile:  "caliber3.txt",
		},
	}

	summary := GenerateBatchSummary(results)

	if summary.TotalFiles != 3 {
		t.Errorf("Expected 3 total files, got %d", summary.TotalFiles)
	}
	if summary.SuccessCount != 2 {
		t.Errorf("Expected 2 success, got %d", summary.SuccessCount)
	}
	if summary.FailureCount != 1 {
		t.Errorf("Expected 1 failure, got %d", summary.FailureCount)
	}
	if summary.TotalDiscrepancies != 8 {
		t.Errorf("Expected 8 total discrepancies, got %d", summary.TotalDiscrepancies)
	}
	if summaryAgreedCount := summaryAgreedCount(results); summaryAgreedCount != 3 {
		t.Errorf("Expected 3 agreed, got %d", summaryAgreedCount)
	}
}

func summaryAgreedCount(results []*BatchResult) int {
	count := 0
	for _, r := range results {
		if r.Report != nil {
			stats := types.NewDiscrepancyStats(r.Report.Entries)
			count += stats.Agreed
		}
	}
	return count
}

func TestListSQLFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create some test files
	files := []string{"test1.sql", "test2.sql", "test3.txt"}
	for _, name := range files {
		path := filepath.Join(tmpDir, name)
		os.WriteFile(path, []byte("SELECT 1"), 0644)
	}

	sqlFiles, err := ListSQLFiles(tmpDir)
	if err != nil {
		t.Fatalf("ListSQLFiles failed: %v", err)
	}

	if len(sqlFiles) != 2 {
		t.Errorf("Expected 2 SQL files, got %d", len(sqlFiles))
	}
}

func TestListCaliberFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create some test files
	files := []string{"caliber1.txt", "caliber2.pdf", "caliber3.docx", "caliber4.xlsx"}
	for _, name := range files {
		path := filepath.Join(tmpDir, name)
		os.WriteFile(path, []byte("content"), 0644)
	}

	caliberFiles, err := ListCaliberFiles(tmpDir)
	if err != nil {
		t.Fatalf("ListCaliberFiles failed: %v", err)
	}

	if len(caliberFiles) != 3 {
		t.Errorf("Expected 3 caliber files, got %d", len(caliberFiles))
	}
}

func TestListSQLFiles_DirectoryNotExist(t *testing.T) {
	_, err := ListSQLFiles("/nonexistent/directory")
	if err == nil {
		t.Error("Expected error for nonexistent directory")
	}
}

func TestListCaliberFiles_DirectoryNotExist(t *testing.T) {
	_, err := ListCaliberFiles("/nonexistent/directory")
	if err == nil {
		t.Error("Expected error for nonexistent directory")
	}
}

func TestComparePair(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a sample SQL file
	sqlPath := filepath.Join(tmpDir, "test.sql")
	os.WriteFile(sqlPath, []byte("SELECT actual_beds FROM emr"), 0644)

	// Create a sample caliber file
	caliberPath := filepath.Join(tmpDir, "caliber.txt")
	os.WriteFile(caliberPath, []byte("入径率分母为编制床位"), 0644)

	report, err := comparePair(sqlPath, caliberPath)
	if err != nil {
		t.Fatalf("comparePair failed: %v", err)
	}

	if report == nil {
		t.Fatal("Expected non-nil report")
	}
}

func TestComparePair_InvalidSQL(t *testing.T) {
	tmpDir := t.TempDir()

	sqlPath := filepath.Join(tmpDir, "test.sql")
	os.WriteFile(sqlPath, []byte("INVALID SQL"), 0644)

	caliberPath := filepath.Join(tmpDir, "caliber.txt")
	os.WriteFile(caliberPath, []byte("分母"), 0644)

	_, err := comparePair(sqlPath, caliberPath)
	if err == nil {
		t.Error("Expected error for invalid SQL")
	}
}