package gormx

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aveyuan/vbasedata/v2/internal/testenv"
	mysqldriver "github.com/go-sql-driver/mysql"
	pgconn "github.com/jackc/pgx/v5/pgconn"
	glogger "gorm.io/gorm/logger"
)

func TestQuoteMySQLIdent(t *testing.T) {
	cases := map[string]string{
		"db":    "`db`",
		"my`db": "`my``db`",
		"a`b`c": "`a``b``c`",
		"":      "``",
	}
	for in, want := range cases {
		if got := quoteMySQLIdent(in); got != want {
			t.Errorf("quoteMySQLIdent(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestQuotePGIdent(t *testing.T) {
	cases := map[string]string{
		"db":    `"db"`,
		`my"db`: `"my""db"`,
		`a"b"c`: `"a""b""c"`,
		"":      `""`,
	}
	for in, want := range cases {
		if got := quotePGIdent(in); got != want {
			t.Errorf("quotePGIdent(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBuildPGDsn(t *testing.T) {
	const base = "host=h user=u password=p dbname=d port=5432 sslmode=disable"

	t.Run("empty tz omits TimeZone", func(t *testing.T) {
		got := buildPGDsn("h", "5432", "u", "p", "d", "disable", "")
		if got != base {
			t.Errorf("got %q, want %q", got, base)
		}
	})

	t.Run("local tz omits TimeZone", func(t *testing.T) {
		got := buildPGDsn("h", "5432", "u", "p", "d", "disable", "local")
		if got != base {
			t.Errorf("got %q, want %q", got, base)
		}
		if got := buildPGDsn("h", "5432", "u", "p", "d", "disable", "Local"); got != base {
			t.Errorf("Local: got %q, want %q", got, base)
		}
	})

	t.Run("explicit tz appended", func(t *testing.T) {
		got := buildPGDsn("h", "5432", "u", "p", "d", "disable", "Asia/Shanghai")
		want := base + " TimeZone=Asia/Shanghai"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("special characters are quoted and escaped", func(t *testing.T) {
		got := buildPGDsn("h", "5432", "u ser", `p'w\d sslmode=disable`, "my db", "disable", "")
		want := `host=h user='u ser' password='p\'w\\d sslmode=disable' dbname='my db' port=5432 sslmode=disable`
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("empty password is quoted", func(t *testing.T) {
		got := buildPGDsn("h", "5432", "u", "", "d", "disable", "")
		want := "host=h user=u password='' dbname=d port=5432 sslmode=disable"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

func TestBuildMySQLDSNAllowsNativePasswords(t *testing.T) {
	got := buildMySQLDSN(&Config{
		Username: "user",
		Password: "pass",
		Address:  "127.0.0.1:3306",
	}, "db")
	if !strings.Contains(got, "allowNativePasswords=1") {
		t.Fatalf("buildMySQLDSN() = %q, missing native password option", got)
	}
}

func TestParseLogLevel(t *testing.T) {
	cases := map[string]glogger.LogLevel{
		"silent": glogger.Silent,
		"error":  glogger.Error,
		"warn":   glogger.Warn,
		"info":   glogger.Info,
		"INFO":   glogger.Info,
		" warn ": glogger.Warn,
		"":       glogger.Warn,
		"bogus":  glogger.Warn,
	}
	for in, want := range cases {
		if got := parseLogLevel(in); got != want {
			t.Errorf("parseLogLevel(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestIsMySQLUnknownDatabaseErr(t *testing.T) {
	if !isMySQLUnknownDatabaseErr(&mysqldriver.MySQLError{Number: 1049}) {
		t.Error("expected true for MySQL error 1049")
	}
	if isMySQLUnknownDatabaseErr(&mysqldriver.MySQLError{Number: 1234}) {
		t.Error("expected false for unrelated MySQL error")
	}
	if isMySQLUnknownDatabaseErr(errors.New("boom")) {
		t.Error("expected false for non-MySQL error")
	}
	if isMySQLUnknownDatabaseErr(nil) {
		t.Error("expected false for nil error")
	}
}

func TestIsPGDatabaseDoesNotExistErr(t *testing.T) {
	if !isPGDatabaseDoesNotExistErr(&pgconn.PgError{Code: "3D000"}) {
		t.Error("expected true for PG SQLSTATE 3D000")
	}
	if !isPGDatabaseDoesNotExistErr(errors.New(`database "x" does not exist`)) {
		t.Error("expected true for message containing database and does not exist")
	}
	if isPGDatabaseDoesNotExistErr(&pgconn.PgError{Code: "42P01"}) {
		t.Error("expected false for unrelated PG code")
	}
	if isPGDatabaseDoesNotExistErr(errors.New("connection refused")) {
		t.Error("expected false for unrelated error")
	}
	if isPGDatabaseDoesNotExistErr(errors.New(`role "x" does not exist`)) {
		t.Error("expected false for role does not exist")
	}
	if isPGDatabaseDoesNotExistErr(nil) {
		t.Error("expected false for nil error")
	}
}

func TestIsPGDatabaseAlreadyExistsErr(t *testing.T) {
	if !isPGDatabaseAlreadyExistsErr(&pgconn.PgError{Code: "42P04"}) {
		t.Error("expected true for PG SQLSTATE 42P04")
	}
	if !isPGDatabaseAlreadyExistsErr(&pgconn.PgError{Code: "23505"}) {
		t.Error("expected true for PG SQLSTATE 23505")
	}
	if isPGDatabaseAlreadyExistsErr(&pgconn.PgError{Code: "3D000"}) {
		t.Error("expected false for unrelated PG code")
	}
	if isPGDatabaseAlreadyExistsErr(nil) {
		t.Error("expected false for nil error")
	}
}

func TestBuildSQLiteDSN(t *testing.T) {
	if got := buildSQLiteDSN(":memory:"); got != ":memory:" {
		t.Errorf("buildSQLiteDSN(:memory:) = %q, want :memory:", got)
	}
	got := buildSQLiteDSN("/tmp/test.db")
	if !strings.Contains(got, "_pragma=busy_timeout(5000)") || !strings.Contains(got, "_pragma=journal_mode(WAL)") {
		t.Errorf("buildSQLiteDSN file = %q, missing default pragmas", got)
	}
	custom := buildSQLiteDSN("/tmp/test.db?_pragma=busy_timeout(1000)&_pragma=journal_mode(DELETE)")
	if custom != "/tmp/test.db?_pragma=busy_timeout(1000)&_pragma=journal_mode(DELETE)" {
		t.Errorf("buildSQLiteDSN should preserve explicit pragmas, got %q", custom)
	}
}

func TestNew_SQLiteMemorySingleConn(t *testing.T) {
	db, closeFn, err := New(&Config{
		Type:   "sqlite",
		DBPath: ":memory:",
	}, testenv.DiscardLogger())
	if err != nil {
		t.Fatalf("New sqlite memory: %v", err)
	}
	defer closeFn()

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB(): %v", err)
	}
	if stats := sqlDB.Stats(); stats.MaxOpenConnections != 1 {
		t.Errorf("memory sqlite MaxOpenConnections = %d, want 1", stats.MaxOpenConnections)
	}
}

func TestNew_TablePrefix(t *testing.T) {
	db, closeFn, err := New(&Config{
		Type:        "sqlite",
		DBPath:      ":memory:",
		TablePrefix: "vb_",
	}, testenv.DiscardLogger())
	if err != nil {
		t.Fatalf("New sqlite prefix: %v", err)
	}
	defer closeFn()

	if got := db.NamingStrategy.TableName("user"); got != "vb_user" {
		t.Errorf("TableName(user) = %q, want vb_user", got)
	}
}

func TestNew_DoesNotMutateInputConfig(t *testing.T) {
	c := &Config{
		Type:   " SQLITE ",
		DBPath: filepath.Join(t.TempDir(), "immutable.db"),
	}
	_, closeFn, err := New(c, testenv.DiscardLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer closeFn()

	if c.Conns != nil || c.LogConfig != nil || c.Type != " SQLITE " {
		t.Errorf("New mutated caller config: %+v", c)
	}
}

func TestSystemTimeZoneName(t *testing.T) {
	t.Run("TZ env wins", func(t *testing.T) {
		t.Setenv("TZ", "Asia/Tokyo")
		if got := systemTimeZoneName(); got != "Asia/Tokyo" {
			t.Errorf("got %q, want Asia/Tokyo", got)
		}
	})
	t.Run("never empty", func(t *testing.T) {
		t.Setenv("TZ", "")
		if got := systemTimeZoneName(); strings.TrimSpace(got) == "" {
			t.Error("systemTimeZoneName returned empty")
		}
	})
}

func TestNew_NilAndInvalidConfig(t *testing.T) {
	if _, _, err := New(nil, testenv.DiscardLogger()); err == nil {
		t.Error("expected error for nil config")
	}
	cases := []Config{
		{Type: "mysql"},
		{Type: "postgres", Address: "127.0.0.1:5432"},
		{Type: "unknown"},
	}
	for _, cfg := range cases {
		if _, _, err := New(&cfg, testenv.DiscardLogger()); err == nil {
			t.Errorf("New(%+v) returned nil error", cfg)
		}
	}
}
