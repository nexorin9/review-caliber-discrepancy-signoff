package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewConfig(t *testing.T) {
	cfg := NewConfig()

	if cfg.HospitalName != "某医院" {
		t.Errorf("Expected HospitalName '某医院', got '%s'", cfg.HospitalName)
	}
	if cfg.DefaultOutputDir != "./output" {
		t.Errorf("Expected DefaultOutputDir './output', got '%s'", cfg.DefaultOutputDir)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("Expected LogLevel 'info', got '%s'", cfg.LogLevel)
	}
	if len(cfg.Signatories) != 3 {
		t.Errorf("Expected 3 signatories, got %d", len(cfg.Signatories))
	}
}

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	configContent := `{
		"hospital_name": "测试医院",
		"default_output_dir": "/tmp/output",
		"log_level": "debug",
		"signatories": ["科室A", "科室B"],
		"default_dept_code": "DEPT001",
		"default_disease_code": "DISEASE001",
		"format": "both"
	}`

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.HospitalName != "测试医院" {
		t.Errorf("Expected HospitalName '测试医院', got '%s'", cfg.HospitalName)
	}
	if cfg.DefaultOutputDir != "/tmp/output" {
		t.Errorf("Expected DefaultOutputDir '/tmp/output', got '%s'", cfg.DefaultOutputDir)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("Expected LogLevel 'debug', got '%s'", cfg.LogLevel)
	}
	if len(cfg.Signatories) != 2 {
		t.Errorf("Expected 2 signatories, got %d", len(cfg.Signatories))
	}
}

func TestLoadConfig_FileNotFound(t *testing.T) {
	_, err := LoadConfig("/nonexistent/config.json")
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}
}

func TestLoadConfig_InvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "invalid.json")

	if err := os.WriteFile(configPath, []byte("not valid json"), 0644); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	_, err := LoadConfig(configPath)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestSaveDefaultConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "default_config.json")

	err := SaveDefaultConfig(configPath)
	if err != nil {
		t.Fatalf("SaveDefaultConfig failed: %v", err)
	}

	// Verify the file was created
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read saved config: %v", err)
	}

	if len(data) == 0 {
		t.Error("Saved config file is empty")
	}

	// Verify it can be loaded back
	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("Failed to load saved config: %v", err)
	}

	if cfg.HospitalName != "某医院" {
		t.Errorf("Expected default HospitalName, got '%s'", cfg.HospitalName)
	}
}

func TestConfigToJSON(t *testing.T) {
	cfg := NewConfig()

	data, err := cfg.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("ToJSON returned empty data")
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name:    "valid config",
			config:  Config{HospitalName: "医院", DefaultOutputDir: "/tmp", LogLevel: "info"},
			wantErr: false,
		},
		{
			name:    "empty hospital name",
			config:  Config{HospitalName: "", DefaultOutputDir: "/tmp"},
			wantErr: true,
		},
		{
			name:    "empty output dir",
			config:  Config{HospitalName: "医院", DefaultOutputDir: ""},
			wantErr: true,
		},
		{
			name:    "invalid log level",
			config:  Config{HospitalName: "医院", DefaultOutputDir: "/tmp", LogLevel: "invalid"},
			wantErr: true,
		},
		{
			name:    "invalid format",
			config:  Config{HospitalName: "医院", DefaultOutputDir: "/tmp", Format: "invalid"},
			wantErr: true,
		},
		{
			name:    "valid with all fields",
			config:  Config{HospitalName: "医院", DefaultOutputDir: "/tmp", LogLevel: "debug", Format: "both"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsValidLogLevel(t *testing.T) {
	validLevels := []string{"debug", "info", "warn", "error"}
	invalidLevels := []string{"DEBUG", "Info", "trace", "", "verbose"}

	for _, level := range validLevels {
		if !isValidLogLevel(level) {
			t.Errorf("Expected '%s' to be valid", level)
		}
	}

	for _, level := range invalidLevels {
		if isValidLogLevel(level) {
			t.Errorf("Expected '%s' to be invalid", level)
		}
	}
}

func TestIsValidFormat(t *testing.T) {
	validFormats := []string{"pdf", "json", "md", "both"}
	invalidFormats := []string{"PDF", "Json", "txt", "", "all"}

	for _, format := range validFormats {
		if !isValidFormat(format) {
			t.Errorf("Expected '%s' to be valid", format)
		}
	}

	for _, format := range invalidFormats {
		if isValidFormat(format) {
			t.Errorf("Expected '%s' to be invalid", format)
		}
	}
}