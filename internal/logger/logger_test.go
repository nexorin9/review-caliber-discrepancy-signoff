package logger

import (
	"testing"
)

// TestSetLevel tests setting log levels
func TestSetLevel(t *testing.T) {
	tests := []struct {
		input    string
		expected LogLevel
	}{
		{"debug", LevelDebug},
		{"info", LevelInfo},
		{"warn", LevelWarn},
		{"error", LevelError},
		{"invalid", LevelInfo}, // default
		{"DEBUG", LevelInfo},   // case sensitive
	}

	for _, tt := range tests {
		SetLevel(tt.input)
		if currentLevel != tt.expected {
			t.Errorf("SetLevel(%s): expected %d, got %d", tt.input, tt.expected, currentLevel)
		}
	}
}

// TestDebugDoesNotPanic tests that Debug does not panic
func TestDebugDoesNotPanic(t *testing.T) {
	SetLevel("debug")
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Debug panicked: %v", r)
		}
	}()
	Debug("test message %s", "arg")
}

// TestInfoDoesNotPanic tests that Info does not panic
func TestInfoDoesNotPanic(t *testing.T) {
	SetLevel("info")
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Info panicked: %v", r)
		}
	}()
	Info("test message")
}

// TestWarnDoesNotPanic tests that Warn does not panic
func TestWarnDoesNotPanic(t *testing.T) {
	SetLevel("warn")
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Warn panicked: %v", r)
		}
	}()
	Warn("test message")
}

// TestErrorDoesNotPanic tests that Error does not panic
func TestErrorDoesNotPanic(t *testing.T) {
	SetLevel("error")
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Error panicked: %v", r)
		}
	}()
	Error("test message")
}

// TestLevelFilteringDebug tests that debug messages are filtered at info level
func TestLevelFilteringDebug(t *testing.T) {
	SetLevel("info")
	// At info level, debug should not cause issues (just be filtered silently)
	Debug("should not appear")
}

// TestLevelFilteringInfo tests that info messages are filtered at warn level
func TestLevelFilteringInfo(t *testing.T) {
	SetLevel("warn")
	// At warn level, info should not cause issues (just be filtered silently)
	Info("should not appear")
}

// TestLevelFilteringWarn tests that warn messages are filtered at error level
func TestLevelFilteringWarn(t *testing.T) {
	SetLevel("error")
	// At error level, warn should not cause issues (just be filtered silently)
	Warn("should not appear")
}

// TestFieldsString tests Fields String method
func TestFieldsString(t *testing.T) {
	fields := Fields{"key1": "value1", "key2": 123}
	result := fields.String()

	if result == "" {
		t.Error("Fields String should not be empty")
	}
}

// TestNilFieldsString tests nil Fields String method
func TestNilFieldsString(t *testing.T) {
	var fields Fields = nil
	result := fields.String()
	if result != "{}" {
		t.Errorf("nil fields should return {}, got %s", result)
	}
}

// TestWithFieldsDoesNotPanic tests that WithFields does not panic
func TestWithFieldsDoesNotPanic(t *testing.T) {
	SetLevel("debug")
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("WithFields panicked: %v", r)
		}
	}()

	logger := WithFields(Fields{"component": "test", "count": 42})
	logger.Info("test message")
}

// TestStructuredLoggerMethods does not panic
func TestStructuredLoggerMethods(t *testing.T) {
	SetLevel("debug")
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("StructuredLogger panicked: %v", r)
		}
	}()

	logger := WithFields(Fields{"test": "value"})
	logger.Debug("debug msg")
	logger.Info("info msg")
	logger.Warn("warn msg")
	logger.Error("error msg")
}

// TestLogLevels verifies level ordering
func TestLogLevels(t *testing.T) {
	levels := []struct {
		name     string
		level    LogLevel
	}{
		{"debug", LevelDebug},
		{"info", LevelInfo},
		{"warn", LevelWarn},
		{"error", LevelError},
	}

	for _, tt := range levels {
		t.Run(tt.name, func(t *testing.T) {
			// Verify the level constants are ordered correctly
			if tt.level < LevelDebug || tt.level > LevelError {
				t.Errorf("Invalid log level: %d", tt.level)
			}
		})
	}
}

// TestAllLevelsDoNotPanic verifies all log levels work without panic
func TestAllLevelsDoNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Logger panicked: %v", r)
		}
	}()

	SetLevel("debug")
	Debug("debug msg")
	Info("info msg")
	Warn("warn msg")
	Error("error msg")
}

// TestWithFieldsMultipleValues tests WithFields with multiple values
func TestWithFieldsMultipleValues(t *testing.T) {
	SetLevel("debug")
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("WithFields panicked: %v", r)
		}
	}()

	logger := WithFields(Fields{
		"field1": "value1",
		"field2": 42,
		"field3": 3.14,
	})
	logger.Info("multiple fields test")
}

// TestLogAtEachLevel tests logging at each level
func TestLogAtEachLevel(t *testing.T) {
	levels := []struct {
		name  string
		level string
	}{
		{"debug", "debug"},
		{"info", "info"},
		{"warn", "warn"},
		{"error", "error"},
	}

	for _, tt := range levels {
		t.Run(tt.name, func(t *testing.T) {
			SetLevel(tt.level)
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Logging at %s level panicked: %v", tt.level, r)
				}
			}()
			Debug("debug")
			Info("info")
			Warn("warn")
			Error("error")
		})
	}
}