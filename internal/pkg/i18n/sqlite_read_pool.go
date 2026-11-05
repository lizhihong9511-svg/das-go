package i18n

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

const defaultSQLiteReadConnections = 4

// sqliteReadPool is owned by the engine. The separately supplied writer remains
// owned by the data source manager (or the caller of New in isolated tests).
type sqliteReadPool struct {
	db          *gorm.DB
	sql         *sql.DB
	connections int
	close       sync.Once
}

// sqliteReaderConnector observes real physical opens, including replacements.
// Driver.Open applies the DSN PRAGMAs before the connection can enter the pool.
type sqliteReaderConnector struct {
	driver driver.Driver
	dsn    string
	engine *Engine
}

func (c *sqliteReaderConnector) Driver() driver.Driver { return c.driver }

func (c *sqliteReaderConnector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	started := time.Now()
	c.engine.storageMetrics.connectionInitCount.Add(1)
	connection, err := c.driver.Open(c.dsn)
	if err == nil {
		if contextErr := ctx.Err(); contextErr != nil {
			_ = connection.Close()
			connection, err = nil, contextErr
		}
	}
	c.engine.storageMetrics.connectionInitNanos.Add(uint64(time.Since(started)))
	if err != nil {
		c.engine.storageMetrics.connectionInitErrors.Add(1)
	}
	return connection, err
}

// ConfigureSQLiteReadPool must run before Start or serving requests. It opens a
// read-only pool on the writer's existing WAL file; it never creates a database,
// migrates tables, changes the writer's settings, or takes ownership of it.
func (e *Engine) ConfigureSQLiteReadPool(connections int) error {
	e.lifeMu.Lock()
	defer e.lifeMu.Unlock()
	if e.closed || e.readPool != nil {
		return fmt.Errorf("i18n SQLite read pool already configured or engine closed")
	}
	if connections < 1 || connections > 16 {
		return fmt.Errorf("i18n.sqlite.read-pool.connections must be between 1 and 16")
	}
	if e.db == nil || e.db.Dialector.Name() != "sqlite" {
		return fmt.Errorf("i18n SQLite read pool requires a persistent SQLite writer")
	}
	writer, err := e.db.DB()
	if err != nil {
		return fmt.Errorf("inspect i18n SQLite writer: %w", err)
	}
	if writer.Stats().MaxOpenConnections != 1 {
		return fmt.Errorf("i18n SQLite read pool requires exactly one writer connection")
	}
	ctx, cancel := context.WithTimeout(e.ctx, 2*time.Second)
	defer cancel()
	var files []struct{ Name, File string }
	if err := e.db.WithContext(ctx).Raw("PRAGMA database_list").Scan(&files).Error; err != nil {
		return fmt.Errorf("inspect i18n SQLite writer file: %w", err)
	}
	var path string
	for _, file := range files {
		if file.Name == "main" {
			path = file.File
			break
		}
	}
	if path == "" {
		return fmt.Errorf("i18n SQLite read pool requires a persistent main database file")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("inspect i18n SQLite writer file: expected regular file (%v)", err)
	}
	var journal string
	if err := e.db.WithContext(ctx).Raw("PRAGMA journal_mode").Scan(&journal).Error; err != nil {
		return fmt.Errorf("inspect i18n SQLite writer journal: %w", err)
	}
	if !strings.EqualFold(journal, "wal") {
		return fmt.Errorf("i18n SQLite read pool requires WAL; writer journal is %q", journal)
	}
	fileURL := url.URL{Scheme: "file", Path: filepath.ToSlash(path), OmitHost: true}
	query := fileURL.Query()
	query.Set("mode", "ro")
	// go-sqlite applies every _pragma when opening each physical connection,
	// including replacement connections created after an idle connection dies.
	query.Add("_pragma", "busy_timeout(25)")
	query.Add("_pragma", "query_only(1)")
	fileURL.RawQuery = query.Encode()
	readerSQL := sql.OpenDB(&sqliteReaderConnector{driver: writer.Driver(), dsn: fileURL.String(), engine: e})
	readerSQL.SetMaxOpenConns(connections)
	readerSQL.SetMaxIdleConns(connections)
	readerSQL.SetConnMaxLifetime(0)
	readerSQL.SetConnMaxIdleTime(0)
	pool := &sqliteReadPool{sql: readerSQL, connections: connections}
	success := false
	defer func() {
		if !success {
			pool.close.Do(func() { _ = readerSQL.Close() })
		}
	}()
	reader, err := gorm.Open(sqlite.Dialector{Conn: readerSQL}, &gorm.Config{
		SkipDefaultTransaction: true,
		Logger:                 e.db.Logger,
		NamingStrategy:         e.db.NamingStrategy,
	})
	if err != nil {
		return fmt.Errorf("initialize i18n SQLite read pool: %w", err)
	}
	pool.db = reader
	if err := pool.warm(ctx, info); err != nil {
		return fmt.Errorf("validate i18n SQLite read pool: %w", err)
	}
	e.readPool = pool
	success = true
	return nil
}

func (e *Engine) configureSQLiteReadPool(connections int) error {
	return e.ConfigureSQLiteReadPool(connections)
}

// Hold every borrowed connection until all have been checked, so warm-up cannot
// repeatedly validate the same physical connection and leave others unchecked.
func (p *sqliteReadPool) warm(ctx context.Context, expected os.FileInfo) error {
	borrowed := make([]*sql.Conn, 0, p.connections)
	defer func() {
		for _, connection := range borrowed {
			_ = connection.Close()
		}
	}()
	for index := 0; index < p.connections; index++ {
		connection, err := p.sql.Conn(ctx)
		if err != nil {
			return err
		}
		borrowed = append(borrowed, connection)
		var journal string
		var queryOnly, busyTimeout int
		if err := connection.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal); err != nil {
			return err
		}
		if err := connection.QueryRowContext(ctx, "PRAGMA query_only").Scan(&queryOnly); err != nil {
			return err
		}
		if err := connection.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
			return err
		}
		if !strings.EqualFold(journal, "wal") || queryOnly != 1 || busyTimeout != 25 {
			return fmt.Errorf("reader %d has unexpected settings: journal=%s query_only=%d busy_timeout=%d", index, journal, queryOnly, busyTimeout)
		}
		rows, err := connection.QueryContext(ctx, "PRAGMA database_list")
		if err != nil {
			return err
		}
		var actual string
		for rows.Next() {
			var sequence int
			var name, path string
			if err = rows.Scan(&sequence, &name, &path); err != nil {
				break
			}
			if name == "main" {
				actual = path
			}
		}
		rowErr := rows.Err()
		_ = rows.Close()
		if err != nil {
			return err
		}
		if rowErr != nil {
			return rowErr
		}
		actualInfo, err := os.Stat(actual)
		if err != nil || !os.SameFile(expected, actualInfo) {
			return fmt.Errorf("reader %d does not refer to the writer's database file (%v)", index, err)
		}
	}
	return ctx.Err()
}

func (e *Engine) closeSQLiteReadPool() {
	if pool := e.readPool; pool != nil {
		pool.close.Do(func() { _ = pool.sql.Close() })
	}
}
