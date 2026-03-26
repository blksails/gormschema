package gormschema

import (
	"fmt"
	"reflect"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Config holds the plugin configuration.
type Config struct {
	// DefaultSchema applied to all models that don't specify their own.
	// Empty string means no schema prefix (standard public schema behavior).
	DefaultSchema string

	// SchemaMap maps model types to PostgreSQL schema names.
	// Use for third-party models you don't control.
	SchemaMap map[reflect.Type]string
}

// SchemaPlugin is a GORM plugin that automatically prefixes table names
// with PostgreSQL schema names based on model configuration.
type SchemaPlugin struct {
	config Config
}

// New creates a new SchemaPlugin with the given configuration.
func New(config ...Config) *SchemaPlugin {
	var cfg Config
	if len(config) > 0 {
		cfg = config[0]
	}
	return &SchemaPlugin{config: cfg}
}

// Name returns the plugin name.
func (p *SchemaPlugin) Name() string {
	return "gormschema"
}

// Initialize registers the plugin callbacks with GORM.
func (p *SchemaPlugin) Initialize(db *gorm.DB) error {
	cb := func(db *gorm.DB) { p.applySchema(db) }

	type registration struct {
		name string
		reg  func(string, func(*gorm.DB)) error
	}

	registrations := []registration{
		{"gormschema:query", db.Callback().Query().Before("gorm:query").Register},
		{"gormschema:create", db.Callback().Create().Before("gorm:create").Register},
		{"gormschema:update", db.Callback().Update().Before("gorm:update").Register},
		{"gormschema:delete", db.Callback().Delete().Before("gorm:delete").Register},
		{"gormschema:row", db.Callback().Row().Before("gorm:row").Register},
		{"gormschema:raw", db.Callback().Raw().Before("gorm:raw").Register},
	}

	for _, r := range registrations {
		if err := r.reg(r.name, cb); err != nil {
			return err
		}
	}
	return nil
}

// applySchema injects the schema prefix into the statement's table expression.
func (p *SchemaPlugin) applySchema(db *gorm.DB) {
	schemaName := resolveSchema(db, &p.config)
	if schemaName == "" || schemaName == "public" {
		return
	}

	stmt := db.Statement

	// Already has a schema-qualified table name
	if stmt.Table != "" && strings.Contains(stmt.Table, ".") {
		return
	}

	// If TableExpr is already set, check if it's already schema-qualified.
	// GORM sets TableExpr when: db.Table("name") is called, or model has "schema.table" in TableName().
	// In both cases, TableExpr.SQL contains the original unquoted table string.
	if stmt.TableExpr != nil {
		if strings.Contains(stmt.TableExpr.SQL, ".") {
			// Already schema-qualified (e.g., "other_schema.my_table") — don't touch
			return
		}
		if stmt.Table != "" {
			// Simple table name from db.Table("name") — prefix it
			qualifiedTable := schemaName + "." + stmt.Table
			stmt.TableExpr = &clause.Expr{SQL: stmt.Quote(qualifiedTable)}
		}
		return
	}

	// Table is set — prefix it
	if stmt.Table != "" {
		qualifiedTable := schemaName + "." + stmt.Table
		stmt.TableExpr = &clause.Expr{SQL: stmt.Quote(qualifiedTable)}
		return
	}

	// Table is empty but Model/Dest is set — parse first then prefix
	model := stmt.Model
	if model == nil {
		model = stmt.Dest
	}
	if model == nil {
		return
	}
	if err := stmt.Parse(model); err != nil {
		return
	}
	if stmt.Table != "" && !strings.Contains(stmt.Table, ".") {
		qualifiedTable := schemaName + "." + stmt.Table
		stmt.TableExpr = &clause.Expr{SQL: stmt.Quote(qualifiedTable)}
	}
}

// AutoMigrate runs AutoMigrate for each model with the correct schema prefix.
// This is needed because GORM's AutoMigrate bypasses plugin callbacks.
func (p *SchemaPlugin) AutoMigrate(db *gorm.DB, models ...any) error {
	// Group models by schema
	grouped := make(map[string][]any)
	for _, model := range models {
		schema := resolveSchemaForModel(model, &p.config)
		grouped[schema] = append(grouped[schema], model)
	}

	for schema, schemaModels := range grouped {
		if schema != "" && schema != "public" {
			// Ensure schema exists
			if err := db.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", db.Statement.Quote(schema))).Error; err != nil {
				return fmt.Errorf("create schema %q: %w", schema, err)
			}

			// Create session with schema-aware NamingStrategy
			session := db.Session(&gorm.Session{})
			session.Config.NamingStrategy = SchemaNamingStrategy{
				Namer:  db.Config.NamingStrategy,
				Schema: schema,
			}
			if err := session.AutoMigrate(schemaModels...); err != nil {
				return err
			}
		} else {
			if err := db.AutoMigrate(schemaModels...); err != nil {
				return err
			}
		}
	}
	return nil
}

// WithSchemaScope returns a GORM scope that overrides the schema for the query.
func WithSchemaScope(schemaName string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.WithContext(WithSchema(db.Statement.Context, schemaName))
	}
}
