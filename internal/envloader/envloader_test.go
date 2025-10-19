package envloader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvFiles_SingleFile(t *testing.T) {
	// Create temporary directory
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")

	// Create .env file
	content := `
APP_NAME=TestApp
PORT=8080
DEBUG=true
# This is a comment
DATABASE_URL=postgresql://localhost:5432/testdb
EMPTY_VALUE=
`
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	// Load the env file
	err := LoadEnvFiles(envPath)
	if err != nil {
		t.Fatalf("LoadEnvFiles() error = %v", err)
	}

	// Verify environment variables were set
	tests := []struct {
		key      string
		expected string
	}{
		{"APP_NAME", "TestApp"},
		{"PORT", "8080"},
		{"DEBUG", "true"},
		{"DATABASE_URL", "postgresql://localhost:5432/testdb"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			value := os.Getenv(tt.key)
			if value != tt.expected {
				t.Errorf("expected %s=%s, got %s", tt.key, tt.expected, value)
			}
		})
	}

	// Cleanup
	for _, tt := range tests {
		os.Unsetenv(tt.key)
	}
}

func TestLoadEnvFiles_MultipleFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create first .env file
	env1Path := filepath.Join(tmpDir, ".env")
	env1Content := `
APP_NAME=App1
PORT=8080
ENV=development
`
	if err := os.WriteFile(env1Path, []byte(env1Content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	// Create second .env file (should override first)
	env2Path := filepath.Join(tmpDir, ".env.local")
	env2Content := `
PORT=9000
DEBUG=true
`
	if err := os.WriteFile(env2Path, []byte(env2Content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	// Load both files
	err := LoadEnvFiles(env1Path, env2Path)
	if err != nil {
		t.Fatalf("LoadEnvFiles() error = %v", err)
	}

	// Verify - second file should override PORT
	if port := os.Getenv("PORT"); port != "9000" {
		t.Errorf("expected PORT=9000 (override), got %s", port)
	}

	if appName := os.Getenv("APP_NAME"); appName != "App1" {
		t.Errorf("expected APP_NAME=App1, got %s", appName)
	}

	if debug := os.Getenv("DEBUG"); debug != "true" {
		t.Errorf("expected DEBUG=true, got %s", debug)
	}

	// Cleanup
	os.Unsetenv("APP_NAME")
	os.Unsetenv("PORT")
	os.Unsetenv("ENV")
	os.Unsetenv("DEBUG")
}

func TestLoadEnvFiles_WithQuotes(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")

	content := `
SINGLE_QUOTED='value with spaces'
DOUBLE_QUOTED="another value"
NO_QUOTES=simple
`
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	err := LoadEnvFiles(envPath)
	if err != nil {
		t.Fatalf("LoadEnvFiles() error = %v", err)
	}

	// Quotes should be removed
	if val := os.Getenv("SINGLE_QUOTED"); val != "value with spaces" {
		t.Errorf("expected 'value with spaces', got '%s'", val)
	}

	if val := os.Getenv("DOUBLE_QUOTED"); val != "another value" {
		t.Errorf("expected 'another value', got '%s'", val)
	}

	if val := os.Getenv("NO_QUOTES"); val != "simple" {
		t.Errorf("expected 'simple', got '%s'", val)
	}

	// Cleanup
	os.Unsetenv("SINGLE_QUOTED")
	os.Unsetenv("DOUBLE_QUOTED")
	os.Unsetenv("NO_QUOTES")
}

func TestLoadEnvFiles_Comments(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")

	content := `
# This is a comment
APP_NAME=TestApp
# Another comment
PORT=8080
`
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	err := LoadEnvFiles(envPath)
	if err != nil {
		t.Fatalf("LoadEnvFiles() error = %v", err)
	}

	// Values should be loaded, comments ignored
	if val := os.Getenv("APP_NAME"); val != "TestApp" {
		t.Errorf("expected APP_NAME=TestApp, got %s", val)
	}

	// Cleanup
	os.Unsetenv("APP_NAME")
	os.Unsetenv("PORT")
}

func TestLoadEnvFiles_EmptyLines(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")

	content := `
APP_NAME=TestApp

PORT=8080


DEBUG=true
`
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	err := LoadEnvFiles(envPath)
	if err != nil {
		t.Fatalf("LoadEnvFiles() error = %v", err)
	}

	// All values should be loaded
	if val := os.Getenv("APP_NAME"); val != "TestApp" {
		t.Errorf("expected APP_NAME=TestApp, got %s", val)
	}

	// Cleanup
	os.Unsetenv("APP_NAME")
	os.Unsetenv("PORT")
	os.Unsetenv("DEBUG")
}

func TestLoadEnvFiles_InvalidFormat(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")

	content := `
APP_NAME=TestApp
INVALID_LINE_NO_EQUALS
PORT=8080
`
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	err := LoadEnvFiles(envPath)
	if err == nil {
		t.Error("expected error for invalid line format")
	}
}

func TestLoadEnvFiles_FileNotFound(t *testing.T) {
	err := LoadEnvFiles("nonexistent.env")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestLoadEnvFiles_EmptyPath(t *testing.T) {
	err := LoadEnvFiles("")
	if err == nil {
		t.Error("expected error for empty path")
	}
}

func TestGetEnvAsMap_NoPrefix(t *testing.T) {
	// Set some test environment variables
	os.Setenv("TEST_VAR1", "value1")
	os.Setenv("TEST_VAR2", "value2")
	os.Setenv("OTHER_VAR", "value3")
	defer func() {
		os.Unsetenv("TEST_VAR1")
		os.Unsetenv("TEST_VAR2")
		os.Unsetenv("OTHER_VAR")
	}()

	result := GetEnvAsMap("")

	// Check that variables are present (lowercase keys)
	if val, ok := result["test_var1"].(string); !ok || val != "value1" {
		t.Errorf("expected test_var1=value1, got %v", result["test_var1"])
	}

	if val, ok := result["test_var2"].(string); !ok || val != "value2" {
		t.Errorf("expected test_var2=value2, got %v", result["test_var2"])
	}
}

func TestGetEnvAsMap_WithPrefix(t *testing.T) {
	// Set test environment variables
	os.Setenv("APP_NAME", "MyApp")
	os.Setenv("APP_PORT", "8080")
	os.Setenv("APP_DEBUG", "true")
	os.Setenv("OTHER_VAR", "ignored")
	defer func() {
		os.Unsetenv("APP_NAME")
		os.Unsetenv("APP_PORT")
		os.Unsetenv("APP_DEBUG")
		os.Unsetenv("OTHER_VAR")
	}()

	result := GetEnvAsMap("APP")

	// Should only get APP_ prefixed vars, without the prefix
	if val, ok := result["name"].(string); !ok || val != "MyApp" {
		t.Errorf("expected name=MyApp, got %v", result["name"])
	}

	if val, ok := result["port"].(string); !ok || val != "8080" {
		t.Errorf("expected port=8080, got %v", result["port"])
	}

	if val, ok := result["debug"].(string); !ok || val != "true" {
		t.Errorf("expected debug=true, got %v", result["debug"])
	}

	// OTHER_VAR should not be included
	if _, exists := result["other_var"]; exists {
		t.Error("OTHER_VAR should not be in result with APP prefix")
	}
}

func TestGetEnvAsMap_EmptyEnvironment(t *testing.T) {
	result := GetEnvAsMap("NONEXISTENT_PREFIX")

	// Should return empty map or map with no matching keys
	hasMatchingKeys := false
	for key := range result {
		if key != "" {
			hasMatchingKeys = true
			break
		}
	}

	if hasMatchingKeys {
		t.Error("expected no keys with non-existent prefix")
	}
}

func TestLoadEnvFiles_SpecialCharacters(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")

	content := `
DATABASE_URL=postgresql://user:pass@localhost:5432/db?sslmode=disable
API_KEY=abc-123-def-456
PATH_WITH_SPACES=/path/to/some file
`
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	err := LoadEnvFiles(envPath)
	if err != nil {
		t.Fatalf("LoadEnvFiles() error = %v", err)
	}

	// Verify special characters are preserved
	if val := os.Getenv("DATABASE_URL"); val != "postgresql://user:pass@localhost:5432/db?sslmode=disable" {
		t.Errorf("DATABASE_URL not preserved correctly: %s", val)
	}

	if val := os.Getenv("API_KEY"); val != "abc-123-def-456" {
		t.Errorf("API_KEY not preserved correctly: %s", val)
	}

	// Cleanup
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("API_KEY")
	os.Unsetenv("PATH_WITH_SPACES")
}
