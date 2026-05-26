package pdfgen

import (
	"os"
	"path/filepath"
	"testing"

	"review-caliber-discrepancy-signoff/pkg/types"
)

func TestGenerateReport(t *testing.T) {
	// Create a test comparison report
	entries := []*types.DiscrepancyEntry{
		{
			SQLField:        types.NewSQLField("actual_beds", "emr", "", "int", 0),
			ExpectedCaliber: "编制床位",
			ActualCaliber:   "actual_beds",
			Description:     "字段 actual_beds 与口径编制床位 匹配一致",
			Status:          types.DiscrepancyAgreed,
		},
		{
			SQLField:        types.NewSQLField("planned_rate", "emr", "", "float", 1),
			ExpectedCaliber: "计划入径率",
			ActualCaliber:   "planned_rate",
			Description:     "字段 planned_rate 与口径计划入径率 存在语义差异（匹配度 75%），需人工确认",
			Status:          types.DiscrepancyPending,
		},
		{
			SQLField:        types.NewSQLField("unknown_field", "emr", "", "string", 2),
			ExpectedCaliber: "<无对应口径>",
			ActualCaliber:   "unknown_field",
			Description:     "字段 unknown_field 无法匹配到口径定义 <无对应口径>，语义完全不匹配",
			Status:          types.DiscrepancyRejected,
		},
	}

	report := types.NewComparisonReport("某科室", "某病种", entries, "比对完成")

	config := SignoffConfig{
		HospitalName: "某医院",
		Department:   "医务科",
		ReportTitle:  "临床路径入径率口径差异会签单",
		Signatories:  []string{"赵主任", "李科长", "王质控"},
	}

	// Create temp directory for output
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test_report.txt")

	// Test GenerateReport
	err := GenerateReport(report, config, outputPath)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Fatalf("Output file was not created: %s", outputPath)
	}

	// Verify file has content
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("Output file is empty")
	}

	// Check that key content is present
	content := string(data)
	if len(content) < 100 {
		t.Fatal("Output file content too short")
	}

	t.Logf("Generated report (%d bytes) to: %s", len(data), outputPath)
}

func TestSTATUS_COLORS(t *testing.T) {
	// Verify STATUS_COLORS map exists and has entries
	agreedColor, ok := STATUS_COLORS[types.DiscrepancyAgreed]
	if !ok {
		t.Error("STATUS_COLORS missing entry for DiscrepancyAgreed")
	}
	if len(agreedColor) != 3 {
		t.Errorf("STATUS_COLORS[DiscrepancyAgreed] should have 3 RGB values, got %d", len(agreedColor))
	}

	pendingColor, ok := STATUS_COLORS[types.DiscrepancyPending]
	if !ok {
		t.Error("STATUS_COLORS missing entry for DiscrepancyPending")
	}

	rejectedColor, ok := STATUS_COLORS[types.DiscrepancyRejected]
	if !ok {
		t.Error("STATUS_COLORS missing entry for DiscrepancyRejected")
	}

	t.Logf("STATUS_COLORS: Agreed=%v, Pending=%v, Rejected=%v", agreedColor, pendingColor, rejectedColor)
}

func TestSignoffConfig(t *testing.T) {
	config := SignoffConfig{
		HospitalName: "测试医院",
		Department:   "医务科",
		ReportTitle:  "测试报告",
		Signatories:  []string{"张三", "李四"},
	}

	gen := NewPDFGenerator(config)
	if gen == nil {
		t.Fatal("NewPDFGenerator returned nil")
	}

	if gen.config.HospitalName != config.HospitalName {
		t.Errorf("HospitalName mismatch: expected %s, got %s", config.HospitalName, gen.config.HospitalName)
	}
}

