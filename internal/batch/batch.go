package batch

import (
	"fmt"
	"os"
	"path/filepath"

	"review-caliber-discrepancy-signoff/internal/comparator"
	"review-caliber-discrepancy-signoff/internal/dsl"
	"review-caliber-discrepancy-signoff/internal/parser"
	documentpkg "review-caliber-discrepancy-signoff/internal/parser/document"
	"review-caliber-discrepancy-signoff/pkg/types"
)

// BatchResult represents the result of a batch comparison
type BatchResult struct {
	SQLFile      string
	CaliberFile  string
	Report       *types.ComparisonReport
	Error        error
	DiscrepancyCount int
}

// BatchSummary represents a summary of all batch results
type BatchSummary struct {
	TotalFiles     int
	SuccessCount   int
	FailureCount   int
	TotalDiscrepancies int
	AgreedCount    int
	PendingCount   int
	RejectedCount  int
	Results        []*BatchResult
}

// BatchCompare performs batch comparison of multiple SQL files against caliber documents
func BatchCompare(sqlFiles, caliberFiles []string) ([]*types.ComparisonReport, error) {
	if len(sqlFiles) == 0 {
		return nil, fmt.Errorf("no SQL files provided")
	}
	if len(caliberFiles) == 0 {
		return nil, fmt.Errorf("no caliber files provided")
	}

	// Pair SQL files with caliber files (can be 1:1 or 1:many)
	reports := make([]*types.ComparisonReport, 0, len(sqlFiles))

	for i, sqlFile := range sqlFiles {
		// Use corresponding caliber file or fall back to last one
		caliberFile := sqlFile // placeholder
		if i < len(caliberFiles) {
			caliberFile = caliberFiles[i]
		} else if len(caliberFiles) > 0 {
			caliberFile = caliberFiles[len(caliberFiles)-1]
		}

		report, err := comparePair(sqlFile, caliberFile)
		if err != nil {
			// Skip failed comparisons but continue
			continue
		}
		reports = append(reports, report)
	}

	return reports, nil
}

// comparePair compares a single SQL file with a caliber file
func comparePair(sqlFile, caliberFile string) (*types.ComparisonReport, error) {
	// Read SQL file
	sqlBytes, err := os.ReadFile(sqlFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read SQL file: %w", err)
	}

	// Parse SQL
	parsedSQL, err := parser.ParseSQL(string(sqlBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to parse SQL: %w", err)
	}

	// Extract text from caliber document
	caliberText, err := documentpkg.ExtractTextFromFile(caliberFile)
	if err != nil {
		caliberText = ""
	}

	// Build caliber AST
	var caliberAST *dsl.CaliberAST
	if caliberText != "" {
		tokenizer := dsl.NewTokenizer(caliberText)
		tokens, err := tokenizer.Tokens()
		if err == nil {
			caliberAST, _ = dsl.ParseCaliberAST(tokens)
		}
	}

	// If no caliber AST, create minimal one
	if caliberAST == nil {
		tokenizer := dsl.NewTokenizer("分母为默认字段 分子为默认字段")
		tokens, _ := tokenizer.Tokens()
		caliberAST, _ = dsl.ParseCaliberAST(tokens)
	}

	// Detect discrepancies
	sqlFields := make([]*types.SQLField, len(parsedSQL.Fields))
	for i := range parsedSQL.Fields {
		sqlFields[i] = &parsedSQL.Fields[i]
	}

	discrepancies := comparator.DetectDiscrepancies(sqlFields, caliberAST)

	// Build report
	report := comparator.BuildComparisonReport(
		filepath.Base(filepath.Dir(sqlFile)),
		filepath.Base(sqlFile),
		discrepancies,
	)

	return report, nil
}

// GenerateBatchSummary creates a summary from batch results
func GenerateBatchSummary(results []*BatchResult) *BatchSummary {
	summary := &BatchSummary{
		TotalFiles: len(results),
		Results:    results,
	}

	for _, r := range results {
		if r.Error != nil {
			summary.FailureCount++
			continue
		}
		summary.SuccessCount++
		summary.TotalDiscrepancies += r.DiscrepancyCount

		stats := types.NewDiscrepancyStats(r.Report.Entries)
		summary.AgreedCount += stats.Agreed
		summary.PendingCount += stats.Pending
		summary.RejectedCount += stats.Rejected
	}

	return summary
}

// ListSQLFiles lists all SQL files in a directory
func ListSQLFiles(dir string) ([]string, error) {
	var files []string

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if filepath.Ext(entry.Name()) == ".sql" {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}

	return files, nil
}

// ListCaliberFiles lists all caliber definition files in a directory
func ListCaliberFiles(dir string) ([]string, error) {
	var files []string

	extensions := []string{".txt", ".pdf", ".docx"}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := filepath.Ext(entry.Name())
		for _, validExt := range extensions {
			if ext == validExt {
				files = append(files, filepath.Join(dir, entry.Name()))
				break
			}
		}
	}

	return files, nil
}