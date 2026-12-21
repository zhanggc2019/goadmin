// Package database opens the configured GORM dialect and owns schema upgrades.
package database

import (
	"database/sql"
	"fmt"
	"strings"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	_ "modernc.org/sqlite"
)

func OpenSQLite(dsn string) (*gorm.DB, error) { return Open("sqlite", dsn) }

func Open(driver, dsn string) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch driver {
	case "sqlite", "sqlite3":
		// Use the pure Go driver, including in CGO_ENABLED=0 release builds.
		separator := "?"
		if strings.Contains(dsn, "?") {
			separator = "&"
		}
		dialector = sqlite.Dialector{DriverName: "sqlite", DSN: dsn + separator + "_pragma=foreign_keys(1)"}
	case "postgres", "postgresql":
		dialector = postgres.Open(dsn)
	case "mysql":
		cfg, err := mysqldriver.ParseDSN(dsn)
		if err != nil {
			return nil, fmt.Errorf("invalid MySQL configuration")
		}
		// The repository distinguishes missing rows from idempotent updates.
		cfg.ClientFoundRows = true
		cfg.ParseTime = true
		dialector = mysql.Open(cfg.FormatDSN())
	default:
		return nil, fmt.Errorf("unsupported database driver %q", driver)
	}
	// Never log bound arguments such as password hashes or device codes.
	db, err := gorm.Open(dialector, &gorm.Config{Logger: logger.Default.LogMode(logger.Silent), DisableAutomaticPing: true})
	if err != nil {
		return nil, fmt.Errorf("open %s database: invalid configuration", driver)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err = pool.Ping(); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("connect to %s database: check address and credentials", driver)
	}
	return db, nil
}

func Close(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	return pool.Close()
}

func OpenSQLiteDB(dsn string) (*sql.DB, error) { return sql.Open("sqlite", dsn) }
