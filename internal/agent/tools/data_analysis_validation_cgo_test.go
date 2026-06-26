//go:build cgo

package tools

import (
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/utils"
)

func TestValidateDataAnalysisSQLRejectsUnsafeQueries(t *testing.T) {
	tests := []struct {
		name          string
		sql           string
		wantErrorType string
		wantDetail    string
	}{
		{
			name:          "multiple statements",
			sql:           "SELECT * FROM k_safe; DROP TABLE k_safe",
			wantErrorType: "multiple_statements",
		},
		{
			name:          "other table",
			sql:           "SELECT * FROM k_other",
			wantErrorType: "table_not_allowed",
		},
		{
			name:          "range function file access",
			sql:           "SELECT * FROM read_csv('/etc/passwd')",
			wantErrorType: "statement_validation_error",
			wantDetail:    "functions in FROM clause",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validation := validateDataAnalysisSQL(tt.sql, "k_safe")
			if validation.Valid {
				t.Fatalf("validateDataAnalysisSQL(%q) Valid = true, want false", tt.sql)
			}
			if !validationHasErrorType(validation, tt.wantErrorType) {
				t.Fatalf("validateDataAnalysisSQL(%q) errors = %#v, want error type %q",
					tt.sql, validation.Errors, tt.wantErrorType)
			}
			if tt.wantDetail != "" && !validationHasErrorDetail(validation, tt.wantDetail) {
				t.Fatalf("validateDataAnalysisSQL(%q) errors = %#v, want detail containing %q",
					tt.sql, validation.Errors, tt.wantDetail)
			}
		})
	}
}

func TestValidateDataAnalysisSQLAllowsExpectedTable(t *testing.T) {
	validation := validateDataAnalysisSQL("SELECT * FROM k_safe", "k_safe")
	if !validation.Valid {
		t.Fatalf("validateDataAnalysisSQL() Valid = false, errors = %#v", validation.Errors)
	}
}

func validationHasErrorType(validation *utils.SQLValidationResult, want string) bool {
	for _, validationErr := range validation.Errors {
		if validationErr.Type == want {
			return true
		}
	}
	return false
}

func validationHasErrorDetail(validation *utils.SQLValidationResult, want string) bool {
	for _, validationErr := range validation.Errors {
		if strings.Contains(validationErr.Details, want) {
			return true
		}
	}
	return false
}
