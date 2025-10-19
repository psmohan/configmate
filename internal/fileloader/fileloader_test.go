package fileloader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFile_JSON(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "config.json")

	content := `{
		"app_name": "TestApp",
		"port": 8080,
		"debug": true,
		"database": {
			"host": "localhost",
			"port": 5432
		}
	}`

	if err := os.WriteFile(jsonPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	result, err := LoadFile(jsonPath)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	// Verify top-level values
	if val, ok := result["app_name"].(string); !ok || val != "TestApp" {
		t.Errorf("expected app_name=TestApp, got %v", result["app_name"])
	}

	if val, ok := result["port"].(float64); !ok || val != 8080 {
		t.Errorf("expected port=8080, got %v", result["port"])
	}

	if val, ok := result["debug"].(bool); !ok || !val {
		t.Errorf("expected debug=true, got %v", result["debug"])
	}

	// Verify nested values
	if database, ok := result["database"].(map[string]interface{}); ok {
		if host, ok := database["host"].(string); !ok || host != "localhost" {
			t.Errorf("expected database.host=localhost, got %v", database["host"])
		}

		if port, ok := database["port"].(float64); !ok || port != 5432 {
			t.Errorf("expected database.port=5432, got %v", database["port"])
		}
	} else {
		t.Error("expected database to be a map")
	}
}

func TestLoadFile_YAML(t *testing.T) {
	tmpDir := t.TempDir()
	yamlPath := filepath.Join(tmpDir, "config.yaml")

	content := `
app_name: TestApp
port: 8080
debug: true
database:
  host: localhost
  port: 5432
  pool: 10
`

	if err := os.WriteFile(yamlPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	result, err := LoadFile(yamlPath)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	// Verify values
	if val, ok := result["app_name"].(string); !ok || val != "TestApp" {
		t.Errorf("expected app_name=TestApp, got %v", result["app_name"])
	}

	if val, ok := result["port"].(int); !ok || val != 8080 {
		t.Errorf("expected port=8080, got %v", result["port"])
	}

	if val, ok := result["debug"].(bool); !ok || !val {
		t.Errorf("expected debug=true, got %v", result["debug"])
	}

	// Verify nested values
	if database, ok := result["database"].(map[string]interface{}); ok {
		if host, ok := database["host"].(string); !ok || host != "localhost" {
			t.Errorf("expected database.host=localhost, got %v", database["host"])
		}
	} else {
		t.Error("expected database to be a map")
	}
}

func TestLoadFile_YML_Extension(t *testing.T) {
	tmpDir := t.TempDir()
	ymlPath := filepath.Join(tmpDir, "config.yml")

	content := `
app_name: TestApp
port: 9000
`

	if err := os.WriteFile(ymlPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	result, err := LoadFile(ymlPath)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	if val, ok := result["app_name"].(string); !ok || val != "TestApp" {
		t.Errorf("expected app_name=TestApp, got %v", result["app_name"])
	}
}

func TestLoadFile_InvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "invalid.json")

	// Invalid JSON
	content := `{
		"app_name": "TestApp",
		"port": 8080,
		missing_quotes: true
	}`

	if err := os.WriteFile(jsonPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	_, err := LoadFile(jsonPath)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestLoadFile_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	yamlPath := filepath.Join(tmpDir, "invalid.yaml")

	// Invalid YAML indentation
	content := `
app_name: TestApp
  port: 8080
   debug: true
`

	if err := os.WriteFile(yamlPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	_, err := LoadFile(yamlPath)
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestLoadFile_UnsupportedExtension(t *testing.T) {
	tmpDir := t.TempDir()
	txtPath := filepath.Join(tmpDir, "config.txt")

	content := "some text content"
	if err := os.WriteFile(txtPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	_, err := LoadFile(txtPath)
	if err == nil {
		t.Error("expected error for unsupported extension")
	}
}

func TestLoadFile_FileNotFound(t *testing.T) {
	_, err := LoadFile("nonexistent.json")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestLoadFile_EmptyJSON(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "empty.json")

	content := `{}`
	if err := os.WriteFile(jsonPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	result, err := LoadFile(jsonPath)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	if len(result) != 0 {
		t.Errorf("expected empty map, got %v", result)
	}
}

func TestLoadFile_EmptyYAML(t *testing.T) {
	tmpDir := t.TempDir()
	yamlPath := filepath.Join(tmpDir, "empty.yaml")

	content := ``
	if err := os.WriteFile(yamlPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	result, err := LoadFile(yamlPath)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	if result != nil && len(result) != 0 {
		t.Errorf("expected nil or empty map, got %v", result)
	}
}

func TestLoadFile_ComplexNesting(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "complex.json")

	content := `{
		"app": {
			"name": "TestApp",
			"version": "1.0.0",
			"features": {
				"auth": true,
				"api": {
					"enabled": true,
					"port": 3000
				}
			}
		}
	}`

	if err := os.WriteFile(jsonPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	result, err := LoadFile(jsonPath)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	// Navigate nested structure
	app, ok := result["app"].(map[string]interface{})
	if !ok {
		t.Fatal("expected app to be a map")
	}

	if name, ok := app["name"].(string); !ok || name != "TestApp" {
		t.Errorf("expected app.name=TestApp, got %v", app["name"])
	}

	features, ok := app["features"].(map[string]interface{})
	if !ok {
		t.Fatal("expected features to be a map")
	}

	api, ok := features["api"].(map[string]interface{})
	if !ok {
		t.Fatal("expected api to be a map")
	}

	if port, ok := api["port"].(float64); !ok || port != 3000 {
		t.Errorf("expected api.port=3000, got %v", api["port"])
	}
}

func TestLoadFile_Arrays(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "arrays.json")

	content := `{
		"servers": ["server1", "server2", "server3"],
		"ports": [8080, 8081, 8082]
	}`

	if err := os.WriteFile(jsonPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	result, err := LoadFile(jsonPath)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	// Check arrays
	servers, ok := result["servers"].([]interface{})
	if !ok {
		t.Fatal("expected servers to be an array")
	}

	if len(servers) != 3 {
		t.Errorf("expected 3 servers, got %d", len(servers))
	}

	if servers[0].(string) != "server1" {
		t.Errorf("expected server1, got %v", servers[0])
	}
}

func TestLoadFile_LargeFile(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "large.json")

	// Create a file larger than MaxConfigFileSize
	// MaxConfigFileSize is 10MB, so create 11MB file
	largeContent := make([]byte, 11*1024*1024)
	for i := range largeContent {
		largeContent[i] = 'a'
	}

	if err := os.WriteFile(jsonPath, largeContent, 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	_, err := LoadFile(jsonPath)
	if err == nil {
		t.Error("expected error for file exceeding size limit")
	}
}

func TestLoadFile_SpecialCharacters(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "special.json")

	content := `{
		"database_url": "postgresql://user:p@ss!word@localhost:5432/db",
		"api_key": "abc-123-def-456",
		"unicode": "Hello 世界 🌍"
	}`

	if err := os.WriteFile(jsonPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	result, err := LoadFile(jsonPath)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	if val, ok := result["database_url"].(string); !ok || val != "postgresql://user:p@ss!word@localhost:5432/db" {
		t.Errorf("database_url not preserved correctly: %v", result["database_url"])
	}

	if val, ok := result["unicode"].(string); !ok || val != "Hello 世界 🌍" {
		t.Errorf("unicode not preserved correctly: %v", result["unicode"])
	}
}
