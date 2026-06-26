package tools

import (
	"strings"
	"testing"
)

func TestBuildExcelCreateTableSQL_NoSheets(t *testing.T) {
	got := buildExcelCreateTableSQL("tbl", "/tmp/data.xlsx", nil)
	want := `CREATE TABLE "tbl" AS SELECT * FROM read_xlsx('/tmp/data.xlsx', header=true, all_varchar=true)`
	if got != want {
		t.Fatalf("mismatch.\n got: %s\nwant: %s", got, want)
	}
}

func TestBuildExcelCreateTableSQL_SingleSheetTagsSource(t *testing.T) {
	got := buildExcelCreateTableSQL("tbl", "/tmp/data.xlsx", []string{"Sheet1"})

	// Must use read_xlsx (excel extension) with explicit sheet param.
	if !strings.Contains(got, "FROM read_xlsx('/tmp/data.xlsx', sheet = 'Sheet1', header=true, all_varchar=true)") {
		t.Fatalf("expected read_xlsx with sheet param, got: %s", got)
	}
	// Must tag the source sheet name via the synthetic column so downstream
	// SQL behaves consistently between single- and multi-sheet workbooks.
	if !strings.Contains(got, "'Sheet1' AS "+excelSheetNameColumn) {
		t.Fatalf("expected sheet-name column, got: %s", got)
	}
}

func TestBuildExcelCreateTableSQL_MultiSheetUsesUnionAllByName(t *testing.T) {
	got := buildExcelCreateTableSQL("tbl", "/tmp/data.xlsx", []string{"Sheet1", "Sheet2", "报表"})

	// Each sheet must appear as a SELECT reading that specific sheet, and
	// the __sheet_name column must carry its name for per-sheet filtering.
	for _, sheet := range []string{"Sheet1", "Sheet2", "报表"} {
		needleRead := "FROM read_xlsx('/tmp/data.xlsx', sheet = '" + sheet + "', header=true, all_varchar=true)"
		needleTag := "'" + sheet + "' AS " + excelSheetNameColumn
		if !strings.Contains(got, needleRead) {
			t.Fatalf("missing read_xlsx for sheet %q in:\n%s", sheet, got)
		}
		if !strings.Contains(got, needleTag) {
			t.Fatalf("missing __sheet_name tag for sheet %q in:\n%s", sheet, got)
		}
	}

	// Must combine with UNION ALL BY NAME so schema drift between sheets is
	// tolerated.
	if !strings.Contains(got, "UNION ALL BY NAME") {
		t.Fatalf("expected UNION ALL BY NAME in multi-sheet SQL, got:\n%s", got)
	}

	// Exactly N-1 UNIONs for N sheets.
	if strings.Count(got, "UNION ALL BY NAME") != 2 {
		t.Fatalf("expected 2 UNION ALL BY NAME separators, got %d in:\n%s",
			strings.Count(got, "UNION ALL BY NAME"), got)
	}
}

func TestBuildExcelCreateTableSQL_EscapesSingleQuotes(t *testing.T) {
	// Sheet name and file path both contain single quotes, which must be
	// doubled to produce a valid SQL literal.
	sheets := []string{"Jo's data"}
	got := buildExcelCreateTableSQL("tbl", "/tmp/O'Brien/data.xlsx", sheets)

	if !strings.Contains(got, "sheet = 'Jo''s data'") {
		t.Fatalf("sheet name was not escaped, got:\n%s", got)
	}
	if !strings.Contains(got, "read_xlsx('/tmp/O''Brien/data.xlsx'") {
		t.Fatalf("file path was not escaped, got:\n%s", got)
	}
	if !strings.Contains(got, "'Jo''s data' AS "+excelSheetNameColumn) {
		t.Fatalf("sheet-name literal was not escaped, got:\n%s", got)
	}
}

