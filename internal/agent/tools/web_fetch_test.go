package tools

import (
	"strings"
	"testing"
)

func TestWebFetchValidateAndResolveRejectsInvalidInput(t *testing.T) {
	tool := &WebFetchTool{}

	tests := []struct {
		name       string
		params     webFetchParams
		wantErrSub string
	}{
		{
			name:       "missing url",
			params:     webFetchParams{Prompt: "summarize"},
			wantErrSub: "url is required",
		},
		{
			name:       "missing prompt",
			params:     webFetchParams{URL: "https://example.com"},
			wantErrSub: "prompt is required",
		},
		{
			name:       "missing scheme",
			params:     webFetchParams{URL: "example.com", Prompt: "summarize"},
			wantErrSub: "invalid URL format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tool.validateAndResolve(tt.params)
			if err == nil {
				t.Fatalf("validateAndResolve(%+v) error = nil, want containing %q", tt.params, tt.wantErrSub)
			}
			if !strings.Contains(err.Error(), tt.wantErrSub) {
				t.Fatalf("validateAndResolve(%+v) error = %q, want containing %q",
					tt.params, err, tt.wantErrSub)
			}
		})
	}
}
