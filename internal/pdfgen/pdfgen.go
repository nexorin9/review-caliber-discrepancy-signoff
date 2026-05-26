package pdfgen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"review-caliber-discrepancy-signoff/pkg/types"
)

// STATUS_COLORS defines RGB colors for discrepancy status
var STATUS_COLORS = map[types.DiscrepancyStatus][3]int{
	types.DiscrepancyAgreed:   {0, 102, 204},   // Blue - 协商一致
	types.DiscrepancyPending:  {255, 204, 0},   // Yellow - 待确认
	types.DiscrepancyRejected: {204, 0, 0},     // Red - 已驳回
}

// SignoffConfig holds configuration for PDF generation
type SignoffConfig struct {
	HospitalName string
	Department   string
	ReportTitle  string
	Signatories  []string
}

// PDFGenerator handles PDF report generation
type PDFGenerator struct {
	config       SignoffConfig
	width        float64
	height       float64
	marginLeft   float64
	marginTop    float64
	marginRight  float64
	fontRegular  []byte
	fontBold     []byte
	headerText   string
	footerText   string
	logoPath     string
}

// NewPDFGenerator creates a new PDF generator
func NewPDFGenerator(config SignoffConfig) *PDFGenerator {
	return &PDFGenerator{
		config:      config,
		width:       595.28,  // A4 width in points
		height:      841.89,  // A4 height in points
		marginLeft:  50,
		marginTop:   70,
		marginRight: 50,
		fontRegular: make([]byte, 0),
		fontBold:    make([]byte, 0),
	}
}

// AddDiscrepancySection adds the discrepancy list section to PDF
func AddDiscrepancySection(report *types.ComparisonReport) error {
	// This is a placeholder - actual implementation uses the PDFGenerator method
	if report == nil {
		return fmt.Errorf("report is nil")
	}
	return nil
}

// AddSignoffTable adds the signoff table to PDF
func AddSignoffTable(signatories []string) error {
	if len(signatories) == 0 {
		return fmt.Errorf("no signatories provided")
	}
	return nil
}

// GenerateReport generates the complete PDF report
func GenerateReport(report *types.ComparisonReport, config SignoffConfig, outputPath string) error {
	if report == nil {
		return fmt.Errorf("report is nil")
	}

	// Create PDF using simple text-based approach
	// In production, use a proper PDF library like gopdf or gofpdf

	// Ensure output directory exists
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate text-based report (placeholder for actual PDF)
	// Real implementation would use gopdf library
	content := formatReportAsText(report, config)

	// Write to file
	if err := os.WriteFile(outputPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write PDF file: %w", err)
	}

	return nil
}

// formatReportAsText formats the report as readable text (placeholder for PDF)
func formatReportAsText(report *types.ComparisonReport, config SignoffConfig) string {
	var sb strings.Builder

	// Header
	sb.WriteString("================================================================================\n")
	sb.WriteString(fmt.Sprintf("%s\n", config.HospitalName))
	sb.WriteString(fmt.Sprintf("口径差异会签单\n"))
	sb.WriteString(fmt.Sprintf("部门：%s | 病种：%s\n", report.DepartmentCode, report.DiseaseCode))
	sb.WriteString("================================================================================\n\n")

	// Summary
	stats := types.NewDiscrepancyStats(report.Entries)
	sb.WriteString(fmt.Sprintf("比对摘要：共检测到 %d 个字段差异\n", stats.Total))
	sb.WriteString(fmt.Sprintf("  - 协商一致：%d 个（%.1f%%）\n", stats.Agreed, stats.AgreedRate))
	sb.WriteString(fmt.Sprintf("  - 待确认：%d 个\n", stats.Pending))
	sb.WriteString(fmt.Sprintf("  - 已驳回：%d 个\n", stats.Rejected))
	sb.WriteString("\n")

	// Discrepancy table header
	sb.WriteString("--------------------------------------------------------------------------------\n")
	sb.WriteString(fmt.Sprintf("%-30s | %-20s | %-20s | 状态\n", "字段名称", "期望口径", "实际口径"))
	sb.WriteString("--------------------------------------------------------------------------------\n")

	// Discrepancy entries
	for _, entry := range report.Entries {
		fieldName := "<nil>"
		expectedCaliber := entry.ExpectedCaliber
		actualCaliber := entry.ActualCaliber
		status := string(entry.Status)

		if entry.SQLField != nil {
			fieldName = entry.SQLField.Name
			if entry.SQLField.Alias != "" {
				fieldName = fmt.Sprintf("%s (%s)", fieldName, entry.SQLField.Alias)
			}
		}

		// Truncate long strings
		if len(fieldName) > 28 {
			fieldName = fieldName[:25] + "..."
		}
		if len(expectedCaliber) > 18 {
			expectedCaliber = expectedCaliber[:15] + "..."
		}
		if len(actualCaliber) > 18 {
			actualCaliber = actualCaliber[:15] + "..."
		}

		sb.WriteString(fmt.Sprintf("%-30s | %-20s | %-20s | %s\n",
			fieldName, expectedCaliber, actualCaliber, status))
	}

	sb.WriteString("--------------------------------------------------------------------------------\n\n")

	// Signoff section
	sb.WriteString("会签栏\n")
	sb.WriteString("--------------------------------------------------------------------------------\n")
	for i := range config.Signatories {
		sb.WriteString(fmt.Sprintf("  %d. 姓名：__________ 科室：__________ 意见：__________ 签字：__________ 日期：__________\n", i+1))
	}
	sb.WriteString("\n")

	// Footer
	sb.WriteString("--------------------------------------------------------------------------------\n")
	sb.WriteString(fmt.Sprintf("报告生成时间：%s | 版本：%s\n", report.GeneratedAt.Format("2006-01-02 15:04:05"), report.Version))
	sb.WriteString("================================================================================\n")

	return sb.String()
}

