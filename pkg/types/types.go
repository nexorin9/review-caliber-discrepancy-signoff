package types

import (
	"encoding/json"
	"time"
)

// SQLField represents a field extracted from SQL SELECT clause
type SQLField struct {
	Name   string `json:"name"`   // Field name
	Table  string `json:"table"`  // Source table name
	Alias  string `json:"alias"`  // Field alias (if any)
	Type   string `json:"type"`   // Field type hint (e.g., "int", "string", "float")
	Pos    int    `json:"pos"`    // Position in SELECT clause (0-indexed)
}

// NewSQLField creates a new SQLField
func NewSQLField(name, table, alias, fieldType string, pos int) *SQLField {
	return &SQLField{
		Name:  name,
		Table: table,
		Alias: alias,
		Type:  fieldType,
		Pos:   pos,
	}
}

// ParsedSQL represents the result of parsing a SQL query
type ParsedSQL struct {
	Fields     []SQLField `json:"fields"`     // Extracted fields
	Tables     []string   `json:"tables"`    // Table names from FROM clause
	Conditions []string   `json:"conditions"` // WHERE conditions
	RawSQL     string     `json:"raw_sql"`   // Original SQL text
}

// NewParsedSQL creates a new ParsedSQL
func NewParsedSQL(fields []SQLField, tables, conditions []string, rawSQL string) *ParsedSQL {
	return &ParsedSQL{
		Fields:     fields,
		Tables:     tables,
		Conditions: conditions,
		RawSQL:     rawSQL,
	}
}

// ToJSON serializes ParsedSQL to JSON
func (p *ParsedSQL) ToJSON() ([]byte, error) {
	return json.MarshalIndent(p, "", "  ")
}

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

// NodeType represents the type of an AST node
type NodeType string

const (
	NodeRoot       NodeType = "root"       // Root node
	NodeDenominator NodeType = "denominator" // Denominator expression
	NodeNumerator   NodeType = "numerator"   // Numerator expression
	NodeFormula     NodeType = "formula"     // Formula/expression
	NodeCondition   NodeType = "condition"   // Condition
	NodeModifier    NodeType = "modifier"    // Modifier (time range, etc.)
)

// ASTNode represents a node in the Caliber DSL AST
type ASTNode struct {
	Type       NodeType         `json:"type"`        // Node type
	Token      Token            `json:"token"`       // Associated token
	Children   []*ASTNode       `json:"children"`    // Child nodes
	Attributes map[string]string `json:"attributes"`  // Additional attributes
}

// NewASTNode creates a new ASTNode
func NewASTNode(nodeType NodeType, token Token, children []*ASTNode, attrs map[string]string) *ASTNode {
	return &ASTNode{
		Type:       nodeType,
		Token:      token,
		Children:   children,
		Attributes: attrs,
	}
}

// CaliberAST represents a complete caliber definition AST
type CaliberAST struct {
	Root       *ASTNode `json:"root"`        // Root AST node
	Version    string   `json:"version"`     // Caliber version ID
	SourceText string   `json:"source_text"` // Original source text
}

// NewCaliberAST creates a new CaliberAST
func NewCaliberAST(root *ASTNode, version, sourceText string) *CaliberAST {
	return &CaliberAST{
		Root:       root,
		Version:    version,
		SourceText: sourceText,
	}
}

// MappingStatus represents the status of a field mapping
type MappingStatus string

const (
	StatusAgreed   MappingStatus = "agreed"     // ≥0.8, 协商一致
	StatusPending  MappingStatus = "pending"    // 0.5-0.8, 待确认
	StatusRejected MappingStatus = "rejected"   // <0.5, 已驳回
)

// FieldMapping represents a mapping between a SQL field and a caliber semantic node
type FieldMapping struct {
	SQLField    *SQLField   `json:"sql_field"`     // The SQL field
	CaliberNode *CaliberAST `json:"caliber_node"`   // The caliber AST node (may be nil)
	MatchScore  float64     `json:"match_score"`    // Similarity score 0.0-1.0
	Status      MappingStatus `json:"status"`       // Mapping status
}

