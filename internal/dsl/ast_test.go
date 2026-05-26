package dsl

import (
	"testing"
)

func TestNewASTNode(t *testing.T) {
	token := NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator")
	node := NewASTNode(NodeDenominator, token, nil, nil)

	if node.Type != NodeDenominator {
		t.Errorf("expected type %s, got %s", NodeDenominator, node.Type)
	}
	if node.Token.Value != "分母" {
		t.Errorf("expected token value '分母', got '%s'", node.Token.Value)
	}
	if len(node.Children) != 0 {
		t.Errorf("expected no children, got %d", len(node.Children))
	}
}

func TestNewASTNodeWithChildren(t *testing.T) {
	token := NewToken(TokenKeyword, "分子", 0, 1, 1, "numerator")
	childToken := NewToken(TokenField, "actual_beds", 0, 1, 1, "")
	child := NewASTNode(NodeCondition, childToken, nil, nil)

	node := NewASTNode(NodeNumerator, token, []*ASTNode{child}, nil)

	if len(node.Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(node.Children))
	}
	if node.Children[0].Token.Value != "actual_beds" {
		t.Errorf("expected child token value 'actual_beds', got '%s'", node.Children[0].Token.Value)
	}
}

func TestASTNodeAttributes(t *testing.T) {
	token := NewToken(TokenKeyword, "科室", 0, 1, 1, "department")
	node := NewASTNode(NodeModifier, token, nil, nil)

	node.SetAttribute("dept_code", "D001")
	node.SetAttribute("name", "内科")

	if node.GetAttribute("dept_code") != "D001" {
		t.Errorf("expected attribute 'D001', got '%s'", node.GetAttribute("dept_code"))
	}
	if node.GetAttribute("name") != "内科" {
		t.Errorf("expected attribute '内科', got '%s'", node.GetAttribute("name"))
	}
}

func TestASTNodeGetAttributeOnNilMap(t *testing.T) {
	// Test GetAttribute when Attributes map is nil
	node := &ASTNode{
		Type: NodeRoot,
		Attributes: nil,
	}

	// Should return empty string, not panic
	result := node.GetAttribute("any_key")
	if result != "" {
		t.Errorf("expected empty string for nil Attributes map, got '%s'", result)
	}
}

func TestASTNodeSetAttributeOnNilMap(t *testing.T) {
	// Test SetAttribute when Attributes map is nil - should create map
	node := &ASTNode{
		Type: NodeRoot,
		Attributes: nil,
	}

	node.SetAttribute("test_key", "test_value")
	if node.Attributes == nil {
		t.Error("expected Attributes map to be created")
	}
	if node.GetAttribute("test_key") != "test_value" {
		t.Errorf("expected 'test_value', got '%s'", node.GetAttribute("test_key"))
	}
}

func TestNewCaliberAST(t *testing.T) {
	root := NewASTNode(NodeRoot, Token{}, nil, nil)
	ast := NewCaliberAST(root, "v1.0", "入径率分母为编制床位")

	if ast.Version != "v1.0" {
		t.Errorf("expected version 'v1.0', got '%s'", ast.Version)
	}
	if ast.SourceText != "入径率分母为编制床位" {
		t.Errorf("expected source text '入径率分母为编制床位', got '%s'", ast.SourceText)
	}
	if ast.Root == nil {
		t.Errorf("expected root node, got nil")
	}
}

func TestNewCaliberASTNilRoot(t *testing.T) {
	// Test CaliberAST with nil root - String() should handle it
	ast := &CaliberAST{
		Root: nil,
		Version: "v1.0",
	}
	result := ast.String()
	if result != "<empty CaliberAST>" {
		t.Errorf("expected '<empty CaliberAST>', got '%s'", result)
	}
}

func TestCaliberASTString(t *testing.T) {
	root := NewASTNode(NodeRoot, Token{}, nil, nil)
	ast := NewCaliberAST(root, "v1.0", "test source")

	result := ast.String()
	if result == "" {
		t.Error("expected non-empty string representation")
	}
}

func TestParseCaliberAST_EmptyTokens(t *testing.T) {
	_, err := ParseCaliberAST([]Token{})

	if err == nil {
		t.Error("expected error for empty tokens, got nil")
	}
}

