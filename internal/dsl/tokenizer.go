package dsl

import (
	"strings"
	"unicode"
)

// TokenType represents the type of a DSL token
type TokenType string

const (
	TokenKeyword   TokenType = "keyword"   // Semantic keyword (分母, 分子, etc.)
	TokenField    TokenType = "field"    // Field name
	TokenOperator TokenType = "operator"  // Operators (+, -, *, /, etc.)
	TokenNumber   TokenType = "number"    // Numeric value
	TokenDate     TokenType = "date"     // Date literal
	TokenUnit     TokenType = "unit"     // Unit (床位, 人次, etc.)
	TokenText     TokenType = "text"     // General text
	TokenEOL      TokenType = "eol"      // End of line
	TokenUnknown  TokenType = "unknown"  // Unknown token
)

// Token represents a token from the DSL tokenizer
type Token struct {
	Type        TokenType `json:"type"`         // Token type
	Value       string    `json:"value"`        // Token text value
	Position    int       `json:"position"`     // Character position in input
	Line        int       `json:"line"`         // Line number
	Column      int       `json:"column"`       // Column number
	SemanticTag string    `json:"semantic_tag"` // Semantic tag (denominator, numerator, etc.)
}

// NewToken creates a new Token
func NewToken(tokenType TokenType, value string, pos, line, col int, semanticTag string) Token {
	return Token{
		Type:        tokenType,
		Value:       value,
		Position:    pos,
		Line:        line,
		Column:      col,
		SemanticTag: semanticTag,
	}
}

// semanticKeywords maps Chinese and English keywords to their semantic tags
var semanticKeywords = map[string]string{
	// Chinese keywords
	"分母":        "denominator",
	"分子":        "numerator",
	"统计口径":     "formula",
	"计算方式":     "calculation",
	"时间范围":     "period",
	"入径率":       "metric",
	"床位":        "unit",
	"人次":        "unit",
	"天数":        "unit",
	"科室":        "department",
	"病种":        "disease",
	"编码":        "code",
	"日期":        "date",
	"版本":        "version",
	"定义":        "definition",
	"说明":        "description",
	"条件":        "condition",
	"筛选":        "filter",
	"包含":        "include",
	"排除":        "exclude",

	// English keywords
	"denominator":   "denominator",
	"numerator":     "numerator",
	"formula":       "formula",
	"calculation":   "calculation",
	"period":        "period",
	"metric":        "metric",
	"bed":           "unit",
	"patient":       "unit",
	"day":           "unit",
	"department":    "department",
	"disease":       "disease",
	"code":          "code",
	"date":          "date",
	"version":       "version",
	"definition":    "definition",
	"description":   "description",
	"condition":     "condition",
	"filter":        "filter",
	"include":       "include",
	"exclude":       "exclude",
}

// operators maps operator strings to their semantic meaning
var operators = map[rune]bool{
	'+': true,
	'-': true,
	'*': true,
	'/': true,
	'=': true,
	'<': true,
	'>': true,
	'≤': true,
	'≥': true,
	'!': true,
}

// units maps unit keywords to semantic tag
var units = map[string]bool{
	"床位":   true,
	"人次":   true,
	"天数":   true,
	"床":     true,
	"人":     true,
	"天":     true,
	"beds":   true,
	"patients": true,
	"days":   true,
}

// Tokenizer performs lexical analysis on caliber definition text
type Tokenizer struct {
	input    string
	pos      int
	line     int
	column   int
	length   int
	eof      bool
	runes    []rune // cached rune array
}

// NewTokenizer creates a new Tokenizer for the given input
func NewTokenizer(input string) *Tokenizer {
	// Strip UTF-8 BOM if present
	processed := input
	if len(processed) >= 3 && processed[0] == 0xEF && processed[1] == 0xBB && processed[2] == 0xBF {
		processed = processed[3:]
	}
	// Convert to runes for proper UTF-8 handling
	runes := []rune(processed)
	return &Tokenizer{
		input:  processed,
		pos:    0,
		line:   1,
		column: 1,
		length: len(runes),
		eof:    len(runes) == 0,
		runes:  runes,
	}
}

// currentChar returns the current character or 0 if at EOF
func (t *Tokenizer) currentChar() rune {
	if t.pos >= t.length {
		return 0
	}
	return t.runes[t.pos]
}

// peekChar returns the next character without advancing
func (t *Tokenizer) peekChar() rune {
	if t.pos+1 >= t.length {
		return 0
	}
	return t.runes[t.pos+1]
}

// advance moves to the next character
func (t *Tokenizer) advance() {
	if t.currentChar() == '\n' {
		t.line++
		t.column = 1
	} else {
		t.column++
	}
	t.pos++
	if t.pos >= t.length {
		t.eof = true
	}
}

// skipWhitespace skips all whitespace characters
func (t *Tokenizer) skipWhitespace() {
	for !t.eof && unicode.IsSpace(t.currentChar()) {
		t.advance()
	}
}

// isIdentifierStart checks if a rune can start an identifier
func isIdentifierStart(r rune) bool {
	return unicode.IsLetter(r) || r == '_' || r == '某' || r == '本' || r == '该'
}

