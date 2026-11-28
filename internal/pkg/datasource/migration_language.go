package datasource

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/language"
)

// NormalizeMigrationLanguage validates the directory label. Available languages
// are determined by the SQL scripts in each data source's directories.
func NormalizeMigrationLanguage(lang string) (string, error) {
	if lang == "" {
		return "zh-CN", nil
	}
	if strings.TrimSpace(lang) != lang || strings.ContainsAny(lang, `/\`) || strings.EqualFold(lang, "common") {
		return "", fmt.Errorf("invalid SQL migration language %q", lang)
	}
	tag, err := language.Parse(lang)
	base, _, _ := tag.Raw()
	if err != nil || base.String() == "und" {
		return "", fmt.Errorf("invalid SQL migration language %q", lang)
	}
	return tag.String(), nil
}

// CheckMigrationDialect verifies that a database type and its open connection agree.
func CheckMigrationDialect(source, databaseType, driver string) error {
	if driver == "dm" {
		driver = "dm8"
	}
	if databaseType != driver {
		return fmt.Errorf("seed datasource %s uses %s scripts with a %s connection", source, databaseType, driver)
	}
	return nil
}

// LoadLanguageMigrations selects the common and requested language scripts for one database type.
func LoadLanguageMigrations(files fs.FS, base, source, dialect, lang string) ([]*SQLMigration, error) {
	lang, err := NormalizeMigrationLanguage(lang)
	if err != nil {
		return nil, err
	}
	switch dialect {
	case "sqlite", "mysql", "dm8":
	default:
		return nil, fmt.Errorf("unsupported seed database type %q for %s", dialect, source)
	}
	root := path.Join(base, source, dialect)
	entries, err := fs.ReadDir(files, root)
	if err != nil {
		return nil, fmt.Errorf("migration directory %s: %w", path.Join(root, lang), err)
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".sql") {
			return nil, fmt.Errorf("mixed flat and language SQL layout in %s", root)
		}
	}
	selected := path.Join(root, lang)
	language, err := readMigrationDirectory(files, selected)
	if err != nil {
		return nil, fmt.Errorf("migration directory %s: %w", selected, err)
	}
	if len(language) == 0 {
		return nil, fmt.Errorf("no SQL scripts for %s/%s", root, lang)
	}
	common, err := readMigrationDirectory(files, path.Join(root, "common"))
	if err != nil && !isNotExist(err) {
		return nil, err
	}
	return sortedUniqueMigrations(append(common, language...))
}
func isNotExist(err error) bool { return errors.Is(err, fs.ErrNotExist) }
func readMigrationDirectory(files fs.FS, dir string) ([]*SQLMigration, error) {
	entries, err := fs.ReadDir(files, dir)
	if err != nil {
		return nil, err
	}
	result := []*SQLMigration{}
	parser := &MultiDataSourceMigrationManager{}
	for _, entry := range entries {
		if entry.IsDir() {
			return nil, fmt.Errorf("nested migration directory is not allowed: %s", path.Join(dir, entry.Name()))
		}
		if !strings.HasSuffix(strings.ToLower(entry.Name()), ".sql") {
			continue
		}
		if strings.HasPrefix(entry.Name(), ".") {
			return nil, fmt.Errorf("hidden SQL migration is not allowed: %s", entry.Name())
		}
		migration, err := parser.parseMigrationFile(entry.Name(), path.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		result = append(result, migration)
	}
	return result, nil
}
func numericVersion(v string) ([]uint64, error) {
	parts := strings.Split(v, ".")
	result := make([]uint64, len(parts))
	for i, p := range parts {
		if p == "" {
			return nil, fmt.Errorf("empty version segment")
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return nil, fmt.Errorf("invalid version segment")
			}
		}
		n, err := strconv.ParseUint(p, 10, 64)
		if err != nil {
			return nil, err
		}
		result[i] = n
	}
	return result, nil
}
func compareVersions(a, b string) int {
	x, _ := numericVersion(a)
	y, _ := numericVersion(b)
	n := len(x)
	if len(y) > n {
		n = len(y)
	}
	for i := 0; i < n; i++ {
		var u, v uint64
		if i < len(x) {
			u = x[i]
		}
		if i < len(y) {
			v = y[i]
		}
		if u < v {
			return -1
		}
		if u > v {
			return 1
		}
	}
	return 0
}
func sortedUniqueMigrations(items []*SQLMigration) ([]*SQLMigration, error) {
	sort.Slice(items, func(i, j int) bool { return compareVersions(items[i].Version, items[j].Version) < 0 })
	for i := 1; i < len(items); i++ {
		if compareVersions(items[i-1].Version, items[i].Version) == 0 {
			return nil, fmt.Errorf("duplicate SQL migration version %s: %s and %s", items[i].Version, items[i-1].FilePath, items[i].FilePath)
		}
	}
	return items, nil
}
