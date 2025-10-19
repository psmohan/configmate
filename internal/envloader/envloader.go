package envloader

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// LoadEnvFiles loads environment variables from one or more .env files
// Later files override earlier ones
func LoadEnvFiles(paths ...string) error {
	for _, path := range paths {
		if err := loadEnvFile(path); err != nil {
			return fmt.Errorf("failed to load %s: %w", path, err)
		}
	}
	return nil
}

// loadEnvFile loads a single .env file
func loadEnvFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse key=value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid line %d: %s", lineNum, line)
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Remove quotes if present
		value = strings.Trim(value, `"'`)

		// Set environment variable
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("failed to set %s: %w", key, err)
		}
	}

	return scanner.Err()
}

// GetEnvAsMap returns all environment variables with the given prefix as a map
func GetEnvAsMap(prefix string) map[string]interface{} {
	result := make(map[string]interface{})
	environ := os.Environ()

	for _, env := range environ {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		// Filter by prefix if provided
		if prefix != "" {
			if !strings.HasPrefix(key, prefix+"_") {
				continue
			}
			// Remove prefix
			key = strings.TrimPrefix(key, prefix+"_")
		}

		// Convert to lowercase for case-insensitive matching
		key = strings.ToLower(key)
		result[key] = value
	}

	return result
}
