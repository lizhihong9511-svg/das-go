package seedinit

import (
	"database/sql"
	"fmt"
	dameng "github.com/godoes/gorm-dameng"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// The lock session is independent of the business pool so a one-connection
// pool can still run schema changes and the per-version transactions.
func lockServer(db *gorm.DB) (func(), error) {
	switch d := db.Dialector.(type) {
	case *mysql.Dialector:
		lockDB, err := sql.Open(d.DriverName, d.DSN)
		if err != nil {
			return nil, err
		}
		var acquired int
		if err = lockDB.QueryRow("SELECT GET_LOCK(SHA2(CONCAT('das-seed:', DATABASE()), 256), 0)").Scan(&acquired); err != nil || acquired != 1 {
			lockDB.Close()
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("another initializer holds the database lock")
		}
		return func() { lockDB.Close() }, nil
	case *dameng.Dialector:
		lockDB, err := sql.Open(d.DriverName, d.DSN)
		if err != nil {
			return nil, err
		}
		// DM still takes a table lock for CREATE TABLE IF NOT EXISTS. Skip
		// the DDL when the table is present so contenders reach NOWAIT.
		if !db.Migrator().HasTable("seed_initialization_lock") {
			if _, err = lockDB.Exec(`CREATE TABLE IF NOT EXISTS "seed_initialization_lock" ("id" INT PRIMARY KEY)`); err != nil {
				lockDB.Close()
				return nil, err
			}
		}
		tx, err := lockDB.Begin()
		if err != nil {
			lockDB.Close()
			return nil, err
		}
		if _, err = tx.Exec(`LOCK TABLE "seed_initialization_lock" IN EXCLUSIVE MODE NOWAIT`); err != nil {
			tx.Rollback()
			lockDB.Close()
			return nil, err
		}
		return func() { tx.Rollback(); lockDB.Close() }, nil
	default:
		return nil, fmt.Errorf("unsupported seed lock driver %q", db.Dialector.Name())
	}
}
