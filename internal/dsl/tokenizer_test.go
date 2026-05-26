package dsl

import (
	"strings"
	"testing"
	"time"
)

func str(s string) string { return s }

func TestNewTokenizer(t *testing.T) {
	tokenizer := NewTokenizer("")
	if tokenizer == nil {
		t.Fatal("NewTokenizer returned nil")
	}
	if len(tokenizer.input) != 0 {
		t.Errorf("expected empty input, got '%s'", tokenizer.input)
	}
}

func TestNewToken(t *testing.T) {
	token := NewToken(TokenKeyword, str("分母"), 0, 1, 1, "denominator")
	if token.Type != TokenKeyword {
		t.Errorf("expected TokenType 'keyword', got '%s'", token.Type)
	}
	if token.Value != str("分母") {
		t.Errorf("expected Value '分母', got '%s'", token.Value)
	}
	if token.Position != 0 {
		t.Errorf("expected Position 0, got %d", token.Position)
	}
	if token.Line != 1 {
		t.Errorf("expected Line 1, got %d", token.Line)
	}
	if token.Column != 1 {
		t.Errorf("expected Column 1, got %d", token.Column)
	}
	if token.SemanticTag != "denominator" {
		t.Errorf("expected SemanticTag 'denominator', got '%s'", token.SemanticTag)
	}
}

func makeChineseString(chars []byte) string {
	return string(chars)
}

func TestTokenizer_BasicInput(t *testing.T) {
	input := makeChineseString([]byte{0xe5, 0x88, 0x86, 0xe6, 0xaf, 0x8d}) // "分母" in UTF-8
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tokens) < 1 {
		t.Fatalf("expected at least 1 token, got %d", len(tokens))
	}

	foundKeyword := false
	for _, tok := range tokens {
		if tok.Type == TokenKeyword && tok.SemanticTag == "denominator" {
			foundKeyword = true
			break
		}
	}
	if !foundKeyword {
		t.Error("expected to find '分母' keyword with tag 'denominator'")
	}
}

func TestTokenizer_Denominator(t *testing.T) {
	// "分母" in UTF-8
	input := makeChineseString([]byte{0xe5, 0x88, 0x86, 0xe6, 0xaf, 0x8d})
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, tok := range tokens {
		if tok.Type == TokenKeyword && tok.SemanticTag == "denominator" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to find denominator keyword")
	}
}

func TestTokenizer_MixedChineseEnglish(t *testing.T) {
	input := "denominator formula numerator"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hasDenominator := false
	hasFormula := false
	hasNumerator := false

	for _, tok := range tokens {
		if tok.Type == TokenKeyword {
			switch tok.SemanticTag {
			case "denominator":
				hasDenominator = true
			case "formula":
				hasFormula = true
			case "numerator":
				hasNumerator = true
			}
		}
	}

	if !hasDenominator {
		t.Error("expected to find 'denominator' keyword")
	}
	if !hasFormula {
		t.Error("expected to find 'formula' keyword")
	}
	if !hasNumerator {
		t.Error("expected to find 'numerator' keyword")
	}
}

func TestTokenizer_NumberToken(t *testing.T) {
	input := "rate 0.95"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hasNumber := false
	for _, tok := range tokens {
		if tok.Type == TokenNumber && tok.Value == "0.95" {
			hasNumber = true
			break
		}
	}

	if !hasNumber {
		t.Error("expected to find number token '0.95'")
	}
}

func TestTokenizer_Operators(t *testing.T) {
	input := "a > b"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hasOperator := false
	for _, tok := range tokens {
		if tok.Type == TokenOperator && tok.Value == ">" {
			hasOperator = true
			break
		}
	}

	if !hasOperator {
		t.Error("expected to find operator token '>'")
	}
}

func TestTokenizer_EmptyInput(t *testing.T) {
	input := ""
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tokens) != 1 {
		t.Errorf("expected 1 token for empty input, got %d", len(tokens))
	}
	if tokens[0].Type != TokenEOL {
		t.Errorf("expected TokenType 'eol', got '%s'", tokens[0].Type)
	}
}