// NewFieldMapping creates a new FieldMapping
func NewFieldMapping(sqlField *SQLField, caliberNode *CaliberAST, matchScore float64, status MappingStatus) *FieldMapping {
	return &FieldMapping{
		SQLField:    sqlField,
		CaliberNode: caliberNode,
		MatchScore:  matchScore,
		Status:      status,
	}
}

// DiscrepancyStatus represents the status of a discrepancy entry
type DiscrepancyStatus string

const (
	DiscrepancyAgreed   DiscrepancyStatus = "agreed"     // 协商一致
	DiscrepancyPending  DiscrepancyStatus = "pending"    // 待确认
	DiscrepancyRejected DiscrepancyStatus = "rejected"   // 已驳回
)

// DiscrepancyEntry represents a single discrepancy between expected and actual caliber
type DiscrepancyEntry struct {
	SQLField        *SQLField         `json:"sql_field"`          // The SQL field with discrepancy
	ExpectedCaliber string            `json:"expected_caliber"`   // Expected caliber definition
	ActualCaliber   string            `json:"actual_caliber"`    // Actual caliber definition from SQL
	Description     string            `json:"description"`       // Human-readable description
	Status          DiscrepancyStatus `json:"status"`            // Discrepancy status
	Suggestion      string            `json:"suggestion"`        // Suggested resolution (optional)
}

// NewDiscrepancyEntry creates a new DiscrepancyEntry
func NewDiscrepancyEntry(sqlField *SQLField, expected, actual, desc string, status DiscrepancyStatus) *DiscrepancyEntry {
	return &DiscrepancyEntry{
		SQLField:        sqlField,
		ExpectedCaliber: expected,
		ActualCaliber:   actual,
		Description:     desc,
		Status:          status,
	}
}

// ComparisonReport represents a complete comparison report
type ComparisonReport struct {
	DepartmentCode string              `json:"department_code"` // Department code
	DiseaseCode    string              `json:"disease_code"`    // Disease/condition code
	Entries        []*DiscrepancyEntry `json:"entries"`         // All discrepancy entries
	Summary        string              `json:"summary"`         // Human-readable summary
	GeneratedAt    time.Time           `json:"generated_at"`    // Report generation timestamp
	GeneratedBy    string              `json:"generated_by"`     // Tool/system that generated this
	Version        string              `json:"version"`          // Report version
}

// NewComparisonReport creates a new ComparisonReport
func NewComparisonReport(deptCode, diseaseCode string, entries []*DiscrepancyEntry, summary string) *ComparisonReport {
	return &ComparisonReport{
		DepartmentCode: deptCode,
		DiseaseCode:    diseaseCode,
		Entries:        entries,
		Summary:        summary,
		GeneratedAt:    time.Now(),
		GeneratedBy:    "review-caliber-discrepancy-signoff",
		Version:        "1.0.0",
	}
}

// ToJSON serializes the report to JSON
func (r *ComparisonReport) ToJSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

// DiscrepancyStats holds statistics about discrepancies
type DiscrepancyStats struct {
	Total      int `json:"total"`       // Total number of discrepancies
	Agreed     int `json:"agreed"`      // Number of agreed discrepancies
	Pending    int `json:"pending"`      // Number of pending discrepancies
	Rejected   int `json:"rejected"`    // Number of rejected discrepancies
	AgreedRate float64 `json:"agreed_rate"` // Percentage of agreed discrepancies
}

// NewDiscrepancyStats calculates stats from a list of discrepancy entries
func NewDiscrepancyStats(entries []*DiscrepancyEntry) *DiscrepancyStats {
	stats := &DiscrepancyStats{}
	for _, e := range entries {
		stats.Total++
		switch e.Status {
		case DiscrepancyAgreed:
			stats.Agreed++
		case DiscrepancyPending:
			stats.Pending++
		case DiscrepancyRejected:
			stats.Rejected++
		}
	}
	if stats.Total > 0 {
		stats.AgreedRate = float64(stats.Agreed) / float64(stats.Total) * 100
	}
	return stats
}
