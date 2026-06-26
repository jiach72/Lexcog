//go:build !cgo

package utils

import (
	"strings"
	"testing"
)

func TestParseSQLReportsParserUnavailableWithoutCGO(t *testing.T) {
	result := ParseSQL("SELECT id FROM users WHERE age > 18")
	if result.IsSelect {
		t.Fatal("ParseSQL() IsSelect = true, want false when pg_query parser is unavailable")
	}
	if !strings.Contains(result.ParseError, "requires cgo") {
		t.Fatalf("ParseSQL() ParseError = %q, want cgo unavailable error", result.ParseError)
	}
}

func TestValidateSQLReportsParserUnavailableWithoutCGO(t *testing.T) {
	_, validation := ValidateSQL("SELECT id FROM users WHERE age > 18", WithAllowedTables("users"))
	if validation.Valid {
		t.Fatal("ValidateSQL() Valid = true, want false when pg_query parser is unavailable")
	}
	if len(validation.Errors) != 1 {
		t.Fatalf("ValidateSQL() error count = %d, want 1", len(validation.Errors))
	}
	if validation.Errors[0].Type != "parse_error" {
		t.Fatalf("ValidateSQL() error type = %q, want parse_error", validation.Errors[0].Type)
	}
	if !strings.Contains(validation.Errors[0].Details, "requires cgo") {
		t.Fatalf("ValidateSQL() error details = %q, want cgo unavailable error", validation.Errors[0].Details)
	}
}
