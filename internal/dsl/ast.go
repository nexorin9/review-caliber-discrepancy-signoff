package dsl

import (
	"fmt"
	"strings"
)

// NodeType represents the type of an AST node in the caliber definition
type NodeType string

const (
	NodeRoot        NodeType = "root"        // Root node
	NodeDenominator NodeType = "denominator" // Denominator expression
	NodeNumerator   NodeType = "numerator"   // Numerator expression
	NodeFormula    NodeType = "formula"     // Formula/calculation definition
	NodeCondition  NodeType = "condition"  // Condition or filter
	NodeModifier   NodeType = "modifier"   // Modifier (time range, department, etc.)
)

// ASTNode represents a node in the Caliber AST
type ASTNode struct {
	Type       NodeType              `json:"type"`        // Node type
	Token      Token                 `json:"token"`        // Associated token
	Children   []*ASTNode            `json:"children"`    // Child nodes
	Attributes map[string]string     `json:"attributes"`  // Additional attributes
}

// CaliberAST represents a parsed caliber definition AST
type CaliberAST struct {
	Root       *ASTNode `json:"root"`        // Root node
	Version    string   `json:"version"`     // Version identifier
	SourceText string   `json:"source_text"` // Original source text
}

// NewASTNode creates a new AST node
func NewASTNode(nodeType NodeType, token Token, children []*ASTNode, attributes map[string]string) *ASTNode {
	if attributes == nil {
		attributes = make(map[string]string)
	}
	return &ASTNode{
		Type:       nodeType,
		Token:      token,
		Children:   children,
		Attributes: attributes,
	}
}

// AddChild adds a child node
func (n *ASTNode) AddChild(child *ASTNode) {
	n.Children = append(n.Children, child)
}

// SetAttribute sets an attribute
func (n *ASTNode) SetAttribute(key, value string) {
	if n.Attributes == nil {
		n.Attributes = make(map[string]string)
	}
	n.Attributes[key] = value
}

// GetAttribute gets an attribute value
func (n *ASTNode) GetAttribute(key string) string {
	if n.Attributes == nil {
		return ""
	}
	return n.Attributes[key]
}

// String returns a human-readable representation of the AST
func (n *ASTNode) String() string {
	return n.stringWithIndent(0)
}

func (n *ASTNode) stringWithIndent(indent int) string {
	prefix := strings.Repeat("  ", indent)
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%s[%s]", prefix, n.Type))

	// Add token value if present
	if n.Token.Value != "" {
		b.WriteString(fmt.Sprintf(" \"%s\"", n.Token.Value))
	}

	// Add semantic tag if present
	if n.Token.SemanticTag != "" {
		b.WriteString(fmt.Sprintf(" <%s>", n.Token.SemanticTag))
	}

	// Add attributes
	if len(n.Attributes) > 0 {
		b.WriteString(" {")
		for k, v := range n.Attributes {
			b.WriteString(fmt.Sprintf(" %s=%s", k, v))
		}
		b.WriteString(" }")
	}

	b.WriteString("\n")

	// Add children
	for _, child := range n.Children {
		b.WriteString(child.stringWithIndent(indent + 1))
	}

	return b.String()
}

// NewCaliberAST creates a new CaliberAST
func NewCaliberAST(root *ASTNode, version, sourceText string) *CaliberAST {
	return &CaliberAST{
		Root:       root,
		Version:    version,
		SourceText: sourceText,
	}
}

// String returns a human-readable representation of the Caliber AST
func (a *CaliberAST) String() string {
	if a.Root == nil {
		return "<empty CaliberAST>"
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("CaliberAST (version=%s)\n", a.Version))
	b.WriteString(a.Root.String())
	return b.String()
}

// ParseCaliberAST parses a token sequence into a Caliber AST
func ParseCaliberAST(tokens []Token) (*CaliberAST, error) {
	if len(tokens) == 0 {
		return nil, fmt.Errorf("empty token sequence")
	}

	// Create root node
	root := NewASTNode(NodeRoot, Token{Type: TokenKeyword, Value: "root"}, nil, nil)

	// Build AST by processing tokens
	i := 0
	for i < len(tokens) {
		token := tokens[i]

		// Skip EOF and unknown tokens
		if token.Type == TokenEOL || token.Type == TokenUnknown {
			i++
			continue
		}

		// Process semantic keywords
		if token.Type == TokenKeyword {
			switch token.SemanticTag {
			case "denominator":
				node, consumed, err := parseDenominator(tokens[i:])
				if err != nil {
					return nil, fmt.Errorf("failed to parse denominator: %w", err)
				}
				root.AddChild(node)
				i += consumed

			case "numerator":
				node, consumed, err := parseNumerator(tokens[i:])
				if err != nil {
					return nil, fmt.Errorf("failed to parse numerator: %w", err)
				}
				root.AddChild(node)
				i += consumed

			case "formula", "calculation":
				node, consumed, err := parseFormula(tokens[i:])
				if err != nil {
					return nil, fmt.Errorf("failed to parse formula: %w", err)
				}
				root.AddChild(node)
				i += consumed

			case "period", "department", "disease", "condition", "filter":
				node, consumed, err := parseModifier(tokens[i:])
				if err != nil {
					return nil, fmt.Errorf("failed to parse modifier: %w", err)
				}
				root.AddChild(node)
				i += consumed

			default:
				// Generic keyword node
				genericNode := NewASTNode(NodeRoot, token, nil, nil)
				genericNode.SetAttribute("tag", token.SemanticTag)
				root.AddChild(genericNode)
				i++
			}
		} else if token.Type == TokenField || token.Type == TokenText {
			// Standalone field or text node - attach to root as unnamed content
			textNode := NewASTNode(NodeCondition, token, nil, nil)
			textNode.SetAttribute("implicit", "true")
			root.AddChild(textNode)
			i++
		} else {
			i++
		}
	}

	ast := NewCaliberAST(root, "", "")
	return ast, nil
}