func TestSetPageLayout(t *testing.T) {
	gen := NewPDFGenerator(SignoffConfig{})

	// Test valid dimensions
	err := gen.SetPageLayout(595.28, 841.89) // A4
	if err != nil {
		t.Errorf("SetPageLayout failed: %v", err)
	}

	if gen.width != 595.28 || gen.height != 841.89 {
		t.Errorf("Page dimensions not set correctly")
	}

	// Test invalid dimensions
	err = gen.SetPageLayout(0, 841.89)
	if err == nil {
		t.Error("SetPageLayout should fail for zero width")
	}

	err = gen.SetPageLayout(595.28, -1)
	if err == nil {
		t.Error("SetPageLayout should fail for negative height")
	}
}

func TestAddLogo(t *testing.T) {
	gen := NewPDFGenerator(SignoffConfig{})

	// Test with empty path (should succeed)
	err := gen.AddLogo("")
	if err != nil {
		t.Errorf("AddLogo with empty path failed: %v", err)
	}

	// Test with non-existent file
	err = gen.AddLogo("nonexistent_logo.png")
	if err == nil {
		t.Error("AddLogo should fail for non-existent file")
	}
}

func TestAddHeader(t *testing.T) {
	gen := NewPDFGenerator(SignoffConfig{})

	// Test adding header
	err := gen.AddHeader("测试医院", "测试报告标题")
	if err != nil {
		t.Errorf("AddHeader failed: %v", err)
	}

	if gen.headerText != "测试医院 - 测试报告标题" {
		t.Errorf("headerText not set correctly: got %s", gen.headerText)
	}

	// Test with only hospital name
	gen2 := NewPDFGenerator(SignoffConfig{})
	err = gen2.AddHeader("仅医院名", "")
	if err != nil {
		t.Errorf("AddHeader with only hospital name failed: %v", err)
	}
	if gen2.headerText != "仅医院名" {
		t.Errorf("headerText not set correctly: got %s", gen2.headerText)
	}

	// Test with empty content (should fail)
	gen3 := NewPDFGenerator(SignoffConfig{})
	err = gen3.AddHeader("", "")
	if err == nil {
		t.Error("AddHeader should fail with empty content")
	}
}

func TestAddFooter(t *testing.T) {
	gen := NewPDFGenerator(SignoffConfig{})

	// Test adding footer
	err := gen.AddFooter(1, 5, "2024-01-15")
	if err != nil {
		t.Errorf("AddFooter failed: %v", err)
	}

	if gen.footerText == "" {
		t.Error("footerText is empty")
	}

	// Verify footer contains page info
	if !contains(gen.footerText, "第 1 页") {
		t.Error("footer missing page number")
	}
	if !contains(gen.footerText, "共 5 页") {
		t.Error("footer missing total pages")
	}
	if !contains(gen.footerText, "2024-01-15") {
		t.Error("footer missing date")
	}

	// Test with empty date
	gen2 := NewPDFGenerator(SignoffConfig{})
	err = gen2.AddFooter(2, 10, "")
	if err != nil {
		t.Errorf("AddFooter with empty date failed: %v", err)
	}
	if !contains(gen2.footerText, "第 2 页") {
		t.Error("footer missing page info")
	}
}

func TestAddLogoWithFile(t *testing.T) {
	// Create a temp file to use as logo
	tmpDir := t.TempDir()
	logoPath := filepath.Join(tmpDir, "test_logo.png")

	// Create a small valid file
	err := os.WriteFile(logoPath, []byte("fake png content"), 0644)
	if err != nil {
		t.Fatalf("Failed to create temp logo file: %v", err)
	}

	gen := NewPDFGenerator(SignoffConfig{})
	err = gen.AddLogo(logoPath)
	if err != nil {
		t.Errorf("AddLogo with valid file failed: %v", err)
	}

	if gen.logoPath != logoPath {
		t.Errorf("logoPath not set correctly: got %s", gen.logoPath)
	}
}