func TestParseCaliberAST_OnlyEOLTokens(t *testing.T) {
	// All EOL tokens should result in empty AST
	tokens := []Token{
		NewToken(TokenEOL, "\\n", 0, 1, 1, ""),
		NewToken(TokenEOL, "\\n", 2, 2, 1, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should have root but no child nodes
	if ast == nil || ast.Root == nil {
		t.Error("expected AST with root node")
	}
}

func TestParseCaliberAST_IncompleteDenominator(t *testing.T) {
	// Only denominator keyword without field - should handle gracefully
	tokens := []Token{
		NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator"),
		NewToken(TokenEOL, "\\n", 3, 1, 4, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ast == nil {
		t.Error("expected AST to be created")
	}
}

func TestParseCaliberAST_AllNodeTypes(t *testing.T) {
	// Test that all node types can be parsed
	tokens := []Token{
		NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator"),
		NewToken(TokenField, "床位", 3, 1, 4, ""),
		NewToken(TokenEOL, "\\n", 5, 1, 6, ""),
		NewToken(TokenKeyword, "分子", 6, 2, 1, "numerator"),
		NewToken(TokenField, "人数", 8, 2, 3, ""),
		NewToken(TokenEOL, "\\n", 10, 2, 5, ""),
		NewToken(TokenKeyword, "统计口径", 11, 3, 1, "formula"),
		NewToken(TokenField, "比例", 15, 3, 5, ""),
		NewToken(TokenEOL, "\\n", 17, 3, 7, ""),
		NewToken(TokenKeyword, "时间范围", 18, 4, 1, "period"),
		NewToken(TokenDate, "2024-01-01", 23, 4, 6, "date"),
		NewToken(TokenEOL, "\\n", 33, 4, 16, ""),
		NewToken(TokenKeyword, "科室", 34, 5, 1, "department"),
		NewToken(TokenField, "内科", 36, 5, 3, ""),
		NewToken(TokenEOL, "\\n", 38, 5, 5, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	denominators := ast.FindNodes(NodeDenominator)
	numerators := ast.FindNodes(NodeNumerator)
	formulas := ast.FindNodes(NodeFormula)
	modifiers := ast.FindNodes(NodeModifier)

	if len(denominators) != 1 {
		t.Errorf("expected 1 denominator, got %d", len(denominators))
	}
	if len(numerators) != 1 {
		t.Errorf("expected 1 numerator, got %d", len(numerators))
	}
	if len(formulas) != 1 {
		t.Errorf("expected 1 formula, got %d", len(formulas))
	}
	if len(modifiers) < 1 {
		t.Errorf("expected at least 1 modifier, got %d", len(modifiers))
	}
}

func TestParseCaliberAST_MissingSemanticTag(t *testing.T) {
	// Keyword without semantic tag should be skipped
	tokens := []Token{
		NewToken(TokenKeyword, "未知词", 0, 1, 1, ""),
		NewToken(TokenField, "value", 4, 1, 5, ""),
		NewToken(TokenEOL, "\\n", 9, 1, 10, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should still create AST, just skip the unknown keyword
	if ast == nil {
		t.Error("expected AST to be created")
	}
}

func TestParseCaliberAST_BasicDenominator(t *testing.T) {
	tokens := []Token{
		NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator"),
		NewToken(TokenField, "编制床位", 3, 1, 4, ""),
		NewToken(TokenEOL, "\\n", 6, 1, 7, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ast.Root == nil {
		t.Fatal("expected root node, got nil")
	}

	denominators := ast.FindNodes(NodeDenominator)
	if len(denominators) != 1 {
		t.Errorf("expected 1 denominator node, got %d", len(denominators))
	}
}

func TestParseCaliberAST_DenominatorNumerator(t *testing.T) {
	tokens := []Token{
		NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator"),
		NewToken(TokenField, "编制床位", 3, 1, 4, ""),
		NewToken(TokenEOL, "\\n", 6, 1, 7, ""),
		NewToken(TokenKeyword, "分子", 7, 2, 1, "numerator"),
		NewToken(TokenField, "实际入径", 9, 2, 3, ""),
		NewToken(TokenEOL, "\\n", 13, 2, 7, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	denominators := ast.FindNodes(NodeDenominator)
	if len(denominators) != 1 {
		t.Errorf("expected 1 denominator node, got %d", len(denominators))
	}

	numerators := ast.FindNodes(NodeNumerator)
	if len(numerators) != 1 {
		t.Errorf("expected 1 numerator node, got %d", len(numerators))
	}
}

func TestParseCaliberAST_WithFormula(t *testing.T) {
	tokens := []Token{
		NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator"),
		NewToken(TokenField, "编制床位", 3, 1, 4, ""),
		NewToken(TokenEOL, "\\n", 6, 1, 7, ""),
		NewToken(TokenKeyword, "分子", 7, 2, 1, "numerator"),
		NewToken(TokenField, "实际入径", 9, 2, 3, ""),
		NewToken(TokenEOL, "\\n", 13, 2, 7, ""),
		NewToken(TokenKeyword, "统计口径", 14, 3, 1, "formula"),
		NewToken(TokenField, "入径率", 18, 3, 5, ""),
		NewToken(TokenOperator, "=", 19, 3, 6, ""),
		NewToken(TokenField, "分子", 21, 3, 8, ""),
		NewToken(TokenOperator, "/", 25, 3, 12, ""),
		NewToken(TokenField, "分母", 27, 3, 14, ""),
		NewToken(TokenOperator, "*", 29, 3, 16, ""),
		NewToken(TokenNumber, "100", 31, 3, 18, ""),
		NewToken(TokenEOL, "\\n", 34, 3, 21, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	formulas := ast.FindNodes(NodeFormula)
	if len(formulas) != 1 {
		t.Errorf("expected 1 formula node, got %d", len(formulas))
	}
}

func TestParseCaliberAST_WithPeriod(t *testing.T) {
	tokens := []Token{
		NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator"),
		NewToken(TokenField, "编制床位", 3, 1, 4, ""),
		NewToken(TokenEOL, "\\n", 6, 1, 7, ""),
		NewToken(TokenKeyword, "时间范围", 7, 2, 1, "period"),
		NewToken(TokenDate, "2025-01-01", 12, 2, 6, "date"),
		NewToken(TokenOperator, "-", 23, 2, 17, ""),
		NewToken(TokenDate, "2025-12-31", 25, 2, 19, "date"),
		NewToken(TokenEOL, "\\n", 35, 2, 29, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	modifiers := ast.FindNodes(NodeModifier)
	if len(modifiers) != 1 {
		t.Errorf("expected 1 modifier node, got %d", len(modifiers))
	}
}

func TestParseCaliberAST_ImplicitFields(t *testing.T) {
	tokens := []Token{
		NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator"),
		NewToken(TokenField, "actual_beds", 3, 1, 4, ""),
		NewToken(TokenNumber, "50", 14, 1, 15, ""),
		NewToken(TokenEOL, "\\n", 16, 1, 17, ""),
		NewToken(TokenKeyword, "分子", 17, 2, 1, "numerator"),
		NewToken(TokenField, "planned_rate", 20, 2, 4, ""),
		NewToken(TokenEOL, "\\n", 32, 2, 16, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have denominator and numerator
	denominators := ast.FindNodes(NodeDenominator)
	numerators := ast.FindNodes(NodeNumerator)

	if len(denominators) != 1 {
		t.Errorf("expected 1 denominator, got %d", len(denominators))
	}
	if len(numerators) != 1 {
		t.Errorf("expected 1 numerator, got %d", len(numerators))
	}
}

func TestParseCaliberAST_NestedConditions(t *testing.T) {
	tokens := []Token{
		NewToken(TokenKeyword, "分子", 0, 1, 1, "numerator"),
		NewToken(TokenField, "入径人数", 3, 1, 4, ""),
		NewToken(TokenEOL, "\\n", 6, 1, 7, ""),
		NewToken(TokenKeyword, "条件", 7, 2, 1, "condition"),
		NewToken(TokenField, "科室", 10, 2, 4, ""),
		NewToken(TokenOperator, "=", 12, 2, 6, ""),
		NewToken(TokenField, "内科", 14, 2, 8, ""),
		NewToken(TokenEOL, "\\n", 16, 2, 10, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	numerators := ast.FindNodes(NodeNumerator)
	if len(numerators) != 1 {
		t.Errorf("expected 1 numerator, got %d", len(numerators))
	}
}

func TestExtractSemanticTags(t *testing.T) {
	tokens := []Token{
		NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator"),
		NewToken(TokenField, "编制床位", 3, 1, 4, ""),
		NewToken(TokenEOL, "\\n", 6, 1, 7, ""),
		NewToken(TokenKeyword, "分子", 7, 2, 1, "numerator"),
		NewToken(TokenField, "实际入径", 9, 2, 3, ""),
		NewToken(TokenEOL, "\\n", 13, 2, 7, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tags := ExtractSemanticTags(ast)

	if len(tags["denominator"]) == 0 {
		t.Error("expected denominator tag in result")
	}
	if len(tags["numerator"]) == 0 {
		t.Error("expected numerator tag in result")
	}
}

func TestExtractSemanticTags_EmptyAST(t *testing.T) {
	tags := ExtractSemanticTags(nil)
	if len(tags) != 0 {
		t.Errorf("expected empty map for nil AST, got %d items", len(tags))
	}

	ast := NewCaliberAST(nil, "", "")
	tags = ExtractSemanticTags(ast)
	if len(tags) != 0 {
		t.Errorf("expected empty map for AST without root, got %d items", len(tags))
	}
}

func TestASTNodeString(t *testing.T) {
	token := NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator")
	node := NewASTNode(NodeDenominator, token, nil, nil)
	node.SetAttribute("count", "100")

	str := node.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
}

func TestCaliberASTStringWithChildren(t *testing.T) {
	root := NewASTNode(NodeRoot, Token{}, nil, nil)
	child := NewASTNode(NodeDenominator, NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator"), nil, nil)
	root.AddChild(child)

	ast := NewCaliberAST(root, "v1.0", "test source")

	str := ast.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
}

func TestFindNodes(t *testing.T) {
	tokens := []Token{
		NewToken(TokenKeyword, "分母", 0, 1, 1, "denominator"),
		NewToken(TokenField, "编制床位", 3, 1, 4, ""),
		NewToken(TokenEOL, "\\n", 6, 1, 7, ""),
		NewToken(TokenKeyword, "分子", 7, 2, 1, "numerator"),
		NewToken(TokenField, "实际入径", 9, 2, 3, ""),
		NewToken(TokenEOL, "\\n", 13, 2, 7, ""),
		NewToken(TokenKeyword, "统计口径", 14, 3, 1, "formula"),
		NewToken(TokenField, "入径率", 18, 3, 5, ""),
		NewToken(TokenEOL, "\\n", 22, 3, 9, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	denominators := ast.FindNodes(NodeDenominator)
	numerators := ast.FindNodes(NodeNumerator)
	formulas := ast.FindNodes(NodeFormula)

	if len(denominators) != 1 {
		t.Errorf("expected 1 denominator, got %d", len(denominators))
	}
	if len(numerators) != 1 {
		t.Errorf("expected 1 numerator, got %d", len(numerators))
	}
	if len(formulas) != 1 {
		t.Errorf("expected 1 formula, got %d", len(formulas))
	}

	// Condition nodes are the field children attached to denominator/numerator/formula
	others := ast.FindNodes(NodeCondition)
	if len(others) != 3 {
		t.Errorf("expected 3 condition nodes (field children), got %d", len(others))
	}
}

func TestParseCaliberAST_OnlyText(t *testing.T) {
	// Test with only text tokens (edge case)
	tokens := []Token{
		NewToken(TokenText, "这是一个文本", 0, 1, 1, ""),
		NewToken(TokenEOL, "\\n", 6, 1, 7, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should still produce a valid AST
	if ast.Root == nil {
		t.Error("expected root node")
	}
}

func TestParseCaliberAST_VersionTag(t *testing.T) {
	tokens := []Token{
		NewToken(TokenKeyword, "版本", 0, 1, 1, "version"),
		NewToken(TokenText, "v2.0", 3, 1, 4, ""),
		NewToken(TokenEOL, "\\n", 7, 1, 8, ""),
		NewToken(TokenKeyword, "分母", 8, 2, 1, "denominator"),
		NewToken(TokenField, "床位数", 11, 2, 4, ""),
		NewToken(TokenEOL, "\\n", 15, 2, 8, ""),
	}

	ast, err := ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// AST should be created even with version tag
	denominators := ast.FindNodes(NodeDenominator)
	if len(denominators) != 1 {
		t.Errorf("expected 1 denominator, got %d", len(denominators))
	}
}

// Fuzz test for AST parsing - verify no panic
func TestParseCaliberAST_Fuzz(t *testing.T) {
	testCases := [][]Token{
		{},
		{NewToken(TokenEOL, "", 0, 1, 1, "")},
		{NewToken(TokenUnknown, "", 0, 1, 1, "")},
		{NewToken(TokenKeyword, "test", 0, 1, 1, "")},
	}

	for i, tokens := range testCases {
		_, err := ParseCaliberAST(tokens)
		// Should not panic, may return error
		if err != nil && tokens == nil {
			t.Errorf("case %d: unexpected error: %v", i, err)
		}
	}
}