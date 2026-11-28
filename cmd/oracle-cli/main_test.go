package main

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"testing"
)

func TestOraclePasswordDoesNotUsePostgresPassword(t *testing.T) {
	t.Setenv("ORACLE_PASSWORD", "")
	t.Setenv("PGPASSWORD", "postgres-password")
	err := run([]string{"-U", "app", "-d", "XEPDB1"}, bytes.NewReader(nil), io.Discard, io.Discard)
	if err == nil || err.Error() != "set ORACLE_PASSWORD" {
		t.Fatalf("run without ORACLE_PASSWORD: %v", err)
	}
}

func TestSplitSQL(t *testing.T) {
	statements, rest := splitSQL("select 'a;''b' from dual; -- ignored ;\nselect 2 /* ; */ from dual; select 3")
	want := []string{"select 'a;''b' from dual", "-- ignored ;\nselect 2 /* ; */ from dual"}
	if !reflect.DeepEqual(statements, want) || rest != " select 3" {
		t.Fatalf("statements = %#v, rest = %q", statements, rest)
	}
}

func TestIsPLSQL(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want bool
	}{
		{"BEGIN NULL; END;", true},
		{"CREATE OR REPLACE PROCEDURE p AS BEGIN NULL; END;", true},
		{"CREATE TABLE t (type VARCHAR2(20))", false},
		{"-- comment\nBEGIN NULL; END;", true},
		{"SELECT 1 FROM dual", false},
	} {
		if got := isPLSQL(tc.sql); got != tc.want {
			t.Errorf("isPLSQL(%q) = %v, want %v", tc.sql, got, tc.want)
		}
	}
}

func TestTrimLeadingComments(t *testing.T) {
	if got := trimLeadingComments("-- hello\n/* note */ SELECT 1 FROM dual"); got != "SELECT 1 FROM dual" {
		t.Fatalf("got %q", got)
	}
}

func TestCSVOutput(t *testing.T) {
	sql.Register("csv-test", csvTestDriver{})
	db, err := sql.Open("csv-test", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var out bytes.Buffer
	if err := execute(db, "SELECT * FROM dual", &out, true); err != nil {
		t.Fatal(err)
	}
	want := "NAME,OPTIONAL,N\n\"a,\"\"b\"\"\nline\",,3\n"
	if out.String() != want {
		t.Fatalf("CSV = %q, want %q", out.String(), want)
	}
	out.Reset()
	if err := execute(db, "DELETE FROM t", &out, true); err != nil || out.Len() != 0 {
		t.Fatalf("non-query CSV output = %q, err = %v", out.String(), err)
	}
}

type csvTestDriver struct{}

func (csvTestDriver) Open(string) (driver.Conn, error) { return csvTestConn{}, nil }

type csvTestConn struct{}

func (csvTestConn) Prepare(string) (driver.Stmt, error) { return csvTestStmt{}, nil }
func (csvTestConn) Close() error                        { return nil }
func (csvTestConn) Begin() (driver.Tx, error)           { return nil, errors.New("unused") }

type csvTestStmt struct{}

func (csvTestStmt) Close() error  { return nil }
func (csvTestStmt) NumInput() int { return 0 }
func (csvTestStmt) Exec([]driver.Value) (driver.Result, error) {
	return driver.RowsAffected(1), nil
}
func (csvTestStmt) Query([]driver.Value) (driver.Rows, error) { return &csvTestRows{}, nil }

type csvTestRows struct{ read bool }

func (csvTestRows) Columns() []string { return []string{"NAME", "OPTIONAL", "N"} }
func (csvTestRows) Close() error      { return nil }
func (r *csvTestRows) Next(dest []driver.Value) error {
	if r.read {
		return io.EOF
	}
	r.read = true
	dest[0], dest[1], dest[2] = []byte("a,\"b\"\nline"), nil, int64(3)
	return nil
}
