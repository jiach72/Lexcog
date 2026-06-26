package types

import (
	"context"
	"testing"
)

func TestIsSyntheticUserID(t *testing.T) {
	cases := []struct {
		name string
		id   string
		want bool
	}{
		{"matches system-<digits>", "system-1", true},
		{"matches large tenant id", "system-1234567890", true},
		{"empty string", "", false},
		{"prefix only", "system-", false},
		{"missing prefix", "1", false},
		{"non-digit suffix", "system-abc", false},
		{"mixed suffix", "system-1a2", false},
		{"prefix with space", "system- 1", false},
		{"uppercase prefix", "SYSTEM-1", false},
		{"normal uuid user", "550e8400-e29b-41d4-a716-446655440000", false},
		{"system uuid trap", "system-550e8400", false}, // contains '-'
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			got := IsSyntheticUserID(c.id)
			if got != c.want {
				t.Fatalf("IsSyntheticUserID(%q) = %v, want %v", c.id, got, c.want)
			}
		})
	}
}

func TestLanguageLocaleName(t *testing.T) {
	tests := []struct {
		name     string
		locale   string
		expected string
	}{
		// Chinese (Simplified) variants
		{"Chinese Simplified zh-CN", "zh-CN", "Chinese (Simplified)"},
		{"Chinese Simplified zh", "zh", "Chinese (Simplified)"},
		{"Chinese Simplified zh-Hans", "zh-Hans", "Chinese (Simplified)"},

		// Chinese (Traditional) variants
		{"Chinese Traditional zh-TW", "zh-TW", "Chinese (Traditional)"},
		{"Chinese Traditional zh-HK", "zh-HK", "Chinese (Traditional)"},
		{"Chinese Traditional zh-Hant", "zh-Hant", "Chinese (Traditional)"},

		// English variants
		{"English en-US", "en-US", "English"},
		{"English en", "en", "English"},
		{"English en-GB", "en-GB", "English"},

		// Korean
		{"Korean ko-KR", "ko-KR", "Korean"},
		{"Korean ko", "ko", "Korean"},

		// Japanese
		{"Japanese ja-JP", "ja-JP", "Japanese"},
		{"Japanese ja", "ja", "Japanese"},

		// Russian
		{"Russian ru-RU", "ru-RU", "Russian"},
		{"Russian ru", "ru", "Russian"},

		// French
		{"French fr-FR", "fr-FR", "French"},
		{"French fr", "fr", "French"},

		// German
		{"German de-DE", "de-DE", "German"},
		{"German de", "de", "German"},

		// Spanish
		{"Spanish es-ES", "es-ES", "Spanish"},
		{"Spanish es", "es", "Spanish"},

		// Portuguese
		{"Portuguese pt-BR", "pt-BR", "Portuguese"},
		{"Portuguese pt", "pt", "Portuguese"},

		// Unknown/fallback
		{"Unknown locale", "unknown", "unknown"},
		{"Empty locale", "", ""},
		{"Arbitrary code", "xyz-ABC", "xyz-ABC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LanguageLocaleName(tt.locale)
			if result != tt.expected {
				t.Errorf("LanguageLocaleName(%q) = %q, want %q", tt.locale, result, tt.expected)
			}
		})
	}
}

func TestLanguageFromContext(t *testing.T) {
	tests := []struct {
		name        string
		ctx         context.Context
		expectValue string
		expectOK    bool
	}{
		{
			name:        "missing language",
			ctx:         context.Background(),
			expectValue: "",
			expectOK:    false,
		},
		{
			name:        "valid language",
			ctx:         context.WithValue(context.Background(), LanguageContextKey, "en-US"),
			expectValue: "en-US",
			expectOK:    true,
		},
		{
			name:        "empty language",
			ctx:         context.WithValue(context.Background(), LanguageContextKey, ""),
			expectValue: "",
			expectOK:    false,
		},
		{
			name:        "wrong value type",
			ctx:         context.WithValue(context.Background(), LanguageContextKey, 123),
			expectValue: "",
			expectOK:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := LanguageFromContext(tt.ctx)
			if got != tt.expectValue || ok != tt.expectOK {
				t.Fatalf("LanguageFromContext() = (%q, %v), want (%q, %v)",
					got, ok, tt.expectValue, tt.expectOK)
			}
		})
	}
}

func TestLanguageNameFromContext(t *testing.T) {
	t.Run("uses context language", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), LanguageContextKey, "en-US")

		if got := LanguageNameFromContext(ctx); got != "English" {
			t.Fatalf("LanguageNameFromContext() = %q, want English", got)
		}
	})

	t.Run("falls back to configured default language", func(t *testing.T) {
		t.Setenv("WEKNORA_LANGUAGE", "ja-JP")

		if got := LanguageNameFromContext(context.Background()); got != "Japanese" {
			t.Fatalf("LanguageNameFromContext() = %q, want Japanese", got)
		}
	})
}

func TestTaskMetadataHelpers(t *testing.T) {
	t.Run("missing metadata is not final", func(t *testing.T) {
		ctx := context.Background()

		if _, ok := TaskRetryCountFromContext(ctx); ok {
			t.Fatalf("TaskRetryCountFromContext() ok = true, want false")
		}
		if IsFinalTaskAttempt(ctx) {
			t.Fatalf("IsFinalTaskAttempt() = true, want false")
		}
	})

	t.Run("sync metadata exposes retry tuple and final attempt", func(t *testing.T) {
		ctx := WithTaskMetadata(context.Background(), TaskMetadata{
			ID:         "task-1",
			Queue:      "critical",
			RetryCount: 2,
			MaxRetry:   2,
		})

		if got, ok := TaskIDFromContext(ctx); !ok || got != "task-1" {
			t.Fatalf("TaskIDFromContext() = (%q, %v), want (task-1, true)", got, ok)
		}
		if got, ok := TaskQueueNameFromContext(ctx); !ok || got != "critical" {
			t.Fatalf("TaskQueueNameFromContext() = (%q, %v), want (critical, true)", got, ok)
		}
		if got, ok := TaskRetryCountFromContext(ctx); !ok || got != 2 {
			t.Fatalf("TaskRetryCountFromContext() = (%d, %v), want (2, true)", got, ok)
		}
		if got, ok := TaskMaxRetryFromContext(ctx); !ok || got != 2 {
			t.Fatalf("TaskMaxRetryFromContext() = (%d, %v), want (2, true)", got, ok)
		}
		if !IsFinalTaskAttempt(ctx) {
			t.Fatalf("IsFinalTaskAttempt() = false, want true")
		}
	})
}

// BenchmarkLanguageLocaleName benchmarks the language name lookup
func BenchmarkLanguageLocaleName(b *testing.B) {
	testCases := []string{"zh", "en", "zh-CN", "ko", "unknown"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, locale := range testCases {
			LanguageLocaleName(locale)
		}
	}
}