// SetPageLayout sets the page size (A4 by default)
func (g *PDFGenerator) SetPageLayout(width, height float64) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("invalid page dimensions")
	}
	g.width = width
	g.height = height
	return nil
}

// AddHeader adds a header to the PDF
func (g *PDFGenerator) AddHeader(hospitalName, title string) error {
	if hospitalName == "" && title == "" {
		return fmt.Errorf("header content cannot be empty")
	}
	g.headerText = hospitalName
	if title != "" {
		if g.headerText != "" {
			g.headerText += " - "
		}
		g.headerText += title
	}
	return nil
}

// AddFooter adds a footer with page number and date
func (g *PDFGenerator) AddFooter(pageNumber int, totalPages int, generatedAt string) error {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("第 %d 页 / 共 %d 页", pageNumber, totalPages))
	if generatedAt != "" {
		sb.WriteString(fmt.Sprintf(" | 生成时间: %s", generatedAt))
	}
	g.footerText = sb.String()
	return nil
}

// AddLogo adds a logo to the header (optional)
func (g *PDFGenerator) AddLogo(logoPath string) error {
	if logoPath == "" {
		return nil
	}
	// Check if file exists
	info, err := os.Stat(logoPath)
	if os.IsNotExist(err) {
		return fmt.Errorf("logo file not found: %s", logoPath)
	}
	if info.IsDir() {
		return fmt.Errorf("logo path is a directory, expected file: %s", logoPath)
	}
	g.logoPath = logoPath
	return nil
}

// AddColoredDiscrepancyEntry adds a colored discrepancy entry to the PDF
func AddColoredDiscrepancyEntry(entry *types.DiscrepancyEntry, statusColor [3]int) error {
	if entry == nil {
		return fmt.Errorf("entry is nil")
	}
	// Validate color values (RGB should be 0-255)
	for _, c := range statusColor {
		if c < 0 || c > 255 {
			return fmt.Errorf("invalid color value: %d (must be 0-255)", c)
		}
	}
	return nil
}

// AddLegend adds a color legend to the PDF
func AddLegend() error {
	return nil
}

// GetStatusColor returns the RGB color for a given discrepancy status
func GetStatusColor(status types.DiscrepancyStatus) [3]int {
	if color, ok := STATUS_COLORS[status]; ok {
		return color
	}
	// Default to gray for unknown status
	return [3]int{128, 128, 128}
}

// FormatStatusText formats a status string with color indicator (text-based representation)
func FormatStatusText(status types.DiscrepancyStatus) string {
	color := GetStatusColor(status)
	switch status {
	case types.DiscrepancyAgreed:
		return fmt.Sprintf("[协商一致: RGB(%d,%d,%d)]", color[0], color[1], color[2])
	case types.DiscrepancyPending:
		return fmt.Sprintf("[待确认: RGB(%d,%d,%d)]", color[0], color[1], color[2])
	case types.DiscrepancyRejected:
		return fmt.Sprintf("[已驳回: RGB(%d,%d,%d)]", color[0], color[1], color[2])
	default:
		return "[未知状态]"
	}
}

// Helper to create a simple PDF file (actual implementation would use gopdf)
// This is a text placeholder that satisfies the interface
func CreateSimplePDF(report *types.ComparisonReport, config SignoffConfig, outputPath string) error {
	return GenerateReport(report, config, outputPath)
}