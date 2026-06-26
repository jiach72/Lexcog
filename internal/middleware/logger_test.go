package middleware

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSanitizeBody(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "camelCase apiKey",
			in:   `{"modelName":"gpt-5.2","apiKey":"sk-secret-123","provider":"azure_openai"}`,
			want: `{"modelName":"gpt-5.2","apiKey":"***","provider":"azure_openai"}`,
		},
		{
			name: "snake_case api_key",
			in:   `{"api_key":"sk-secret-123"}`,
			want: `{"api_key":"***"}`,
		},
		{
			name: "PascalCase APIKey",
			in:   `{"APIKey":"sk-secret-123"}`,
			want: `{"APIKey":"***"}`,
		},
		{
			name: "secretKey camelCase",
			in:   `{"secretKey":"abc","accessKeyId":"id"}`,
			want: `{"secretKey":"***","accessKeyId":"id"}`,
		},
		{
			name: "refreshToken / accessToken camelCase",
			in:   `{"refreshToken":"rt","accessToken":"at"}`,
			want: `{"refreshToken":"***","accessToken":"***"}`,
		},
		{
			name: "password and token preserved as masked",
			in:   `{"password":"p","token":"t"}`,
			want: `{"password":"***","token":"***"}`,
		},
		{
			name: "extra whitespace around colon",
			in:   `{"apiKey"  :   "leak"}`,
			want: `{"apiKey":"***"}`,
		},
		{
			name: "non sensitive fields untouched",
			in:   `{"baseUrl":"https://example.com","modelName":"gpt"}`,
			want: `{"baseUrl":"https://example.com","modelName":"gpt"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := sanitizeBody(tc.in)
			if got != tc.want {
				t.Errorf("sanitizeBody(%q)\n got: %s\nwant: %s", tc.in, got, tc.want)
			}
		})
	}
}

func TestReadRequestBodySkipsKnownLargeBodyWithoutConsuming(t *testing.T) {
	body := strings.Repeat("a", maxLoggedBodyBytes+1)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest("POST", "/api/v1/test", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	got := readRequestBody(c)
	if got != "[请求体过大，已跳过日志记录]" {
		t.Fatalf("readRequestBody() = %q", got)
	}

	remaining, err := io.ReadAll(c.Request.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(remaining) != body {
		t.Fatalf("body was consumed; got %d bytes, want %d", len(remaining), len(body))
	}
}

func TestReadRequestBodyRestoresSmallBody(t *testing.T) {
	body := `{"apiKey":"sk-secret","name":"demo"}`
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest("POST", "/api/v1/test", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	got := readRequestBody(c)
	if got != `{"apiKey":"***","name":"demo"}` {
		t.Fatalf("readRequestBody() = %q", got)
	}

	remaining, err := io.ReadAll(c.Request.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(remaining) != body {
		t.Fatalf("body was not restored; got %q", string(remaining))
	}
}