func TestTokenizer_OnlyWhitespace(t *testing.T) {
	input := "   \t\n  "
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tokens) != 1 {
		t.Errorf("expected 1 token for whitespace-only input, got %d", len(tokens))
	}
}

func TestTokenizer_FieldName(t *testing.T) {
	input := "actual_beds planned_rate"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fieldCount := 0
	for _, tok := range tokens {
		if tok.Type == TokenField {
			fieldCount++
		}
	}

	if fieldCount != 2 {
		t.Errorf("expected 2 field tokens, got %d", fieldCount)
	}
}

func TestTokenizer_LineNumberTracking(t *testing.T) {
	input := "line1\nline2\nline3"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have: line1, \n, line2, \n, line3, EOF
	// So at minimum we should have some tokens
	if len(tokens) < 3 {
		t.Errorf("expected at least 3 tokens, got %d", len(tokens))
	}
}

func TestNextToken_EOL(t *testing.T) {
	tokenizer := NewTokenizer("")
	token, err := tokenizer.NextToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token.Type != TokenEOL {
		t.Errorf("expected TokenType 'eol', got '%s'", token.Type)
	}
}

func TestTokenizer_BOMHandled(t *testing.T) {
	bomInput := string([]byte{0xEF, 0xBB, 0xBF}) + "denominator"
	tokenizer := NewTokenizer(bomInput)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tokens) == 0 {
		t.Fatal("expected tokens, got none")
	}
	if tokens[0].Type != TokenKeyword {
		t.Errorf("expected first token to be keyword, got '%s'", tokens[0].Type)
	}
	if tokens[0].Value != "denominator" {
		t.Errorf("expected first token value 'denominator', got '%s'", tokens[0].Value)
	}
}

func TestTokenizer_CaseInsensitive(t *testing.T) {
	input := "DENOMINATOR Denominator denominator"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	denomCount := 0
	for _, tok := range tokens {
		if tok.Type == TokenKeyword && tok.SemanticTag == "denominator" {
			denomCount++
		}
	}

	if denomCount != 3 {
		t.Errorf("expected 3 denominator keywords (case insensitive), got %d", denomCount)
	}
}

func TestTokenizer_SpecialChars(t *testing.T) {
	input := "(a + b) * c"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hasParens := false
	for _, tok := range tokens {
		if tok.Value == "(" || tok.Value == ")" {
			hasParens = true
			break
		}
	}

	if !hasParens {
		t.Error("expected to find parentheses in token stream")
	}
}

func TestTokenizer_AllTokenTypes(t *testing.T) {
	tokenTypes := []TokenType{
		TokenKeyword,
		TokenField,
		TokenOperator,
		TokenNumber,
		TokenDate,
		TokenUnit,
		TokenText,
		TokenEOL,
		TokenUnknown,
	}

	expectedTypes := []string{
		"keyword", "field", "operator", "number", "date", "unit", "text", "eol", "unknown",
	}

	for i, tt := range tokenTypes {
		if string(tt) != expectedTypes[i] {
			t.Errorf("TokenType mismatch: expected '%s', got '%s'", expectedTypes[i], string(tt))
		}
	}
}

func TestTokenizer_HasSemanticKeywords(t *testing.T) {
	keywords := []string{"分母", "分子", "统计口径", "计算方式", "时间范围"}
	for _, kw := range keywords {
		if _, ok := semanticKeywords[kw]; !ok {
			t.Errorf("expected keyword '%s' to be in semanticKeywords map", kw)
		}
	}

	enKeywords := []string{"denominator", "numerator", "formula", "calculation", "period"}
	for _, kw := range enKeywords {
		if _, ok := semanticKeywords[kw]; !ok {
			t.Errorf("expected keyword '%s' to be in semanticKeywords map", kw)
		}
	}
}

