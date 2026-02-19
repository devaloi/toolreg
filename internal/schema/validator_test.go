package schema

import (
	"testing"
)

func TestValidate_Valid(t *testing.T) {
	s := Object().
		Property("name", String().Build()).
		Property("age", Number().Build()).
		Required("name", "age").
		Build()

	err := Validate(s, map[string]any{"name": "Alice", "age": 30.0})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidate_MissingRequired(t *testing.T) {
	s := Object().
		Property("name", String().Build()).
		Required("name").
		Build()

	err := Validate(s, map[string]any{})
	if err == nil {
		t.Fatal("expected error for missing required field")
	}
	ve, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if len(ve.Errors) != 1 {
		t.Fatalf("expected 1 error, got %d: %v", len(ve.Errors), ve.Errors)
	}
}

func TestValidate_WrongType(t *testing.T) {
	s := Object().
		Property("count", Integer().Build()).
		Required("count").
		Build()

	err := Validate(s, map[string]any{"count": "not_a_number"})
	if err == nil {
		t.Fatal("expected error for wrong type")
	}
}

func TestValidate_EnumMismatch(t *testing.T) {
	s := Object().
		Property("color", String().Enum("red", "green", "blue").Build()).
		Required("color").
		Build()

	err := Validate(s, map[string]any{"color": "yellow"})
	if err == nil {
		t.Fatal("expected error for enum mismatch")
	}
}

func TestValidate_EnumValid(t *testing.T) {
	s := Object().
		Property("color", String().Enum("red", "green", "blue").Build()).
		Required("color").
		Build()

	err := Validate(s, map[string]any{"color": "red"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidate_MinMax(t *testing.T) {
	s := Object().
		Property("score", Number().Minimum(0).Maximum(100).Build()).
		Required("score").
		Build()

	tests := []struct {
		name    string
		val     float64
		wantErr bool
	}{
		{"below minimum", -1, true},
		{"above maximum", 101, true},
		{"at minimum", 0, false},
		{"at maximum", 100, false},
		{"in range", 50, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(s, map[string]any{"score": tt.val})
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidate_StringConstraints(t *testing.T) {
	s := Object().
		Property("code", String().MinLength(2).MaxLength(5).PatternMatch(`^[A-Z]+$`).Build()).
		Required("code").
		Build()

	tests := []struct {
		name    string
		val     string
		wantErr bool
	}{
		{"too short", "A", true},
		{"too long", "ABCDEF", true},
		{"bad pattern", "abc", true},
		{"valid", "AB", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(s, map[string]any{"code": tt.val})
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidate_CollectsAllErrors(t *testing.T) {
	s := Object().
		Property("name", String().Build()).
		Property("age", Number().Build()).
		Required("name", "age").
		Build()

	err := Validate(s, map[string]any{})
	if err == nil {
		t.Fatal("expected errors")
	}
	ve, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if len(ve.Errors) != 2 {
		t.Fatalf("expected 2 errors, got %d: %v", len(ve.Errors), ve.Errors)
	}
}

func TestValidate_IntegerAcceptsWholeFloat(t *testing.T) {
	s := Object().
		Property("count", Integer().Build()).
		Required("count").
		Build()

	err := Validate(s, map[string]any{"count": 5.0})
	if err != nil {
		t.Fatalf("expected no error for whole float as integer, got %v", err)
	}
}

func TestValidate_NilSchema(t *testing.T) {
	err := Validate(nil, map[string]any{})
	if err == nil {
		t.Fatal("expected error for nil schema")
	}
}

func TestValidate_ArrayItems(t *testing.T) {
	s := Object().
		Property("tags", Array().Items(String().Build()).Build()).
		Required("tags").
		Build()

	err := Validate(s, map[string]any{"tags": []any{"go", "ai"}})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	err = Validate(s, map[string]any{"tags": []any{"go", 42}})
	if err == nil {
		t.Fatal("expected error for non-string array item")
	}
}