// parseDenominator parses a denominator section
func parseDenominator(tokens []Token) (*ASTNode, int, error) {
	if len(tokens) == 0 {
		return nil, 0, fmt.Errorf("empty tokens for denominator")
	}

	node := NewASTNode(NodeDenominator, tokens[0], nil, nil)

	// Collect following fields and numbers
	i := 1
	for i < len(tokens) {
		t := tokens[i]
		if t.Type == TokenEOL {
			i++
			break
		}
		if t.Type == TokenKeyword && t.SemanticTag != "" {
			// New section starting - stop
			break
		}
		if t.Type == TokenField || t.Type == TokenNumber || t.Type == TokenUnit {
			child := NewASTNode(NodeCondition, t, nil, nil)
			node.AddChild(child)
		}
		i++
	}

	return node, i, nil
}

// parseNumerator parses a numerator section
func parseNumerator(tokens []Token) (*ASTNode, int, error) {
	if len(tokens) == 0 {
		return nil, 0, fmt.Errorf("empty tokens for numerator")
	}

	node := NewASTNode(NodeNumerator, tokens[0], nil, nil)

	i := 1
	for i < len(tokens) {
		t := tokens[i]
		if t.Type == TokenEOL {
			i++
			break
		}
		if t.Type == TokenKeyword && t.SemanticTag != "" {
			break
		}
		if t.Type == TokenField || t.Type == TokenNumber || t.Type == TokenUnit {
			child := NewASTNode(NodeCondition, t, nil, nil)
			node.AddChild(child)
		}
		i++
	}

	return node, i, nil
}

// parseFormula parses a formula/calculation section
func parseFormula(tokens []Token) (*ASTNode, int, error) {
	if len(tokens) == 0 {
		return nil, 0, fmt.Errorf("empty tokens for formula")
	}

	node := NewASTNode(NodeFormula, tokens[0], nil, nil)

	i := 1
	for i < len(tokens) {
		t := tokens[i]
		if t.Type == TokenEOL {
			i++
			break
		}
		if t.Type == TokenKeyword && t.SemanticTag != "" {
			break
		}
		if t.Type == TokenField || t.Type == TokenNumber || t.Type == TokenOperator {
			child := NewASTNode(NodeCondition, t, nil, nil)
			node.AddChild(child)
		}
		i++
	}

	return node, i, nil
}

// parseModifier parses a modifier section (time range, department, etc.)
func parseModifier(tokens []Token) (*ASTNode, int, error) {
	if len(tokens) == 0 {
		return nil, 0, fmt.Errorf("empty tokens for modifier")
	}

	node := NewASTNode(NodeModifier, tokens[0], nil, nil)
	node.SetAttribute("tag", tokens[0].SemanticTag)

	i := 1
	for i < len(tokens) {
		t := tokens[i]
		if t.Type == TokenEOL {
			i++
			break
		}
		if t.Type == TokenKeyword && t.SemanticTag != "" {
			break
		}
		if t.Type == TokenField || t.Type == TokenNumber || t.Type == TokenDate || t.Type == TokenUnit {
			child := NewASTNode(NodeCondition, t, nil, nil)
			node.AddChild(child)
		}
		i++
	}

	return node, i, nil
}

// ExtractSemanticTags extracts a mapping from semantic tags to field names
func ExtractSemanticTags(ast *CaliberAST) map[string][]string {
	result := make(map[string][]string)
	if ast == nil || ast.Root == nil {
		return result
	}

	extractTagsRecursive(ast.Root, result, "")
	return result
}

func extractTagsRecursive(node *ASTNode, tags map[string][]string, parentTag string) {
	if node == nil {
		return
	}

	// Determine the tag for this node
	currentTag := parentTag
	if node.Token.SemanticTag != "" {
		currentTag = node.Token.SemanticTag
	} else if node.Type != NodeRoot {
		currentTag = string(node.Type)
	}

	// If this node has a meaningful value, record it
	if node.Token.Value != "" && currentTag != "" {
		switch node.Type {
		case NodeDenominator, NodeNumerator, NodeFormula, NodeModifier:
			tags[currentTag] = append(tags[currentTag], node.Token.Value)
		case NodeCondition:
			if node.GetAttribute("implicit") != "true" {
				tags[currentTag] = append(tags[currentTag], node.Token.Value)
			}
		}
	}

	// Recurse into children
	for _, child := range node.Children {
		extractTagsRecursive(child, tags, currentTag)
	}
}

// FindNodes returns all nodes of the given type
func (a *CaliberAST) FindNodes(nodeType NodeType) []*ASTNode {
	var result []*ASTNode
	if a.Root == nil {
		return result
	}
	findNodesRecursive(a.Root, nodeType, &result)
	return result
}

func findNodesRecursive(node *ASTNode, targetType NodeType, result *[]*ASTNode) {
	if node == nil {
		return
	}
	if node.Type == targetType {
		*result = append(*result, node)
	}
	for _, child := range node.Children {
		findNodesRecursive(child, targetType, result)
	}
}