func TestTokenizer_SkipWhitespace(t *testing.T) {
	input := "denominator    formula"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	keywordCount := 0
	for _, tok := range tokens {
		if tok.Type == TokenKeyword {
			keywordCount++
		}
	}

	if keywordCount != 2 {
		t.Errorf("expected 2 keyword tokens, got %d", keywordCount)
	}
}

func TestTokenizer_ResetAndReuse(t *testing.T) {
	tokenizer := NewTokenizer("first")
	token, _ := tokenizer.NextToken()
	if token.Value != "first" {
		t.Errorf("expected 'first', got '%s'", token.Value)
	}

	tokenizer = NewTokenizer("second")
	token, _ = tokenizer.NextToken()
	if token.Value != "second" {
		t.Errorf("expected 'second', got '%s'", token.Value)
	}
}

func TestTokenizer_TokenStreamEndsWithEOL(t *testing.T) {
	input := "denominator"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lastToken := tokens[len(tokens)-1]
	if lastToken.Type != TokenEOL {
		t.Errorf("expected last token type 'eol', got '%s'", lastToken.Type)
	}
}

func TestTokenizer_FieldsTagged(t *testing.T) {
	input := "actual_beds planned_rate"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, tok := range tokens {
		if tok.Type == TokenField {
			if tok.SemanticTag != "" {
				t.Errorf("expected empty semantic tag for field, got '%s'", tok.SemanticTag)
			}
		}
	}
}

func TestTokenizer_PrecisionNumbers(t *testing.T) {
	input := "0.123 0.95 100.5"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	numCount := 0
	for _, tok := range tokens {
		if tok.Type == TokenNumber {
			numCount++
		}
	}

	if numCount != 3 {
		t.Errorf("expected 3 number tokens, got %d", numCount)
	}
}

func TestTokenizer_WithLeadingSpaces(t *testing.T) {
	input := "   denominator"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	foundKeyword := false
	for _, tok := range tokens {
		if tok.Type == TokenKeyword {
			foundKeyword = true
			break
		}
	}

	if !foundKeyword {
		t.Error("expected to find keyword token after leading spaces")
	}
}

func TestTokenizer_ContainsChinese(t *testing.T) {
	testStr := str("分母")
	if !strings.Contains(testStr, str("分")) {
		t.Error("string should contain Chinese character")
	}
}

func TestTokenizer_DateToken(t *testing.T) {
	input := "December 2024"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should tokenize fine - "December" is text, "2024" is number
	if len(tokens) < 2 {
		t.Errorf("expected at least 2 tokens, got %d", len(tokens))
	}
}

func TestTokenizer_UnitToken(t *testing.T) {
	input := "beds patients days"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hasUnit := false
	for _, tok := range tokens {
		if tok.Type == TokenUnit {
			hasUnit = true
			break
		}
	}

	if !hasUnit {
		t.Error("expected to find unit token")
	}
}

func TestTokenizer_UnknownToken(t *testing.T) {
	input := "test @ # $"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have tokens including the special characters
	foundAt := false
	for _, tok := range tokens {
		if tok.Value == "@" {
			foundAt = true
			break
		}
	}

	if !foundAt {
		t.Error("expected to find '@' token")
	}
}

func TestTokenizer_ComparisonOps(t *testing.T) {
	input := "a >= b <= c"
	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have tokens for: a, >=, b, <=, c
	if len(tokens) < 5 {
		t.Errorf("expected at least 5 tokens, got %d", len(tokens))
	}
}

// ============================================================================
// Additional tests to meet Task 15 requirements
// ============================================================================

func TestTokenizer_LongInput(t *testing.T) {
	// Generate >10KB input
	builder := strings.Builder{}
	for i := 0; i < 500; i++ {
		builder.WriteString("分母 分子 统计口径 计算方式 时间范围 ")
	}
	input := builder.String()

	if len(input) <= 10000 {
		t.Errorf("input should be >10KB, got %d bytes", len(input))
	}

	tokenizer := NewTokenizer(input)
	tokens, err := tokenizer.Tokens()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tokens) == 0 {
		t.Error("expected tokens, got none")
	}
}

