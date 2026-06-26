package middleware

import "testing"

func TestLexPublicRoutesBypassAuth(t *testing.T) {
	if !isNoAuthAPI("/api/v1/lex/plans/public", "GET") {
		t.Fatalf("public plans route must bypass auth")
	}
	if !isNoAuthAPI("/api/v1/lex/leads", "POST") {
		t.Fatalf("lead submission route must bypass auth")
	}
	if isNoAuthAPI("/api/v1/lex/admin/leads", "GET") {
		t.Fatalf("admin leads route must require auth")
	}
}
