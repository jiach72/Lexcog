package database

import (
	"os"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestSQLitePlanRuntimeEntitlementsMigrationPreservesExistingFeatures(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite db: %v", err)
	}
	if err := db.Exec(`
		CREATE TABLE lex_plans (
			code TEXT PRIMARY KEY,
			features TEXT NOT NULL DEFAULT '{}',
			updated_at DATETIME
		);
		INSERT INTO lex_plans (code, features) VALUES
			('lite', '{"custom_flag":true,"support":"custom"}');
	`).Error; err != nil {
		t.Fatalf("seed lex_plans: %v", err)
	}

	sqlBytes, err := os.ReadFile("../../migrations/sqlite/000066_lex_plan_runtime_entitlements.up.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if err := db.Exec(string(sqlBytes)).Error; err != nil {
		t.Fatalf("apply migration: %v", err)
	}

	var features string
	if err := db.Raw("SELECT features FROM lex_plans WHERE code = 'lite'").Scan(&features).Error; err != nil {
		t.Fatalf("read migrated features: %v", err)
	}

	if !jsonContains(t, features, `"custom_flag":true`) {
		t.Fatalf("migration must preserve existing custom feature keys, got %s", features)
	}
	if !jsonContains(t, features, `"model_queue_depth":3`) {
		t.Fatalf("migration must add runtime entitlement keys, got %s", features)
	}
}

func jsonContains(t *testing.T, raw string, fragment string) bool {
	t.Helper()
	return len(raw) >= len(fragment) && contains(raw, fragment)
}

func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
