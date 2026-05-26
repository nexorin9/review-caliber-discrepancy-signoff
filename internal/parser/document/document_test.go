package document

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractTextFromTXT(t *testing.T) {
	// 创建临时 TXT 文件
	tmpDir := t.TempDir()
	txtPath := filepath.Join(tmpDir, "test.txt")
	testContent := "入径率分母为编制床位乘以计划入径率\n分子为实际入径人数"
	err := os.WriteFile(txtPath, []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}

	text, err := ExtractTextFromTXT(txtPath)
	if err != nil {
		t.Fatalf("ExtractTextFromTXT 失败: %v", err)
	}
	if text != testContent {
		t.Errorf("期望内容 %q，实际 %q", testContent, text)
	}
}

func TestExtractTextFromTXT_FileNotFound(t *testing.T) {
	_, err := ExtractTextFromTXT("/nonexistent/file.txt")
	if err == nil {
		t.Error("期望返回错误，实际为 nil")
	}
}

func TestExtractTextFromFile_UnsupportedFormat(t *testing.T) {
	tmpDir := t.TempDir()
	// 创建不支持格式的文件
	 unsupportedPath := filepath.Join(tmpDir, "test.xlsx")
	err := os.WriteFile(unsupportedPath, []byte("dummy"), 0644)
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}

	_, err = ExtractTextFromFile(unsupportedPath)
	if err == nil {
		t.Error("期望返回错误，实际为 nil")
	}
	if !strings.Contains(err.Error(), "不支持的文件格式") {
		t.Errorf("错误信息不包含预期文本: %v", err)
	}
}

func TestExtractTextFromPDF_ScanFallback(t *testing.T) {
	// 创建一个无效 PDF（模拟扫描件）
	tmpDir := t.TempDir()
	pdfPath := filepath.Join(tmpDir, "scan.pdf")
	// PDF 头但无文本层
	pdfContent := `%PDF-1.4
1 0 obj
<< /Type /Catalog >>
endobj
trailer
<< /Root 1 0 R >>
%%EOF`
	err := os.WriteFile(pdfPath, []byte(pdfContent), 0644)
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}

	text, err := ExtractTextFromPDF(pdfPath)
	// 降级处理应返回提示而非错误
	if err != nil {
		t.Logf("PDF 提取返回错误（可接受）: %v", err)
	}
	if text == "" {
		t.Error("降级处理应返回提示文本，不应为空")
	}
}

func TestExtractTextFromPDF_FileNotFound(t *testing.T) {
	_, err := ExtractTextFromPDF("/nonexistent/file.pdf")
	if err == nil {
		t.Error("期望返回错误，实际为 nil")
	}
}

func TestExtractTextFromDocx_Basic(t *testing.T) {
	// 注意：完整 DOCX 测试需要有效的 .docx 文件
	// 此处测试错误处理
	_, err := ExtractTextFromDocx("/nonexistent/file.docx")
	if err == nil {
		t.Error("期望返回错误，实际为 nil")
	}
}

func TestExtractTextFromFile_TXT(t *testing.T) {
	tmpDir := t.TempDir()
	txtPath := filepath.Join(tmpDir, "caliber.txt")
	content := "分母：编制床位\n分子：实际入径"
	err := os.WriteFile(txtPath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}

	text, err := ExtractTextFromFile(txtPath)
	if err != nil {
		t.Fatalf("ExtractTextFromFile 失败: %v", err)
	}
	if text != content {
		t.Errorf("期望内容 %q，实际 %q", content, text)
	}
}

func TestExtractTextFromFile_DocFallback(t *testing.T) {
	// .doc 格式古老，测试降级逻辑
	tmpDir := t.TempDir()
	docPath := filepath.Join(tmpDir, "test.doc")
	// 写入无效内容
	err := os.WriteFile(docPath, []byte("not a doc file"), 0644)
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}

	_, err = ExtractTextFromFile(docPath)
	// 应返回格式不受支持的错误
	if err == nil {
		t.Error("期望返回错误，实际为 nil")
	}
}

func TestExtractPDFTextSimple_InvalidPDF(t *testing.T) {
	tmpDir := t.TempDir()
	invalidPath := filepath.Join(tmpDir, "invalid.pdf")
	err := os.WriteFile(invalidPath, []byte("not a pdf"), 0644)
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}

	_, err = extractPDFTextSimple(invalidPath)
	if err == nil {
		t.Error("期望返回错误，实际为 nil")
	}
}

func TestExtractDocxText_InvalidDocx(t *testing.T) {
	tmpDir := t.TempDir()
	invalidPath := filepath.Join(tmpDir, "invalid.docx")
	err := os.WriteFile(invalidPath, []byte("not a zip"), 0644)
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}

	_, err = extractDocxText(invalidPath)
	if err == nil {
		t.Error("期望返回错误，实际为 nil")
	}
}

// TestExtractTextFromPDF_WithRealPDF 使用真实 PDF 测试（需要库支持）
func TestExtractTextFromPDF_WithValidPDF(t *testing.T) {
	// 跳过测试如果无法验证真实 PDF
	t.Skip("需要有效的文本型 PDF 文件进行完整测试")
}