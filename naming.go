package gormschema

import (
	"strings"

	"gorm.io/gorm/schema"
)

// SchemaNamingStrategy wraps an existing schema.Namer and prepends a PostgreSQL
// schema prefix to table names. This is primarily used for AutoMigrate support,
// since AutoMigrate bypasses plugin callbacks.
type SchemaNamingStrategy struct {
	schema.Namer
	Schema string
}

// TableName returns the schema-qualified table name.
func (ns SchemaNamingStrategy) TableName(str string) string {
	table := ns.Namer.TableName(str)
	if ns.Schema != "" && !strings.Contains(table, ".") {
		return ns.Schema + "." + table
	}
	return table
}
