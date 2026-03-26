# gormschema

`gormschema` is a GORM plugin for PostgreSQL schema routing.

It automatically prefixes table names with schema names based on model metadata, runtime context, or explicit configuration.

## Features

- Auto-apply schema prefixes for `Query`, `Create`, `Update`, `Delete`, `Row`, and `Raw` callbacks
- Support model-level schema declaration via `SchemaTabler`
- Support type-based mapping via `Config.SchemaMap`
- Support global fallback with `Config.DefaultSchema`
- Support per-request override via `WithSchema(ctx, schema)` and `WithSchemaScope(schema)`
- Includes `AutoMigrate` helper for schema-aware migrations

## Install

```bash
go get pkg.blksails.net/gormschema
```

## Quick Start

```go
package main

import (
	"gorm.io/gorm"

	"pkg.blksails.net/gormschema"
)

type FloralSpace struct {
	ID   int64
	Name string
}

func (FloralSpace) TableName() string  { return "spaces" }
func (FloralSpace) SchemaName() string { return "floral" }

func setup(db *gorm.DB) error {
	return db.Use(gormschema.New())
}
```

With this setup, queries for `FloralSpace` target `floral.spaces`.

## Configuration

```go
plugin := gormschema.New(gormschema.Config{
	DefaultSchema: "tenant_a",
	SchemaMap: map[reflect.Type]string{
		reflect.TypeOf(WxworkContact{}): "wxwork",
	},
})
if err := db.Use(plugin); err != nil {
	panic(err)
}
```

## Schema Resolution Priority

`gormschema` resolves schema in this order:

1. Context override (`WithSchema`)
2. Model implements `SchemaTabler`
3. `Config.SchemaMap`
4. `Config.DefaultSchema`

`public` and empty schema values are treated as no prefix.

## Context Override

```go
ctx := gormschema.WithSchema(context.Background(), "tenant_b")
err := db.WithContext(ctx).Find(&spaces).Error
```

Or with a scope:

```go
err := db.Scopes(gormschema.WithSchemaScope("tenant_b")).Find(&spaces).Error
```

## AutoMigrate

GORM `AutoMigrate` does not go through normal query callbacks.  
Use the plugin helper when you need schema-aware migrations:

```go
plugin := gormschema.New(gormschema.Config{DefaultSchema: "tenant_a"})
_ = db.Use(plugin)

if err := plugin.AutoMigrate(db, &FloralSpace{}, &WxworkContact{}); err != nil {
	panic(err)
}
```

For non-public schemas, `AutoMigrate` will create schema first with `CREATE SCHEMA IF NOT EXISTS`.

## Testing

```bash
go test ./...
```