// isIdentifierPart checks if a rune can be part of an identifier
func isIdentifierPart(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// isDigit checks if a rune is a digit
func isDigit(r rune) bool {
	return unicode.IsDigit(r)
}

// isDateChar checks if character could be part of a date
func isDateChar(r rune) bool {
	return unicode.IsDigit(r) || r == '-' || r == '/' || r == ':' || r == '年' || r == '月' || r == '日'
}

// readIdentifier reads an identifier (keyword, field name, or unit)
func (t *Tokenizer) readIdentifier() (Token, error) {
	startPos := t.pos
	startLine := t.line
	startCol := t.column
	var chars []rune

	for !t.eof && isIdentifierPart(t.currentChar()) {
		chars = append(chars, t.currentChar())
		t.advance()
	}

	value := string(chars)
	lowerValue := strings.ToLower(value)

	// Check if it's a semantic keyword
	if tag, ok := semanticKeywords[lowerValue]; ok {
		return NewToken(TokenKeyword, value, startPos, startLine, startCol, tag), nil
	}

	// Check if it's a unit
	if units[lowerValue] {
		return NewToken(TokenUnit, value, startPos, startLine, startCol, "unit"), nil
	}

	// Check if it's a number followed by a unit
	// For now, treat as field name
	return NewToken(TokenField, value, startPos, startLine, startCol, ""), nil
}

// readNumber reads a numeric value
func (t *Tokenizer) readNumber() (Token, error) {
	startPos := t.pos
	startLine := t.line
	startCol := t.column
	var chars []rune
	hasDot := false

	for !t.eof {
		r := t.currentChar()
		if unicode.IsDigit(r) {
			chars = append(chars, r)
			t.advance()
		} else if r == '.' && !hasDot {
			hasDot = true
			chars = append(chars, r)
			t.advance()
		} else {
			break
		}
	}

	value := string(chars)
	return NewToken(TokenNumber, value, startPos, startLine, startCol, ""), nil
}

// readDate reads a date-like value
func (t *Tokenizer) readDate() (Token, error) {
	startPos := t.pos
	startLine := t.line
	startCol := t.column
	var chars []rune

	for !t.eof && isDateChar(t.currentChar()) {
		chars = append(chars, t.currentChar())
		t.advance()
	}

	value := string(chars)
	return NewToken(TokenDate, value, startPos, startLine, startCol, "date"), nil
}

// readOperator reads an operator
func (t *Tokenizer) readOperator() (Token, error) {
	startPos := t.pos
	startLine := t.line
	startCol := t.column
	r := t.currentChar()

	// Check for two-character operators
	nextR := t.peekChar()
	value := string(r)

	// Handle Chinese operators
	if r == '≤' || r == '≥' || r == '！' {
		t.advance()
		return NewToken(TokenOperator, string(r), startPos, startLine, startCol, ""), nil
	}

	// Handle comparison operators
	if (r == '<' || r == '>' || r == '=' || r == '!') && nextR == '=' {
		t.advance()
		t.advance()
		return NewToken(TokenOperator, string(r)+"=", startPos, startLine, startCol, ""), nil
	}

	t.advance()
	return NewToken(TokenOperator, value, startPos, startLine, startCol, ""), nil
}

// readText reads general text until whitespace or special char
func (t *Tokenizer) readText() (Token, error) {
	startPos := t.pos
	startLine := t.line
	startCol := t.column
	var chars []rune

	// Read until we hit whitespace or a token boundary
	for !t.eof && !unicode.IsSpace(t.currentChar()) && t.currentChar() != ',' && t.currentChar() != '。' && t.currentChar() != '，' {
		r := t.currentChar()
		if operators[r] || r == '(' || r == ')' || r == '[' || r == ']' {
			break
		}
		chars = append(chars, r)
		t.advance()
	}

	value := strings.TrimSpace(string(chars))
	if value != "" {
		return NewToken(TokenText, value, startPos, startLine, startCol, ""), nil
	}

	return NewToken(TokenUnknown, "", startPos, startLine, startCol, ""), nil
}

// NextToken returns the next token from the input
func (t *Tokenizer) NextToken() (Token, error) {
	// Check for EOF
	if t.eof {
		return NewToken(TokenEOL, "", t.pos, t.line, t.column, ""), nil
	}

	// Skip whitespace
	t.skipWhitespace()

	// Check again after skipping whitespace
	if t.eof {
		return NewToken(TokenEOL, "", t.pos, t.line, t.column, ""), nil
	}

	r := t.currentChar()

	// Handle newline specifically
	if r == '\n' || r == '\r' {
		t.advance()
		return NewToken(TokenEOL, "\\n", t.pos-1, t.line-1, t.column-1, ""), nil
	}

	// Handle operators
	if operators[r] {
		return t.readOperator()
	}

	// Handle punctuation
	if r == '(' || r == ')' || r == '[' || r == ']' || r == ',' || r == '。' || r == '，' {
		t.advance()
		return NewToken(TokenOperator, string(r), t.pos-1, t.line, t.column-1, ""), nil
	}

	// Handle numbers (could be date or pure number)
	if isDigit(r) {
		// Look ahead to check if it's a date
		nextPos := t.pos
		t.advance()
		// Simple heuristic: if followed by 年/月/日 or more digits with dashes, it's a date
		if !t.eof && (t.currentChar() == '年' || t.currentChar() == '月' || t.currentChar() == '日' ||
			unicode.IsDigit(t.currentChar()) && (t.peekChar() == '-' || t.peekChar() == '/')) {
			token, err := t.readDate()
			return token, err
		}
		// Otherwise, put back the position and read as number
		t.pos = nextPos
		t.column--
		t.eof = false
		token, err := t.readNumber()
		return token, err
	}

	// Handle identifiers (keywords, field names, units)
	if isIdentifierStart(r) {
		return t.readIdentifier()
	}

	// Handle unexpected characters
	t.advance()
	return NewToken(TokenUnknown, string(r), t.pos-1, t.line, t.column-1, ""), nil
}

// Tokens returns all tokens from the input as a slice
func (t *Tokenizer) Tokens() ([]Token, error) {
	var tokens []Token
	for {
		token, err := t.NextToken()
		if err != nil {
			return tokens, err
		}
		tokens = append(tokens, token)
		if token.Type == TokenEOL && token.Value == "" {
			break
		}
	}
	return tokens, nil
}