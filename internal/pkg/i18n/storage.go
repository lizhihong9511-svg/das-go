package i18n

import (
	"context"
	"database/sql/driver"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
)

// Only the controlled benchmark sets this key to compare PRAGMA setup on the
// same reader pool. Production requests use settings applied by Driver.Open.
type sqliteReadCompatContextKey struct{}

// Only response lookups use the optional dedicated read pool. Authoritative
// model rechecks and all write paths keep using translationConnection.
func (e *Engine) readTranslationConnection(ctx context.Context, fn func(*gorm.DB) error) error {
	compat := true
	db := e.db
	if e.readPool != nil {
		db = e.readPool.db
		compat, _ = ctx.Value(sqliteReadCompatContextKey{}).(bool)
	}
	return e.storageConnection(ctx, db, "response", compat, fn)
}

// SQLite's busy handler can outlive a context deadline. Borrow one exclusive
// pool connection and cap its lock wait for this operation only, restoring the
// original value before it returns to the business connection pool.
func (e *Engine) translationConnection(ctx context.Context, fn func(*gorm.DB) error) error {
	return e.storageConnection(ctx, e.db, "writer", true, fn)
}

func (e *Engine) storageConnection(ctx context.Context, db *gorm.DB, purpose string, compat bool, fn func(*gorm.DB) error) (result error) {
	if db.Dialector.Name() != "sqlite" {
		return fn(db.WithContext(ctx))
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	started := time.Now()
	connection, err := pool.Conn(ctx)
	e.recordStorageStage(ctx, purpose, "acquire", started, err)
	if err != nil {
		return err
	}
	defer connection.Close()
	fresh := func(ctx context.Context) *gorm.DB {
		session := db.Session(&gorm.Session{NewDB: true, Context: ctx})
		session.Statement.ConnPool = connection
		return session
	}
	if compat {
		var original int
		started := time.Now()
		err := fresh(ctx).Raw("PRAGMA busy_timeout").Scan(&original).Error
		e.recordStorageStage(ctx, purpose, "setup", started, err)
		if err != nil {
			return err
		}
		waitMs := int64(25)
		if deadline, ok := ctx.Deadline(); ok {
			left := time.Until(deadline).Milliseconds()
			if left <= 0 {
				return context.DeadlineExceeded
			}
			if left < waitMs {
				waitMs = left
			}
		}
		started = time.Now()
		err = fresh(ctx).Exec(fmt.Sprintf("PRAGMA busy_timeout=%d", waitMs)).Error
		e.recordStorageStage(ctx, purpose, "setup", started, err)
		if err != nil {
			return err
		}
		defer func() {
			restoreCtx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			started := time.Now()
			err := fresh(restoreCtx).Exec(fmt.Sprintf("PRAGMA busy_timeout=%d", original)).Error
			e.recordStorageStage(ctx, purpose, "setup", started, err)
			if err != nil {
				// A connection with an unknown session setting must not be reused by
				// business queries. database/sql discards it on ErrBadConn.
				_ = connection.Raw(func(any) error { return driver.ErrBadConn })
				// The callback may already have committed. Never turn a committed
				// operation into a failure/retry because session cleanup failed.
				log.Printf("国际化数据库连接清理失败，已丢弃连接；error=%v", err)
			}
		}()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(fresh(ctx))
}
