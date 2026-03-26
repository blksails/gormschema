# gormschema

`gormschema` 是一个用于 PostgreSQL schema 路由的 GORM 插件。

它会基于模型元信息、运行时上下文或显式配置，自动为表名添加 schema 前缀。

## 功能特性

- 在 `Query`、`Create`、`Update`、`Delete`、`Row`、`Raw` 回调中自动注入 schema 前缀
- 支持通过模型接口 `SchemaTabler` 声明 schema
- 支持通过 `Config.SchemaMap` 按模型类型映射 schema
- 支持通过 `Config.DefaultSchema` 设置默认 schema
- 支持通过 `WithSchema(ctx, schema)` 和 `WithSchemaScope(schema)` 做请求级覆盖
- 提供 `AutoMigrate` 辅助方法，支持按 schema 迁移

## 安装

```bash
go get pkg.blksails.net/gormschema
```

## 快速开始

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

在该配置下，对 `FloralSpace` 的查询会访问 `floral.spaces`。

## 配置示例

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

## Schema 解析优先级

`gormschema` 按以下顺序解析 schema：

1. 上下文覆盖（`WithSchema`）
2. 模型实现 `SchemaTabler`
3. `Config.SchemaMap`
4. `Config.DefaultSchema`

当 schema 为空字符串或为 `public` 时，不会添加前缀。

## 上下文覆盖

```go
ctx := gormschema.WithSchema(context.Background(), "tenant_b")
err := db.WithContext(ctx).Find(&spaces).Error
```

或使用 Scope：

```go
err := db.Scopes(gormschema.WithSchemaScope("tenant_b")).Find(&spaces).Error
```

## AutoMigrate

GORM 的 `AutoMigrate` 不会走常规查询回调。  
需要 schema 感知迁移时，请使用插件提供的方法：

```go
plugin := gormschema.New(gormschema.Config{DefaultSchema: "tenant_a"})
_ = db.Use(plugin)

if err := plugin.AutoMigrate(db, &FloralSpace{}, &WxworkContact{}); err != nil {
	panic(err)
}
```

对于非 `public` schema，`AutoMigrate` 会先执行 `CREATE SCHEMA IF NOT EXISTS`。

## 测试

```bash
go test ./...
```

