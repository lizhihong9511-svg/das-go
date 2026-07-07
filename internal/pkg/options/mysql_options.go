// @File
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package options

import (
	"time"

	"gorm.io/gorm"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/db"
)

// MySQLOptions 定义关系型数据库配置
type MySQLOptions struct {
	Name                  string          `json:"name" mapstructure:"name"`
	DatabaseType          db.DatabaseType `json:"database-type"                      mapstructure:"database-type"`
	Host                  string          `json:"host,omitempty"                     mapstructure:"host"`
	Username              string          `json:"username,omitempty"                 mapstructure:"username"`
	Password              string          `json:"-"                                  mapstructure:"password"`
	Database              string          `json:"database"                           mapstructure:"database"`
	MaxIdleConnections    int             `json:"max-idle-connections,omitempty"     mapstructure:"max-idle-connections"`
	MaxOpenConnections    int             `json:"max-open-connections,omitempty"     mapstructure:"max-open-connections"`
	MaxConnectionLifeTime time.Duration   `json:"max-connection-life-time,omitempty" mapstructure:"max-connection-life-time"`
	LogLevel              int             `json:"log-level"                          mapstructure:"log-level"`
	AutoMigrate           bool            `json:"auto-migrate" mapstructure:"auto-migrate"`
	SqlMigrate            bool            `json:"sql-migrate"                      mapstructure:"sql-migrate"`
	// AutoMigrate           bool            `json:"auto-migrate,omitempty"             mapstructure:"auto-migrate"`

	// 季度DB专用配置（当 name="quarterly" 时使用）
	DatabasePrefix string `json:"database-prefix,omitempty" mapstructure:"database-prefix"`  // DB文件名前缀
	DbPastYears    int    `json:"db-past-years,omitempty"    mapstructure:"db-past-years"`   // 加载过去N年
	DbFutureYears  int    `json:"db-future-years,omitempty"  mapstructure:"db-future-years"` // 预创建未来N年
}

// NewMySQLOptions create a `zero` value instance.
func NewMySQLOptions() *MySQLOptions {
	return &MySQLOptions{
		DatabaseType:          db.MySQL,
		Host:                  "127.0.0.1:3306",
		Username:              "",
		Password:              "",
		Database:              "",
		MaxIdleConnections:    100,
		MaxOpenConnections:    100,
		MaxConnectionLifeTime: time.Duration(10) * time.Second,
		LogLevel:              1, // Silent
	}
}

// Validate verifies flags passed to MySQLOptions.
func (o *MySQLOptions) Validate() []error {
	errs := []error{}

	return errs
}

// NewClient create database store with the given config.
func (o *MySQLOptions) NewClient() (*gorm.DB, error) {
	opts := &db.Options{
		DatabaseType:          o.DatabaseType,
		Host:                  o.Host,
		Username:              o.Username,
		Password:              o.Password,
		Database:              o.Database,
		MaxIdleConnections:    o.MaxIdleConnections,
		MaxOpenConnections:    o.MaxOpenConnections,
		MaxConnectionLifeTime: o.MaxConnectionLifeTime,
		LogLevel:              o.LogLevel,
	}

	return db.New(opts)
}