func TestBuildExcelCreateTableSQL_EscapesTableIdentifier(t *testing.T) {
	got := buildExcelCreateTableSQL(`bad"name`, "/tmp/data.xlsx", []string{"Sheet1"})

	if !strings.HasPrefix(got, `CREATE TABLE "bad""name" AS `) {
		t.Fatalf("table identifier was not escaped, got:\n%s", got)
	}
}

func TestBuildCSVCreateTableSQL_EscapesTableIdentifierAndFilePath(t *testing.T) {
	got := buildCSVCreateTableSQL(`bad"name`, "/tmp/O'Brien/data.csv")

	if !strings.HasPrefix(got, `CREATE TABLE "bad""name" AS `) {
		t.Fatalf("table identifier was not escaped, got:\n%s", got)
	}
	if !strings.Contains(got, "read_csv_auto('/tmp/O''Brien/data.csv'") {
		t.Fatalf("file path literal was not escaped, got:\n%s", got)
	}
}

func TestBuildTableSchemaSQL_EscapesTableIdentifier(t *testing.T) {
	table := `bad"name`

	if got, want := buildDescribeTableSQL(table), `DESCRIBE "bad""name"`; got != want {
		t.Fatalf("buildDescribeTableSQL() = %q, want %q", got, want)
	}
	if got, want := buildCountTableSQL(table), `SELECT COUNT(*) FROM "bad""name"`; got != want {
		t.Fatalf("buildCountTableSQL() = %q, want %q", got, want)
	}
}

func TestBuildDropTableSQL_EscapesTableIdentifier(t *testing.T) {
	if got, want := buildDropTableSQL(`bad"name`), `DROP TABLE IF EXISTS "bad""name"`; got != want {
		t.Fatalf("buildDropTableSQL() = %q, want %q", got, want)
	}
}

func TestIsReadOnlyDuckDBQuery(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want bool
	}{
		{name: "select", sql: "SELECT * FROM t", want: true},
		{name: "leading whitespace", sql: " \n\tshow tables", want: true},
		{name: "mixed case describe", sql: "DeScRiBe t", want: true},
		{name: "explain", sql: "EXPLAIN SELECT * FROM t", want: true},
		{name: "pragma", sql: "PRAGMA table_info('t')", want: true},
		{name: "insert", sql: "INSERT INTO t VALUES (1)", want: false},
		{name: "delete", sql: "DELETE FROM t", want: false},
		{name: "drop", sql: "DROP TABLE t", want: false},
		{name: "keyword prefix in identifier", sql: "selection FROM t", want: false},
		{name: "keyword prefix before digit", sql: "select1 FROM t", want: false},
		{name: "keyword prefix before underscore", sql: "show_tables", want: false},
		{name: "empty", sql: "   ", want: false},
		{name: "comment before select remains rejected", sql: "-- comment\nSELECT * FROM t", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isReadOnlyDuckDBQuery(tt.sql); got != tt.want {
				t.Fatalf("isReadOnlyDuckDBQuery(%q) = %v, want %v", tt.sql, got, tt.want)
			}
		})
	}
}

func TestSqlSingleQuoteEscape(t *testing.T) {
	cases := map[string]string{
		"":               "",
		"no_quote":       "no_quote",
		"a'b":            "a''b",
		"''":             "''''",
		"mix'ed'quote":   "mix''ed''quote",
		"中文 with 'quote": "中文 with ''quote",
	}
	for in, want := range cases {
		if got := sqlSingleQuoteEscape(in); got != want {
			t.Errorf("sqlSingleQuoteEscape(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSqlIdentifierEscape(t *testing.T) {
	cases := map[string]string{
		"":             "",
		"plain":        "plain",
		`with"quote`:   `with""quote`,
		`already""two`: `already""""two`,
	}
	for in, want := range cases {
		if got := sqlIdentifierEscape(in); got != want {
			t.Errorf("sqlIdentifierEscape(%q) = %q, want %q", in, got, want)
		}
	}
}
