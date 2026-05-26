package errors

import (
	"errors"
	"fmt"
)

// Unified error types for the application
var (
	// SQL parsing errors
	ErrSQLParse = errors.New("sql_parse_error")

	// DSL parsing errors
	ErrDSLParse = errors.New("dsl_parse_error")

	// PDF generation errors
	ErrPDFGenerate = errors.New("pdf_generate_error")

	// File read errors
	ErrFileRead = errors.New("file_read_error")

	// Config errors
	ErrConfigLoad = errors.New("config_load_error")

	// Version errors
	ErrVersionNotFound = errors.New("version_not_found")
)

// SQLParseError represents a SQL parsing error with context
type SQLParseError struct {
	SQL    string
	Reason string
}

func (e *SQLParseError) Error() string {
	return fmt.Sprintf("SQL parse error: %s (SQL: %.50s...)", e.Reason, e.SQL)
}

// NewSQLParseError creates a new SQLParseError
func NewSQLParseError(sql, reason string) error {
	return &SQLParseError{SQL: sql, Reason: reason}
}

// IsSQLParseError checks if an error is a SQLParseError
func IsSQLParseError(err error) bool {
	return errors.Is(err, ErrSQLParse)
}

// DSLParseError represents a DSL parsing error with context
type DSLParseError struct {
	Text   string
	Reason string
}

func (e *DSLParseError) Error() string {
	return fmt.Sprintf("DSL parse error: %s (text: %.30s...)", e.Reason, e.Text)
}

// NewDSLParseError creates a new DSLParseError
func NewDSLParseError(text, reason string) error {
	return &DSLParseError{Text: text, Reason: reason}
}

// IsDSLParseError checks if an error is a DSLParseError
func IsDSLParseError(err error) bool {
	return errors.Is(err, ErrDSLParse)
}

// PDFGenerateError represents a PDF generation error
type PDFGenerateError struct {
	Reason string
}

func (e *PDFGenerateError) Error() string {
	return fmt.Sprintf("PDF generation error: %s", e.Reason)
}

// NewPDFGenerateError creates a new PDFGenerateError
func NewPDFGenerateError(reason string) error {
	return &PDFGenerateError{Reason: reason}
}

// FileReadError represents a file read error
type FileReadError struct {
	Path   string
	Reason string
}

func (e *FileReadError) Error() string {
	return fmt.Sprintf("File read error: %s (path: %s)", e.Reason, e.Path)
}

// NewFileReadError creates a new FileReadError
func NewFileReadError(path, reason string) error {
	return &FileReadError{Path: path, Reason: reason}
}

// ConfigLoadError represents a configuration loading error
type ConfigLoadError struct {
	Path   string
	Reason string
}

func (e *ConfigLoadError) Error() string {
	return fmt.Sprintf("Config load error: %s (path: %s)", e.Reason, e.Path)
}

// NewConfigLoadError creates a new ConfigLoadError
func NewConfigLoadError(path, reason string) error {
	return &ConfigLoadError{Path: path, Reason: reason}
}

// WrapError wraps an error with context
func WrapError(err error, context string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", context, err)
}