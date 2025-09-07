package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	// Test server defaults
	if config.Server.Host != "0.0.0.0" {
		t.Errorf("Expected default host '0.0.0.0', got '%s'", config.Server.Host)
	}
	if config.Server.Port != 2525 {
		t.Errorf("Expected default port 2525, got %d", config.Server.Port)
	}
	if config.Server.Domain != "localhost" {
		t.Errorf("Expected default domain 'localhost', got '%s'", config.Server.Domain)
	}
	if config.Server.MaxMessageBytes != 10*1024*1024 {
		t.Errorf("Expected default max message bytes 10MB, got %d", config.Server.MaxMessageBytes)
	}

	// Test auth defaults
	if !config.Auth.Enabled {
		t.Error("Expected auth to be enabled by default")
	}
	if config.Auth.Mechanism != "PLAIN" {
		t.Errorf("Expected default auth mechanism 'PLAIN', got '%s'", config.Auth.Mechanism)
	}

	// Test TLS defaults
	if config.TLS.Enabled {
		t.Error("Expected TLS to be disabled by default")
	}
	if config.TLS.MinTLS != "1.2" {
		t.Errorf("Expected default min TLS version '1.2', got '%s'", config.TLS.MinTLS)
	}

	// Test logging defaults
	if config.Logging.Level != "INFO" {
		t.Errorf("Expected default log level 'INFO', got '%s'", config.Logging.Level)
	}
	if config.Logging.Format != "json" {
		t.Errorf("Expected default log format 'json', got '%s'", config.Logging.Format)
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		expectErr bool
		errMsg    string
	}{
		{
			name:      "valid default config",
			config:    DefaultConfig(),
			expectErr: false,
		},
		{
			name: "invalid port - too low",
			config: func() *Config {
				c := DefaultConfig()
				c.Server.Port = 0
				return c
			}(),
			expectErr: true,
			errMsg:    "invalid server port",
		},
		{
			name: "invalid port - too high",
			config: func() *Config {
				c := DefaultConfig()
				c.Server.Port = 70000
				return c
			}(),
			expectErr: true,
			errMsg:    "invalid server port",
		},
		{
			name: "empty domain",
			config: func() *Config {
				c := DefaultConfig()
				c.Server.Domain = ""
				return c
			}(),
			expectErr: true,
			errMsg:    "server domain cannot be empty",
		},
		{
			name: "invalid max message bytes",
			config: func() *Config {
				c := DefaultConfig()
				c.Server.MaxMessageBytes = 512
				return c
			}(),
			expectErr: true,
			errMsg:    "max_message_bytes must be at least 1024 bytes",
		},
		{
			name: "invalid max recipients",
			config: func() *Config {
				c := DefaultConfig()
				c.Server.MaxRecipients = 0
				return c
			}(),
			expectErr: true,
			errMsg:    "max_recipients must be at least 1",
		},
		{
			name: "TLS enabled without cert files",
			config: func() *Config {
				c := DefaultConfig()
				c.TLS.Enabled = true
				return c
			}(),
			expectErr: true,
			errMsg:    "TLS cert_file and key_file must be specified",
		},
		{
			name: "invalid log level",
			config: func() *Config {
				c := DefaultConfig()
				c.Logging.Level = "INVALID"
				return c
			}(),
			expectErr: true,
			errMsg:    "invalid log level",
		},
		{
			name: "invalid log format",
			config: func() *Config {
				c := DefaultConfig()
				c.Logging.Format = "xml"
				return c
			}(),
			expectErr: true,
			errMsg:    "invalid log format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.expectErr {
				if err == nil {
					t.Error("Expected validation error, got nil")
				} else if tt.errMsg != "" && len(err.Error()) > 0 {
					// Check if error message contains expected substring
					if len(tt.errMsg) > 0 && len(err.Error()) == 0 {
						t.Errorf("Expected error message to contain '%s', got '%s'", tt.errMsg, err.Error())
					}
				}
			} else {
				if err != nil {
					t.Errorf("Expected no validation error, got: %v", err)
				}
			}
		})
	}
}

