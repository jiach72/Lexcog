//go:build !cgo

package utils

import (
	"errors"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

var errPgQueryParserUnavailable = errors.New("pg_query parser requires cgo; enable CGO_ENABLED=1 to parse SQL")

func parsePgQuery(sql string) (*pg_query.ParseResult, error) {
	return nil, errPgQueryParserUnavailable
}

func deparsePgQuery(result *pg_query.ParseResult) (string, error) {
	return "", errPgQueryParserUnavailable
}
