package validator_test

import (
	"testing"

	"github.com/psmohan/configmate/internal/validator"
)

type TestConfig struct {
	Required string `config:"required,required"`
	Default  string `config:"default,default=test"`
	Optional string `config:"optional"`
}

func TestApplyDefaultsAndValidate_Success(t *testing.T) {
	cfg := &TestConfig{
		Required: "present",
	}

	if err := validator.ApplyDefaultsAndValidate(cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Default != "test" {
		t.Errorf("expected default='test', got '%s'", cfg.Default)
	}
}

func TestApplyDefaultsAndValidate_MissingRequired(t *testing.T) {
	cfg := &TestConfig{
		// Missing required field
	}

	err := validator.ApplyDefaultsAndValidate(cfg)
	if err == nil {
		t.Fatal("expected error for missing required field")
	}
}

func TestApplyDefaultsAndValidate_InvalidType(t *testing.T) {
	notAPointer := TestConfig{}

	err := validator.ApplyDefaultsAndValidate(notAPointer)
	if err == nil {
		t.Fatal("expected error for non-pointer input")
	}
}
