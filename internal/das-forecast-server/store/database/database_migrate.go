// @File database_migrate.go
// @Description forecast 数据源表结构迁移
// @Author  wuhanqin

package database

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/flywayschemahistory"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"gorm.io/gorm"
)

// migrateDatabase 执行 forecast 库的表迁移
// 当前 forecast-server 仅持有 forecast_model 一张表；
// 后续接入其他实体时在此处追加 AutoMigrate 注册。
func migrateDatabase(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&flywayschemahistory.FlywaySchemaHistory{},
		&tbaseforecastmodel.TBaseForecastModel{},
	); err != nil {
		return err
	}
	return nil
}
