package das_dispatch_server

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/database"
	"git.utapp.cn/das-go/internal/pkg/businesslang"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/seedinit"
)

var dispatchSeedBaseline = map[string][]string{"1.0.1": {"t_feeder_impedance"}}

func initializeSQLDatabase() (store.Factory, error) {
	manager := datasource.GetDataSourceManager()
	db, err := manager.GetInstance("dispatch")
	if err != nil {
		return nil, err
	}
	config, err := manager.GetDataSourceConfig("dispatch")
	if err != nil {
		return nil, err
	}
	guard, err := seedinit.New(migrationFS, "migrations", "dispatch", string(config.DatabaseType), businesslang.Current(), dispatchSeedBaseline)
	if err != nil {
		return nil, err
	}
	if err = guard.Prepare(db, config.SqlMigrate, database.MigrationModels()); err != nil {
		return nil, err
	}
	defer guard.Close()
	factory, err := database.GetRDSFactory()
	if err != nil {
		return nil, err
	}
	if err = datasource.RunMigrationsWithFS(migrationFS, "migrations", guard.Options()...); err != nil {
		return nil, err
	}
	if err = guard.Verify(db); err != nil {
		return nil, err
	}
	return factory, nil
}
