package dump

import (
	"path"
	"strings"
)

// MatchGlob reports whether name matches a shell-style glob (including **).
// For MySQL/MariaDB patterns use database.table; Postgres: database.schema.table.
func MatchGlob(pattern, name string) bool {
	pattern = strings.TrimSpace(pattern)
	name = strings.TrimSpace(name)
	if pattern == "" {
		return false
	}
	// path.Match does not support **, so approximate: treat ** as *.
	p := strings.ReplaceAll(pattern, "**", "*")
	ok, err := path.Match(p, name)
	return err == nil && ok
}

// FilterNames returns names that do not match any skip pattern.
func FilterNames(names, skip []string) []string {
	var out []string
	for _, n := range names {
		if MatchesAny(skip, n) {
			continue
		}
		out = append(out, n)
	}
	return out
}

// MatchesAny reports whether name matches any pattern.
func MatchesAny(patterns []string, name string) bool {
	for _, p := range patterns {
		if MatchGlob(p, name) {
			return true
		}
	}
	return false
}

// SkipTableWins: if a table matches skip_tables, it is fully omitted even if
// also listed in skip_table_data.
func ClassifyTable(table string, skipTables, skipTableData []string) (omitAll, schemaOnly bool) {
	if MatchesAny(skipTables, table) {
		return true, false
	}
	if MatchesAny(skipTableData, table) {
		return false, true
	}
	return false, false
}
