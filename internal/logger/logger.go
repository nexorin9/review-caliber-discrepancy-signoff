package logger

import (
	"fmt"
	"log"
	"os"
)

// LogLevel represents the logging level
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
)

var (
	currentLevel = LevelInfo
	logger       = log.New(os.Stderr, "", 0)
)

// SetLevel sets the global log level
func SetLevel(level string) {
	switch level {
	case "debug":
		currentLevel = LevelDebug
	case "info":
		currentLevel = LevelInfo
	case "warn":
		currentLevel = LevelWarn
	case "error":
		currentLevel = LevelError
	default:
		currentLevel = LevelInfo
	}
}

// Debug logs a debug message
func Debug(format string, v ...interface{}) {
	if currentLevel <= LevelDebug {
		logger.Printf("[DEBUG] "+format, v...)
	}
}

// Info logs an info message
func Info(format string, v ...interface{}) {
	if currentLevel <= LevelInfo {
		logger.Printf("[INFO] "+format, v...)
	}
}

// Warn logs a warning message
func Warn(format string, v ...interface{}) {
	if currentLevel <= LevelWarn {
		logger.Printf("[WARN] "+format, v...)
	}
}

// Error logs an error message
func Error(format string, v ...interface{}) {
	if currentLevel <= LevelError {
		logger.Printf("[ERROR] "+format, v...)
	}
}

// Fatal logs a fatal error and exits
func Fatal(format string, v ...interface{}) {
	log.Fatalf("[FATAL] "+format, v...)
}

// Fields represents structured log fields
type Fields map[string]interface{}

// WithFields returns a logger with structured fields
func WithFields(fields Fields) *StructuredLogger {
	return &StructuredLogger{fields: fields}
}

// StructuredLogger is a logger with structured fields
type StructuredLogger struct {
	fields Fields
}

// Debug logs a debug message with fields
func (s *StructuredLogger) Debug(msg string) {
	if currentLevel <= LevelDebug {
		format := "[DEBUG] " + msg + " %v"
		logger.Printf(format, s.fields)
	}
}

// Info logs an info message with fields
func (s *StructuredLogger) Info(msg string) {
	if currentLevel <= LevelInfo {
		format := "[INFO] " + msg + " %v"
		logger.Printf(format, s.fields)
	}
}

// Warn logs a warning message with fields
func (s *StructuredLogger) Warn(msg string) {
	if currentLevel <= LevelWarn {
		format := "[WARN] " + msg + " %v"
		logger.Printf(format, s.fields)
	}
}

// Error logs an error message with fields
func (s *StructuredLogger) Error(msg string) {
	if currentLevel <= LevelError {
		format := "[ERROR] " + msg + " %v"
		logger.Printf(format, s.fields)
	}
}

// String returns a string representation of fields
func (f Fields) String() string {
	if f == nil {
		return "{}"
	}
	result := "{"
	for k, v := range f {
		result += fmt.Sprintf("%s=%v ", k, v)
	}
	result += "}"
	return result
}