func TestAddColoredDiscrepancyEntry(t *testing.T) {
	entry := &types.DiscrepancyEntry{
		SQLField:        types.NewSQLField("test_field", "emr", "", "string", 0),
		ExpectedCaliber: "expected",
		ActualCaliber:   "actual",
		Description:     "test",
		Status:          types.DiscrepancyAgreed,
	}

	// Test valid color
	err := AddColoredDiscrepancyEntry(entry, [3]int{255, 0, 0})
	if err != nil {
		t.Errorf("AddColoredDiscrepancyEntry failed: %v", err)
	}

	// Test nil entry
	err = AddColoredDiscrepancyEntry(nil, [3]int{255, 0, 0})
	if err == nil {
		t.Error("AddColoredDiscrepancyEntry should fail with nil entry")
	}

	// Test invalid color values
	err = AddColoredDiscrepancyEntry(entry, [3]int{-1, 0, 0})
	if err == nil {
		t.Error("AddColoredDiscrepancyEntry should fail with negative color")
	}

	err = AddColoredDiscrepancyEntry(entry, [3]int{256, 0, 0})
	if err == nil {
		t.Error("AddColoredDiscrepancyEntry should fail with color > 255")
	}
}

func TestGetStatusColor(t *testing.T) {
	// Test all defined statuses
	agreedColor := GetStatusColor(types.DiscrepancyAgreed)
	if agreedColor != [3]int{0, 102, 204} {
		t.Errorf("GetStatusColor(Agreed) = %v, want [0 102 204]", agreedColor)
	}

	pendingColor := GetStatusColor(types.DiscrepancyPending)
	if pendingColor != [3]int{255, 204, 0} {
		t.Errorf("GetStatusColor(Pending) = %v, want [255 204 0]", pendingColor)
	}

	rejectedColor := GetStatusColor(types.DiscrepancyRejected)
	if rejectedColor != [3]int{204, 0, 0} {
		t.Errorf("GetStatusColor(Rejected) = %v, want [204 0 0]", rejectedColor)
	}

	// Test unknown status (should return gray)
	unknownColor := GetStatusColor(types.DiscrepancyStatus("unknown"))
	if unknownColor != [3]int{128, 128, 128} {
		t.Errorf("GetStatusColor(unknown) = %v, want [128 128 128]", unknownColor)
	}
}

func TestFormatStatusText(t *testing.T) {
	tests := []struct {
		status     types.DiscrepancyStatus
		shouldContain string
	}{
		{types.DiscrepancyAgreed, "协商一致"},
		{types.DiscrepancyPending, "待确认"},
		{types.DiscrepancyRejected, "已驳回"},
		{types.DiscrepancyStatus("unknown"), "未知状态"},
	}

	for _, tt := range tests {
		result := FormatStatusText(tt.status)
		if !contains(result, tt.shouldContain) {
			t.Errorf("FormatStatusText(%s) = %s, should contain %s", tt.status, result, tt.shouldContain)
		}
	}
}

func TestFormatReportAsText(t *testing.T) {
	entries := []*types.DiscrepancyEntry{
		{
			SQLField:        types.NewSQLField("beds", "emr", "beds_alias", "int", 0),
			ExpectedCaliber: "床位",
			ActualCaliber:   "beds AS beds_alias",
			Description:     "测试条目",
			Status:          types.DiscrepancyAgreed,
		},
	}

	report := types.NewComparisonReport("科室A", "病种B", entries, "测试摘要")
	config := SignoffConfig{
		HospitalName: "测试医院",
		Department:   "测试部门",
		ReportTitle:  "测试标题",
		Signatories:  []string{"测试员1", "测试员2"},
	}

	content := formatReportAsText(report, config)

	// Verify key sections are present
	if !contains(content, "测试医院") {
		t.Error("Report missing hospital name")
	}
	if !contains(content, "科室A") {
		t.Error("Report missing department code")
	}
	if !contains(content, "病种B") {
		t.Error("Report missing disease code")
	}
	if !contains(content, "beds") {
		t.Error("Report missing field name")
	}
	if !contains(content, "协商一致") {
		t.Error("Report missing agreed status")
	}
	if !contains(content, "会签栏") {
		t.Error("Report missing signoff section")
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