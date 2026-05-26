package parser

import (
	"fmt"
	"strings"

	"github.com/xwb1989/sqlparser"
	"review-caliber-discrepancy-signoff/pkg/types"
)

// ParseSQL parses a SQL query string and returns a ParsedSQL structure
func ParseSQL(input string) (*types.ParsedSQL, error) {
	stmt, err := sqlparser.Parse(input)
	if err != nil {
		return nil, fmt.Errorf("failed to parse SQL: %w", err)
	}

	selectStmt, ok := stmt.(*sqlparser.Select)
	if !ok {
		return nil, fmt.Errorf("only SELECT statements are supported")
	}

	fields := ExtractFields(selectStmt)
	tables := ExtractTables(selectStmt)
	conditions := ExtractConditions(selectStmt)

	return types.NewParsedSQL(fields, tables, conditions, input), nil
}

// ExtractFields extracts field information from a SELECT statement
func ExtractFields(stmt *sqlparser.Select) []types.SQLField {
	var fields []types.SQLField
	pos := 0

	for _, expr := range stmt.SelectExprs {
		switch e := expr.(type) {
		case *sqlparser.AliasedExpr:
			fieldName := ""
			tableName := ""
			alias := ""

			switch col := e.Expr.(type) {
			case *sqlparser.ColName:
				fieldName = col.Name.String()
				if !col.Qualifier.IsEmpty() {
					tableName = col.Qualifier.Name.String()
				}
			case *sqlparser.FuncExpr:
				fieldName = col.Name.String()
			case *sqlparser.SQLVal:
				fieldName = string(col.Val)
			case *sqlparser.BinaryExpr:
				fieldName = "expr"
			case *sqlparser.ComparisonExpr:
				fieldName = "expr"
			case *sqlparser.ParenExpr:
				fieldName = "expr"
			default:
				fieldName = "unknown"
			}

			if e.As.String() != "" {
				alias = e.As.String()
			}

			fields = append(fields, *types.NewSQLField(fieldName, tableName, alias, inferType(fieldName), pos))
			pos++
		case *sqlparser.StarExpr:
			var tableName string
			if !e.TableName.IsEmpty() {
				tableName = e.TableName.Name.String()
			}
			fields = append(fields, *types.NewSQLField("*", tableName, "", "unknown", pos))
			pos++
		}
	}

	return fields
}

// ExtractTables extracts table names from FROM clause
func ExtractTables(stmt *sqlparser.Select) []string {
	var tables []string

	for _, from := range stmt.From {
		tables = appendTables(tables, from)
	}

	return tables
}

// appendTables recursively extracts table names
func appendTables(tables []string, expr sqlparser.TableExpr) []string {
	switch t := expr.(type) {
	case *sqlparser.JoinTableExpr:
		tables = appendTables(tables, t.LeftExpr)
		tables = appendTables(tables, t.RightExpr)
	case *sqlparser.AliasedTableExpr:
		if tn, ok := t.Expr.(sqlparser.SimpleTableExpr); ok {
			if tableName := simpleTableExprToString(tn); tableName != "" {
				tables = append(tables, tableName)
			}
		}
	case sqlparser.SimpleTableExpr:
		if tableName := simpleTableExprToString(t); tableName != "" {
			tables = append(tables, tableName)
		}
	}
	return tables
}

// simpleTableExprToString converts a SimpleTableExpr to string
func simpleTableExprToString(expr sqlparser.SimpleTableExpr) string {
	switch tn := expr.(type) {
	case sqlparser.TableName:
		return tn.Name.String()
	case *sqlparser.TableName:
		return tn.Name.String()
	}
	return ""
}

// ExtractConditions extracts WHERE clause conditions as strings
func ExtractConditions(stmt *sqlparser.Select) []string {
	var conditions []string

	if stmt.Where == nil {
		return conditions
	}

	where := stmt.Where.Expr
	conditions = appendConditions(conditions, where)

	return conditions
}

// appendConditions recursively appends conditions
func appendConditions(conditions []string, expr sqlparser.Expr) []string {
	switch e := expr.(type) {
	case *sqlparser.AndExpr:
		conditions = appendConditions(conditions, e.Left)
		conditions = appendConditions(conditions, e.Right)
	case *sqlparser.OrExpr:
		conditions = appendConditions(conditions, e.Left)
		conditions = appendConditions(conditions, e.Right)
	case *sqlparser.ComparisonExpr:
		conditions = append(conditions, formatExpr(e))
	case *sqlparser.ParenExpr:
		return appendConditions(conditions, e.Expr)
	case *sqlparser.NotExpr:
		conditions = append(conditions, "NOT "+formatExpr(e.Expr))
	case *sqlparser.IsExpr:
		conditions = append(conditions, formatExpr(e))
	case *sqlparser.FuncExpr:
		conditions = append(conditions, formatExpr(e))
	case *sqlparser.ColName:
		conditions = append(conditions, e.Name.String())
	default:
		s := formatExpr(e)
		if s != "" {
			conditions = append(conditions, s)
		}
	}
	return conditions
}

// formatExpr converts an expression to string
func formatExpr(expr sqlparser.Expr) string {
	buf := sqlparser.NewTrackedBuffer(nil)
	expr.Format(buf)
	return buf.String()
}

// inferType attempts to infer the SQL field type from its name
func inferType(fieldName string) string {
	fieldLower := strings.ToLower(fieldName)

	// Common patterns
	if strings.Contains(fieldLower, "rate") ||
		strings.Contains(fieldLower, "ratio") ||
		strings.Contains(fieldLower, "percent") ||
		strings.Contains(fieldLower, "avg") ||
		strings.Contains(fieldLower, "sum") {
		return "float"
	}
	if strings.Contains(fieldLower, "count") ||
		strings.Contains(fieldLower, "num") ||
		strings.Contains(fieldLower, "total") ||
		strings.Contains(fieldLower, "sum") {
		return "int"
	}
	if strings.Contains(fieldLower, "date") ||
		strings.Contains(fieldLower, "time") ||
		strings.Contains(fieldLower, "dt") {
		return "datetime"
	}
	if strings.Contains(fieldLower, "id") ||
		strings.Contains(fieldLower, "code") {
		return "string"
	}
	if strings.Contains(fieldLower, "flag") ||
		strings.Contains(fieldLower, "is_") ||
		strings.Contains(fieldLower, "has_") {
		return "bool"
	}

	return "string"
}
