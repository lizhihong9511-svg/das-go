package datasource

import "gorm.io/gorm"

// MigrationOption adds opt-in behavior without changing existing callers.
type MigrationOption func(*MultiDataSourceMigrationManager)

// WithTransactionStep runs after this version's SQL, before its success ledger.
// Both writes share the same transaction. The callback must only use tx.
func WithTransactionStep(source, version string, step func(tx *gorm.DB) error) MigrationOption {
	return func(m *MultiDataSourceMigrationManager) {
		if m.steps == nil {
			m.steps = make(map[string]func(*gorm.DB) error)
		}
		m.steps[source+":"+version] = step
	}
}

// WithFailFast prevents subsequent versions/data sources from running on failure.
func WithFailFast() MigrationOption {
	return func(m *MultiDataSourceMigrationManager) { m.failFast = true }
}

type seedSelection struct{ dialect, language string }

// WithMigrationLanguage selects the database type and language for a source.
func WithMigrationLanguage(source, dialect, language string) MigrationOption {
	return func(m *MultiDataSourceMigrationManager) {
		if m.languages == nil {
			m.languages = map[string]seedSelection{}
		}
		m.languages[source] = seedSelection{dialect, language}
	}
}