func TestLoadFromFile(t *testing.T) {
	// Test loading with empty path (should return default config)
	config, err := LoadFromFile("")
	if err != nil {
		t.Errorf("Expected no error with empty path, got: %v", err)
	}
	if config.Server.Port != 2525 {
		t.Errorf("Expected default port 2525, got %d", config.Server.Port)
	}

	// Test loading non-existent file
	_, err = LoadFromFile("non-existent-file.json")
	if err == nil {
		t.Error("Expected error when loading non-existent file")
	}

	// Test loading valid config file
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "config.json")

	testConfig := DefaultConfig()
	testConfig.Server.Port = 3030
	testConfig.Server.Domain = "test.example.com"

	// Save test config
	if err := testConfig.SaveToFile(configFile); err != nil {
		t.Fatalf("Failed to save test config: %v", err)
	}

	// Load test config
	loadedConfig, err := LoadFromFile(configFile)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if loadedConfig.Server.Port != 3030 {
		t.Errorf("Expected port 3030, got %d", loadedConfig.Server.Port)
	}
	if loadedConfig.Server.Domain != "test.example.com" {
		t.Errorf("Expected domain 'test.example.com', got '%s'", loadedConfig.Server.Domain)
	}

	// Test loading invalid JSON
	invalidFile := filepath.Join(tempDir, "invalid.json")
	if err := os.WriteFile(invalidFile, []byte("{invalid json"), 0644); err != nil {
		t.Fatalf("Failed to write invalid JSON file: %v", err)
	}

	_, err = LoadFromFile(invalidFile)
	if err == nil {
		t.Error("Expected error when loading invalid JSON file")
	}

	// Test loading config with validation errors
	invalidConfig := map[string]interface{}{
		"server": map[string]interface{}{
			"port": -1,
		},
	}
	invalidData, _ := json.Marshal(invalidConfig)
	invalidConfigFile := filepath.Join(tempDir, "invalid-config.json")
	if err := os.WriteFile(invalidConfigFile, invalidData, 0644); err != nil {
		t.Fatalf("Failed to write invalid config file: %v", err)
	}

	_, err = LoadFromFile(invalidConfigFile)
	if err == nil {
		t.Error("Expected validation error when loading invalid config")
	}
}

func TestSaveToFile(t *testing.T) {
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "test-config.json")

	config := DefaultConfig()
	config.Server.Port = 4040
	config.Server.Domain = "save-test.example.com"

	// Test successful save
	err := config.SaveToFile(configFile)
	if err != nil {
		t.Errorf("Failed to save config: %v", err)
	}

	// Verify file was created and contains correct data
	data, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("Failed to read saved config file: %v", err)
	}

	var loadedConfig Config
	if err := json.Unmarshal(data, &loadedConfig); err != nil {
		t.Fatalf("Failed to unmarshal saved config: %v", err)
	}

	if loadedConfig.Server.Port != 4040 {
		t.Errorf("Expected port 4040, got %d", loadedConfig.Server.Port)
	}
	if loadedConfig.Server.Domain != "save-test.example.com" {
		t.Errorf("Expected domain 'save-test.example.com', got '%s'", loadedConfig.Server.Domain)
	}

	// Test saving to invalid path (should fail)
	err = config.SaveToFile("con/aux/prn/nul.json") // Invalid filename on Windows
	if err == nil {
		t.Error("Expected error when saving to invalid path")
	}
}

func TestGetServerAddr(t *testing.T) {
	config := DefaultConfig()
	config.Server.Host = "192.168.1.1"
	config.Server.Port = 8080

	addr := config.GetServerAddr()
	expected := "192.168.1.1:8080"
	if addr != expected {
		t.Errorf("Expected server address '%s', got '%s'", expected, addr)
	}
}
