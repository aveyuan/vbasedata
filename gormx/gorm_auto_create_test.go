package gormx

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aveyuan/vbasedata/v2/internal/testenv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestNew_MySQL_AutoCreateDatabase(t *testing.T) {
	testenv.RequireIntegration(t)
	addr, d1 := testenv.EnvDefault("VB_TEST_MYSQL_ADDR", "127.0.0.1:3306")
	user, d2 := testenv.EnvDefault("VB_TEST_MYSQL_USER", "root")
	pass, d3 := testenv.EnvDefault("VB_TEST_MYSQL_PASS", "123456")
	usingDefault := d1 || d2 || d3

	dbName := fmt.Sprintf("vbasedata_test_%d", time.Now().UnixNano())

	adminDsn := fmt.Sprintf("%s:%s@tcp(%s)/?charset=utf8&parseTime=True&loc=Local", user, pass, addr)
	adminDB, err := gorm.Open(mysql.Open(adminDsn), &gorm.Config{})
	if err != nil {
		if usingDefault {
			t.Skipf("mysql is not available at %s with default test credentials: %v", addr, err)
		}
		t.Fatalf("admin mysql open: %v", err)
	}
	dropDB := func() {
		_ = adminDB.Exec("DROP DATABASE IF EXISTS `" + dbName + "`").Error
	}
	dropDB()
	t.Cleanup(dropDB)

	gdb, closeFn, err := New(&Config{
		Type:     "mysql",
		Username: user,
		Password: pass,
		Address:  addr,
		DBName:   dbName,
	}, testenv.DiscardLogger())
	if err != nil {
		t.Fatalf("New mysql: %v", err)
	}
	t.Cleanup(closeFn)

	if err := gdb.Exec("SELECT 1").Error; err != nil {
		t.Fatalf("query auto-created mysql db: %v", err)
	}
}

func TestNew_PG_AutoCreateDatabase(t *testing.T) {
	testenv.RequireIntegration(t)
	addr, d1 := testenv.EnvDefault("VB_TEST_PG_ADDR", "127.0.0.1:5432")
	user, d2 := testenv.EnvDefault("VB_TEST_PG_USER", "postgres")
	pass, d3 := testenv.EnvDefault("VB_TEST_PG_PASS", "123456")
	sslmode := os.Getenv("VB_TEST_PG_SSLMODE")
	tz := os.Getenv("VB_TEST_PG_TIMEZONE")
	usingDefault := d1 || d2 || d3
	if sslmode == "" {
		sslmode = "disable"
	}

	host, port := addr, "5432"
	if h, p, ok := strings.Cut(addr, ":"); ok {
		host = h
		if p != "" {
			port = p
		}
	}

	dbName := fmt.Sprintf("vbasedata_test_%d", time.Now().UnixNano())
	adminDsn := buildPGDsn(host, port, user, pass, "postgres", sslmode, tz)
	adminDB, err := gorm.Open(postgres.Open(adminDsn), &gorm.Config{})
	if err != nil {
		if usingDefault {
			t.Skipf("postgres is not available at %s with default test credentials: %v", addr, err)
		}
		t.Fatalf("admin pg open: %v", err)
	}
	dropDB := func() {
		_ = adminDB.Exec("SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = ?", dbName).Error
		_ = adminDB.Exec(`DROP DATABASE IF EXISTS "` + dbName + `"`).Error
	}
	dropDB()
	t.Cleanup(dropDB)

	gdb, closeFn, err := New(&Config{
		Type:     "pg",
		Username: user,
		Password: pass,
		Address:  addr,
		DBName:   dbName,
		SSLMode:  sslmode,
		TimeZone: tz,
	}, testenv.DiscardLogger())
	if err != nil {
		t.Fatalf("New pg: %v", err)
	}
	t.Cleanup(closeFn)

	if err := gdb.Exec("SELECT 1").Error; err != nil {
		t.Fatalf("query auto-created pg db: %v", err)
	}
}
