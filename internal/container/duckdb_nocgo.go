//go:build !cgo

package container

import (
	"database/sql"
	"errors"
)

var errDuckDBRequiresCGO = errors.New("duckdb requires cgo; enable CGO_ENABLED=1")

func openDuckDB() (*sql.DB, error) {
	return nil, errDuckDBRequiresCGO
}
