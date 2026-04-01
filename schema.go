package gormschema

import (
	"reflect"

	"gorm.io/gorm"
)

// SchemaTabler is implemented by GORM models that belong to a non-default PostgreSQL schema.
type SchemaTabler interface {
	SchemaName() string
}

var schemaTablerType = reflect.TypeOf((*SchemaTabler)(nil)).Elem()

// resolveSchemaFromTabler returns schema name if value matches SchemaTabler.
// It normalizes pointer and non-pointer values so pointer-receiver methods can be matched.
func resolveSchemaFromTabler(value interface{}) string {
	if value == nil {
		return ""
	}

	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return ""
	}

	// Avoid calling methods on nil pointers.
	if v.Kind() == reflect.Ptr && v.IsNil() {
		return ""
	}

	if st, ok := v.Interface().(SchemaTabler); ok {
		return st.SchemaName()
	}

	// If we received a non-pointer value, try its pointer form too.
	t := v.Type()
	if t.Kind() != reflect.Ptr && reflect.PointerTo(t).Implements(schemaTablerType) {
		ptr := reflect.New(t)
		ptr.Elem().Set(v)
		return ptr.Interface().(SchemaTabler).SchemaName()
	}

	return ""
}

// resolveSchema determines the PostgreSQL schema for the current query.
// Priority: context override > model interface > config map > default schema.
func resolveSchema(db *gorm.DB, config *Config) string {
	// 1. Context override (highest priority)
	if s := SchemaFromContext(db.Statement.Context); s != "" {
		return s
	}

	// 2. Model implements SchemaTabler
	if model := db.Statement.Model; model != nil {
		if s := resolveSchemaFromTabler(model); s != "" {
			return s
		}
	}

	// 3. Dest implements SchemaTabler (for Find(&results) where Model is nil)
	if dest := db.Statement.Dest; dest != nil {
		if s := resolveSchemaFromTabler(dest); s != "" {
			return s
		}
		// Handle pointer-to-slice: *[]Model or *[]*Model
		if s := resolveSchemaFromSliceDest(dest); s != "" {
			return s
		}
	}

	// 4. Config type mapping
	if config.SchemaMap != nil {
		if modelType := resolveModelType(db); modelType != nil {
			if s, ok := config.SchemaMap[modelType]; ok {
				return s
			}
		}
	}

	// 5. Default schema
	return config.DefaultSchema
}

// resolveSchemaFromSliceDest handles *[]Model and *[]*Model dest types.
func resolveSchemaFromSliceDest(dest interface{}) string {
	v := reflect.ValueOf(dest)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Slice {
		return ""
	}
	elemType := v.Type().Elem()
	if elemType.Kind() == reflect.Ptr {
		elemType = elemType.Elem()
	}
	if reflect.PointerTo(elemType).Implements(schemaTablerType) {
		elem := reflect.New(elemType)
		return elem.Interface().(SchemaTabler).SchemaName()
	}
	return ""
}

// resolveModelType extracts the concrete model type from db.Statement.
func resolveModelType(db *gorm.DB) reflect.Type {
	var model interface{}
	if db.Statement.Model != nil {
		model = db.Statement.Model
	} else if db.Statement.Dest != nil {
		model = db.Statement.Dest
	}
	if model == nil {
		return nil
	}

	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	// Handle slice types
	if t.Kind() == reflect.Slice {
		t = t.Elem()
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
	}
	return t
}

// resolveSchemaForModel resolves the schema for a standalone model value (used by AutoMigrate).
func resolveSchemaForModel(model interface{}, config *Config) string {
	if s := resolveSchemaFromTabler(model); s != "" {
		return s
	}
	// Check config map
	if config.SchemaMap != nil {
		t := reflect.TypeOf(model)
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		if s, ok := config.SchemaMap[t]; ok {
			return s
		}
	}
	return config.DefaultSchema
}