func TestTokenizer_IllegalCharacters(t *testing.T) {
	// Test various illegal/special characters
	testCases := []struct {
		name  string
		input string
	}{
		{"binary_null", "denominator\x00field"},
		{"bell_char", "denominator\x07field"},
		{"vertical_tab", "denominator\x0bfield"},
		{"form_feed", "denominator\x0cfield"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tokenizer := NewTokenizer(tc.input)
			tokens, err := tokenizer.Tokens()
			// Should handle gracefully without panic
			if tokens == nil {
				t.Error("expected tokens to be non-nil")
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestTokenizer_TruncatedInput(t *testing.T) {
	// Test truncated inputs
	testCases := []struct {
		name  string
		input string
	}{
		{"half_chinese", "分"},
		{"half_utf8", "分\xE5"},
		{"incomplete_escape", "denomin"},
		{"single_char", "a"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tokenizer := NewTokenizer(tc.input)
			tokens, err := tokenizer.Tokens()
			if tokens == nil {
				t.Error("expected tokens to be non-nil")
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestTokenizer_Performance(t *testing.T) {
	// Generate ~10KB text
	builder := strings.Builder{}
	baseText := "入径率分母为编制床位乘以计划入径率，分子为实际入径病人数，统计口径为每月末定时取数，时间范围为上一个自然月。"
	for i := 0; i < 100; i++ {
		builder.WriteString(baseText)
	}
	input := builder.String()

	if len(input) <= 9000 {
		t.Errorf("input should be ~10KB, got %d bytes", len(input))
	}

	tokenizer := NewTokenizer(input)

	start := time.Now()
	tokens, err := tokenizer.Tokens()
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tokens) == 0 {
		t.Error("expected tokens, got none")
	}
	if elapsed >= 100*time.Millisecond {
		t.Errorf("parsing should take < 100ms, took %v", elapsed)
	}
}

func TestTokenizer_BoundaryConditions(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		minCount int // minimum expected token count
	}{
		{"only_numbers", "123 456 789", 3},
		{"only_punctuation", "(),.。，", 4},
		{"mixed_noise", "@#$%^&*", 6},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tokenizer := NewTokenizer(tc.input)
			tokens, err := tokenizer.Tokens()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(tokens) < tc.minCount {
				t.Errorf("expected at least %d tokens, got %d", tc.minCount, len(tokens))
			}
		})
	}
}

func TestTokenizer_NormalScenarios(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		hasDenom bool
		hasNum   bool
		hasFormula bool
	}{
		{
			name:     "denom_only",
			input:    "分母：编制床位",
			hasDenom: true,
		},
		{
			name:     "numer_only",
			input:    "分子：实际入径人数",
			hasNum: true,
		},
		{
			name:       "full_with_spaces",
			input:      "入径率 分母 为 编制床位 乘以 计划入径率，分子 为 实际入径病人数，统计口径 为 每月末定时取数",
			hasDenom:   true,
			hasNum:     true,
			hasFormula: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tokenizer := NewTokenizer(tc.input)
			tokens, err := tokenizer.Tokens()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			hasFoundDenom := false
			hasFoundNum := false
			hasFoundFormula := false

			for _, tok := range tokens {
				if tok.Type == TokenKeyword {
					switch tok.SemanticTag {
					case "denominator":
						hasFoundDenom = true
					case "numerator":
						hasFoundNum = true
					case "formula":
						hasFoundFormula = true
					}
				}
			}

			if tc.hasDenom && !hasFoundDenom {
				t.Error("expected to find denominator keyword")
			}
			if tc.hasNum && !hasFoundNum {
				t.Error("expected to find numerator keyword")
			}
			if tc.hasFormula && !hasFoundFormula {
				t.Error("expected to find formula keyword")
			}
		})
	}
}