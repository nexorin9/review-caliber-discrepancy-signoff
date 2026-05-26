package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config represents the application configuration
type Config struct {
	HospitalName    string   `json:"hospital_name"`    // Hospital name for PDF header
	DefaultOutputDir string   `json:"default_output_dir"` // Default output directory
	LogLevel        string   `json:"log_level"`        // Log level: debug, info, warn, error
	Signatories     []string `json:"signatories"`      // Default signatories for sign-off
	DefaultDeptCode string   `json:"default_dept_code"` // Default department code
	DefaultDiseaseCode string `json:"default_disease_code"` // Default disease code
	Format          string   `json:"format"`           // Default output format: pdf, json, md, both
}

// NewConfig creates a new Config with default values
func NewConfig() *Config {
	return &Config{
		HospitalName:     "某医院",
		DefaultOutputDir: "./output",
		LogLevel:         "info",
		Signatories:      []string{"医务科", "质控办", "病案室"},
		DefaultDeptCode:  "某科室",
		DefaultDiseaseCode: "某病种",
		Format:           "pdf",
	}
}

// LoadConfig loads configuration from a JSON file
func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// SaveDefaultConfig saves a default configuration template to a file
func SaveDefaultConfig(outputPath string) error {
	cfg := NewConfig()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// ToJSON serializes the config to JSON
func (c *Config) ToJSON() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.HospitalName == "" {
		return fmt.Errorf("hospital_name is required")
	}
	if c.DefaultOutputDir == "" {
		return fmt.Errorf("default_output_dir is required")
	}
	if c.LogLevel != "" && !isValidLogLevel(c.LogLevel) {
		return fmt.Errorf("invalid log_level: %s (must be debug, info, warn, or error)", c.LogLevel)
	}
	if c.Format != "" && !isValidFormat(c.Format) {
		return fmt.Errorf("invalid format: %s (must be pdf, json, md, or both)", c.Format)
	}
	return nil
}

func isValidLogLevel(level string) bool {
	switch level {
	case "debug", "info", "warn", "error":
		return true
	default:
		return false
	}
}

func isValidFormat(format string) bool {
	switch format {
	case "pdf", "json", "md", "both":
		return true
	default:
		return false
	}
}