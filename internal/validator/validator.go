package validator

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// ApplyDefaultsAndValidate applies default values and validates required fields
func ApplyDefaultsAndValidate(cfg interface{}) error {
	v := reflect.ValueOf(cfg)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("config must be a pointer to a struct")
	}

	return validateStruct(v.Elem(), "")
}

// validateStruct validates a struct recursively
func validateStruct(v reflect.Value, prefix string) error {
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		// Skip unexported fields
		if !field.CanSet() {
			continue
		}

		tag := fieldType.Tag.Get("config")
		if tag == "-" {
			continue
		}

		fieldName := buildFieldName(prefix, fieldType.Name)

		// Parse tag options
		opts := parseTagOptions(tag)

		// Apply default value if field is zero
		if opts.hasDefault && isZeroValue(field) {
			if err := setDefaultValue(field, opts.defaultValue); err != nil {
				return fmt.Errorf("field '%s': failed to set default: %w", fieldName, err)
			}
		}

		// Validate required fields
		if opts.required && isZeroValue(field) {
			return fmt.Errorf("field '%s': required field is missing or empty", fieldName)
		}

		// Recursively validate nested structs
		if field.Kind() == reflect.Struct {
			if err := validateStruct(field, fieldName); err != nil {
				return err
			}
		}
	}

	return nil
}

// tagOptions holds parsed struct tag options
type tagOptions struct {
	key          string
	required     bool
	hasDefault   bool
	defaultValue string
}

// parseTagOptions parses struct tag options
func parseTagOptions(tag string) tagOptions {
	opts := tagOptions{}
	parts := strings.Split(tag, ",")

	if len(parts) > 0 {
		opts.key = parts[0]
	}

	for i := 1; i < len(parts); i++ {
		part := strings.TrimSpace(parts[i])

		if part == "required" {
			opts.required = true
		}

		if strings.HasPrefix(part, "default=") {
			opts.hasDefault = true
			opts.defaultValue = strings.TrimPrefix(part, "default=")
		}
	}

	return opts
}

// isZeroValue checks if a value is the zero value for its type
func isZeroValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Struct:
		return v.IsZero()
	default:
		return false
	}
}

// setDefaultValue sets a default value on a field
func setDefaultValue(field reflect.Value, value string) error {
	switch field.Kind() {
	case reflect.String:
		field.SetString(value)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		intVal, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("cannot parse int default: %w", err)
		}
		field.SetInt(intVal)

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		uintVal, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return fmt.Errorf("cannot parse uint default: %w", err)
		}
		field.SetUint(uintVal)

	case reflect.Float32, reflect.Float64:
		floatVal, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("cannot parse float default: %w", err)
		}
		field.SetFloat(floatVal)

	case reflect.Bool:
		boolVal, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("cannot parse bool default: %w", err)
		}
		field.SetBool(boolVal)

	default:
		return fmt.Errorf("unsupported type for default value: %s", field.Kind())
	}

	return nil
}

// buildFieldName builds a full field name with prefix
func buildFieldName(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}
