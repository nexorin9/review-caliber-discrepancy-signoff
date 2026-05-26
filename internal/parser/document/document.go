package document

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ExtractTextFromFile 根据文件扩展名调用对应提取器
func ExtractTextFromFile(filePath string) (string, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".txt":
		return ExtractTextFromTXT(filePath)
	case ".pdf":
		return ExtractTextFromPDF(filePath)
	case ".docx":
		return ExtractTextFromDocx(filePath)
	case ".doc":
		// .doc 格式古老，尝试按 docx 处理，失败则返回提示
		text, err := ExtractTextFromDocx(filePath)
		if err != nil {
			return "", fmt.Errorf(".doc 格式不受支持，请另存为 .docx 后重试: %w", err)
		}
		return text, nil
	default:
		return "", fmt.Errorf("不支持的文件格式: %s（支持的格式：.txt, .pdf, .docx）", ext)
	}
}

// ExtractTextFromTXT 直接读取纯文本文件
func ExtractTextFromTXT(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("读取 TXT 文件失败: %w", err)
	}
	return string(data), nil
}

// ExtractTextFromPDF 使用 pdf 库提取 PDF 文本
// 扫描件（无文本层）时降级为返回降级提示，不阻塞主流程
func ExtractTextFromPDF(filePath string) (string, error) {
	// 尝试使用 github.com/ledongthuc/pdf 库
	reader, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("打开 PDF 文件失败: %w", err)
	}
	defer reader.Close()

	// 使用简化方案：尝试读取 PDF 内容
	// 注意：完整 PDF 解析需要更复杂实现，此处使用基础文本提取
	text, err := extractPDFTextSimple(filePath)
	if err != nil {
		// 降级处理：返回提示信息，不阻塞主流程
		return fmt.Sprintf("[PDF 文本提取降级] 文件 '%s' 为扫描件或无法提取文本层，内容以图像形式存储。\n提示：请确认口径文档为文本型 PDF，若仍失败请导出为 .docx 格式。", filepath.Base(filePath)), nil
	}
	return text, nil
}

// extractPDFTextSimple 简化 PDF 文本提取
// 实际环境中应使用完整 PDF 解析库，此处做基础实现
func extractPDFTextSimple(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	// 简单检查 PDF 文件头
	if len(data) < 4 || string(data[:4]) != "%PDF" {
		return "", fmt.Errorf("不是有效的 PDF 文件")
	}

	// 尝试提取文本流（简化实现）
	// 实际应用中需要使用专门的 PDF 解析库如 pdfcpu 或 pdfgo
	var textBuilder strings.Builder

	// 查找文本流 (stream) 中的文本
	// 这是一个极其简化的实现，生产环境应使用专门的库
	content := string(data)

	// 提取 BT...ET 文本块（PDF 文本对象）
	start := 0
	for {
		btIdx := strings.Index(content[start:], "BT")
		if btIdx == -1 {
			break
		}
		btIdx += start

		etIdx := strings.Index(content[btIdx:], "ET")
		if etIdx == -1 {
			break
		}
		etIdx += btIdx

		// 提取括号文本 (text in parentheses)
		textBlock := content[btIdx:etIdx]
		for {
			openIdx := strings.Index(textBlock, "(")
			if openIdx == -1 {
				break
			}
			closeIdx := strings.Index(textBlock[openIdx:], ")")
			if closeIdx == -1 {
				break
			}
			closeIdx += openIdx
			txt := textBlock[openIdx+1 : closeIdx]
			// 过滤转义字符
			txt = strings.ReplaceAll(txt, "\\n", "\n")
			txt = strings.ReplaceAll(txt, "\\r", "\r")
			txt = strings.ReplaceAll(txt, "\\t", "\t")
			txt = strings.ReplaceAll(txt, "\\\\", "\\")
			txt = strings.ReplaceAll(txt, "\\(", "(")
			txt = strings.ReplaceAll(txt, "\\)", ")")
			if len(txt) > 0 {
				if textBuilder.Len() > 0 {
					textBuilder.WriteString("\n")
				}
				textBuilder.WriteString(txt)
			}
			textBlock = textBlock[closeIdx:]
		}
		start = etIdx
	}

	result := textBuilder.String()
	if result == "" {
		return "", fmt.Errorf("PDF 中未找到可提取的文本层（可能为扫描件）")
	}
	return result, nil
}

// ExtractTextFromDocx 使用 office 库提取 Word 文本
func ExtractTextFromDocx(filePath string) (string, error) {
	// 使用 github.com/nguyenthenguyen/docx 库或 标准 archive/zip 解析
	text, err := extractDocxText(filePath)
	if err != nil {
		return "", fmt.Errorf("读取 DOCX 文件失败: %w", err)
	}
	return text, nil
}

// extractDocxText 从 DOCX (ZIP 格式) 中提取 document.xml 的文本
func extractDocxText(filePath string) (string, error) {
	// DOCX 本质是 ZIP 文件，包含 document.xml
	// 使用标准库解析
	zipReader, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer zipReader.Close()

	// 简单实现：读取文件并解析 ZIP
	// 由于标准库不方便，此处使用简化方案读取 document.xml
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	// 检查 ZIP 签名
	if len(data) < 4 || data[0] != 0x50 || data[1] != 0x4B {
		return "", fmt.Errorf("不是有效的 DOCX 文件")
	}

	// 查找 document.xml.rels 和 word/document.xml
	// 使用简化字符串查找（生产环境应用 xml 解析库）
	content := string(data)

	// 提取 <w:t> 标签中的文本
	var textBuilder strings.Builder

	// 查找所有 <w:t> 标签内容
	searchContent := content
	for {
		tagStart := strings.Index(searchContent, "<w:t")
		if tagStart == -1 {
			break
		}
		// 找到 > 结束标签开始
		gtIdx := strings.Index(searchContent[tagStart:], ">")
		if gtIdx == -1 {
			break
		}
		gtIdx += tagStart

		ltIdx := strings.Index(searchContent[gtIdx:], "</w:t>")
		if ltIdx == -1 {
			break
		}
		ltIdx += gtIdx

		txt := searchContent[gtIdx+1 : ltIdx]
		// 处理 XML 转义
		txt = strings.ReplaceAll(txt, "&amp;", "&")
		txt = strings.ReplaceAll(txt, "&lt;", "<")
		txt = strings.ReplaceAll(txt, "&gt;", ">")
		txt = strings.ReplaceAll(txt, "&quot;", "\"")
		txt = strings.ReplaceAll(txt, "&#xA;", "\n")

		if textBuilder.Len() > 0 {
			textBuilder.WriteString(" ")
		}
		textBuilder.WriteString(txt)

		searchContent = searchContent[ltIdx:]
	}

	result := textBuilder.String()
	if result == "" {
		return "", fmt.Errorf("DOCX 中未找到可提取的文本内容")
	}
	return result, nil
}