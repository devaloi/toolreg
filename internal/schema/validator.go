package schema

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
)

// ValidationError collects multiple validation failures.
type ValidationError struct {
	Errors []string
}

func (e *ValidationError) Error() string {
	return strings.Join(e.Errors, "; ")
}

// Validate checks data against the given schema, collecting all errors.
func Validate(s *Schema, data map[string]any) error {
	if s == nil {
		return errors.New("schema is nil")
	}
	if s.Type != TypeObject {
		return fmt.Errorf("top-level schema must be type object, got %q", s.Type)
	}

	var errs []string

	for _, req := range s.Required {
		if _, ok := data[req]; !ok {
			errs = append(errs, fmt.Sprintf("missing required field %q", req))
		}
	}

	for name, prop := range s.Properties {
		val, ok := data[name]
		if !ok {
			continue
		}
		if fieldErrs := validateValue(name, prop, val); len(fieldErrs) > 0 {
			errs = append(errs, fieldErrs...)
		}
	}

	if len(errs) > 0 {
		return &ValidationError{Errors: errs}
	}
	return nil
}

func validateValue(name string, s *Schema, val any) []string {
	var errs []string

	if typeErr := checkType(name, s.Type, val); typeErr != "" {
		return []string{typeErr}
	}

	if len(s.Enum) > 0 {
		if !enumContains(s.Enum, val) {
			errs = append(errs, fmt.Sprintf("field %q value %v not in enum %v", name, val, s.Enum))
		}
	}

	switch s.Type {
	case TypeString:
		sv, _ := val.(string)
		if s.MinLength != nil && len(sv) < *s.MinLength {
			errs = append(errs, fmt.Sprintf("field %q length %d < minLength %d", name, len(sv), *s.MinLength))
		}
		if s.MaxLength != nil && len(sv) > *s.MaxLength {
			errs = append(errs, fmt.Sprintf("field %q length %d > maxLength %d", name, len(sv), *s.MaxLength))
		}
		if s.Pattern != "" {
			re, err := regexp.Compile(s.Pattern)
			if err != nil {
				errs = append(errs, fmt.Sprintf("field %q has invalid pattern %q: %v", name, s.Pattern, err))
			} else if !re.MatchString(sv) {
				errs = append(errs, fmt.Sprintf("field %q value %q does not match pattern %q", name, sv, s.Pattern))
			}
		}
	case TypeNumber, TypeInteger:
		nv := toFloat64(val)
		if s.Minimum != nil && nv < *s.Minimum {
			errs = append(errs, fmt.Sprintf("field %q value %v < minimum %v", name, nv, *s.Minimum))
		}
		if s.Maximum != nil && nv > *s.Maximum {
			errs = append(errs, fmt.Sprintf("field %q value %v > maximum %v", name, nv, *s.Maximum))
		}
	case TypeArray:
		arr, _ := val.([]any)
		if s.Items != nil {
			for i, item := range arr {
				itemName := fmt.Sprintf("%s[%d]", name, i)
				errs = append(errs, validateValue(itemName, s.Items, item)...)
			}
		}
	case TypeObject:
		obj, _ := val.(map[string]any)
		for _, req := range s.Required {
			if _, ok := obj[req]; !ok {
				errs = append(errs, fmt.Sprintf("field %q missing required field %q", name, req))
			}
		}
		for pName, prop := range s.Properties {
			pVal, ok := obj[pName]
			if !ok {
				continue
			}
			errs = append(errs, validateValue(name+"."+pName, prop, pVal)...)
		}
	}

	return errs
}

func checkType(name string, t Type, val any) string {
	switch t {
	case TypeString:
		if _, ok := val.(string); !ok {
			return fmt.Sprintf("field %q expected string, got %T", name, val)
		}
	case TypeNumber:
		if !isNumber(val) {
			return fmt.Sprintf("field %q expected number, got %T", name, val)
		}
	case TypeInteger:
		if !isInteger(val) {
			return fmt.Sprintf("field %q expected integer, got %T", name, val)
		}
	case TypeBoolean:
		if _, ok := val.(bool); !ok {
			return fmt.Sprintf("field %q expected boolean, got %T", name, val)
		}
	case TypeArray:
		if _, ok := val.([]any); !ok {
			return fmt.Sprintf("field %q expected array, got %T", name, val)
		}
	case TypeObject:
		if _, ok := val.(map[string]any); !ok {
			return fmt.Sprintf("field %q expected object, got %T", name, val)
		}
	}
	return ""
}

func isNumber(val any) bool {
	switch val.(type) {
	case float64, float32, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return true
	}
	return false
}

func isInteger(val any) bool {
	switch v := val.(type) {
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return true
	case float64:
		return v == math.Trunc(v)
	case float32:
		return float64(v) == math.Trunc(float64(v))
	}
	return false
}

func toFloat64(val any) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int8:
		return float64(v)
	case int16:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case uint:
		return float64(v)
	case uint8:
		return float64(v)
	case uint16:
		return float64(v)
	case uint32:
		return float64(v)
	case uint64:
		return float64(v)
	}
	return 0
}

func enumContains(enum []any, val any) bool {
	for _, e := range enum {
		if fmt.Sprintf("%v", e) == fmt.Sprintf("%v", val) {
			return true
		}
	}
	return false
}
