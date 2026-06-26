//go:build !cgo

package container

import (
	"strings"
	"testing"
)

func TestNoCGODependenciesReturnExplicitErrors(t *testing.T) {
	if err := enableSQLiteVec(); err == nil || !strings.Contains(err.Error(), "requires sqlite-vec cgo bindings") {
		t.Fatalf("enableSQLiteVec() error = %v, want sqlite-vec cgo guidance", err)
	}

	db, err := NewDuckDB()
	if err == nil {
		if db != nil {
			_ = db.Close()
		}
		t.Fatal("NewDuckDB() error = nil, want cgo guidance")
	}
	if !strings.Contains(err.Error(), "duckdb requires cgo") {
		t.Fatalf("NewDuckDB() error = %v, want duckdb cgo guidance", err)
	}
}
