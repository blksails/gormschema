package gormschema

import (
	"context"
	"reflect"
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// --- test models ---

type FloralSpace struct {
	ID   int64  `gorm:"primaryKey"`
	Name string `gorm:"size:255"`
}

func (FloralSpace) TableName() string  { return "spaces" }
func (FloralSpace) SchemaName() string { return "floral" }

type WxworkContact struct {
	ID   int64  `gorm:"primaryKey"`
	Name string `gorm:"size:255"`
}

func (WxworkContact) TableName() string { return "contacts" }

type PublicUser struct {
	ID   int64  `gorm:"primaryKey"`
	Name string `gorm:"size:255"`
}

func (PublicUser) TableName() string  { return "users" }
func (PublicUser) SchemaName() string { return "public" }

type AlreadyQualified struct {
	ID int64 `gorm:"primaryKey"`
}

func (AlreadyQualified) TableName() string { return "custom_schema.items" }

// --- helpers ---

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(&dummyDialector{}, &gorm.Config{
		NamingStrategy: schema.NamingStrategy{},
		DryRun:         true,
	})
	if err != nil {
		t.Fatalf("failed to open gorm: %v", err)
	}
	return db
}

// dummyDialector is a minimal GORM dialector for testing without a real database.
type dummyDialector struct{}

func (d *dummyDialector) Name() string                                       { return "dummy" }
func (d *dummyDialector) Initialize(db *gorm.DB) error                       { return nil }
func (d *dummyDialector) Migrator(db *gorm.DB) gorm.Migrator                { return nil }
func (d *dummyDialector) DataTypeOf(*schema.Field) string                    { return "TEXT" }
func (d *dummyDialector) DefaultValueOf(*schema.Field) clause.Expression       { return nil }
func (d *dummyDialector) BindVarTo(clause.Writer, *gorm.Statement, interface{}) {}
func (d *dummyDialector) QuoteTo(w clause.Writer, str string) {
	w.WriteByte('"')
	w.WriteString(str)
	w.WriteByte('"')
}
func (d *dummyDialector) Explain(sql string, vars ...interface{}) string { return sql }

// --- tests ---

func TestSchemaTablerInterface(t *testing.T) {
	db := newTestDB(t)
	plugin := New()
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	stmt := db.Model(&FloralSpace{}).Find(&FloralSpace{}).Statement
	if stmt.TableExpr == nil {
		t.Fatal("expected TableExpr to be set")
	}
	if !containsAll(stmt.TableExpr.SQL, "floral", "spaces") {
		t.Errorf("expected schema-qualified table, got: %s", stmt.TableExpr.SQL)
	}
}

func TestConfigSchemaMap(t *testing.T) {
	db := newTestDB(t)
	plugin := New(Config{
		SchemaMap: map[reflect.Type]string{
			reflect.TypeOf(WxworkContact{}): "wxwork",
		},
	})
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	stmt := db.Model(&WxworkContact{}).Find(&WxworkContact{}).Statement
	if stmt.TableExpr == nil {
		t.Fatal("expected TableExpr to be set")
	}
	if !containsAll(stmt.TableExpr.SQL, "wxwork", "contacts") {
		t.Errorf("expected schema-qualified table, got: %s", stmt.TableExpr.SQL)
	}
}

func TestContextOverride(t *testing.T) {
	db := newTestDB(t)
	plugin := New()
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	ctx := WithSchema(context.Background(), "override_schema")
	stmt := db.WithContext(ctx).Model(&FloralSpace{}).Find(&FloralSpace{}).Statement
	if stmt.TableExpr == nil {
		t.Fatal("expected TableExpr to be set")
	}
	if !containsAll(stmt.TableExpr.SQL, "override_schema", "spaces") {
		t.Errorf("expected context schema override, got: %s", stmt.TableExpr.SQL)
	}
}

func TestAlreadyQualifiedTable(t *testing.T) {
	db := newTestDB(t)
	plugin := New(Config{DefaultSchema: "should_not_apply"})
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	stmt := db.Model(&AlreadyQualified{}).Find(&AlreadyQualified{}).Statement
	// Should not double-prefix: the table already has a dot
	if stmt.TableExpr != nil {
		// If TableExpr is set by GORM's own parsing, it should not contain "should_not_apply"
		if containsAll(stmt.TableExpr.SQL, "should_not_apply") {
			t.Errorf("should not double-prefix, got: %s", stmt.TableExpr.SQL)
		}
	}
}

func TestPublicSchemaSkipped(t *testing.T) {
	db := newTestDB(t)
	plugin := New()
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	stmt := db.Model(&PublicUser{}).Find(&PublicUser{}).Statement
	// "public" schema should not add a prefix
	if stmt.TableExpr != nil {
		t.Errorf("public schema should not set TableExpr, got: %s", stmt.TableExpr.SQL)
	}
}

func TestDefaultSchema(t *testing.T) {
	db := newTestDB(t)
	plugin := New(Config{DefaultSchema: "tenant_a"})
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	// WxworkContact doesn't implement SchemaTabler and isn't in SchemaMap,
	// so it should use DefaultSchema
	stmt := db.Model(&WxworkContact{}).Find(&WxworkContact{}).Statement
	if stmt.TableExpr == nil {
		t.Fatal("expected TableExpr to be set for default schema")
	}
	if !containsAll(stmt.TableExpr.SQL, "tenant_a", "contacts") {
		t.Errorf("expected default schema prefix, got: %s", stmt.TableExpr.SQL)
	}
}

func TestNoModelNoPrefix(t *testing.T) {
	db := newTestDB(t)
	plugin := New(Config{DefaultSchema: "some_schema"})
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	// Raw query without model — should not modify anything
	stmt := db.Raw("SELECT 1").Statement
	if stmt.TableExpr != nil {
		t.Errorf("raw query should not have TableExpr, got: %s", stmt.TableExpr.SQL)
	}
}

func TestSliceDestResolution(t *testing.T) {
	db := newTestDB(t)
	plugin := New()
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	var results []FloralSpace
	stmt := db.Find(&results).Statement
	if stmt.TableExpr == nil {
		t.Fatal("expected TableExpr for slice dest")
	}
	if !containsAll(stmt.TableExpr.SQL, "floral", "spaces") {
		t.Errorf("expected schema-qualified table from slice, got: %s", stmt.TableExpr.SQL)
	}
}

func TestExplicitDbTable(t *testing.T) {
	db := newTestDB(t)
	plugin := New(Config{DefaultSchema: "custom"})
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	stmt := db.Table("my_table").Find(&struct{}{}).Statement
	if stmt.TableExpr == nil {
		t.Fatal("expected TableExpr for explicit table")
	}
	if !containsAll(stmt.TableExpr.SQL, "custom", "my_table") {
		t.Errorf("expected schema prefix on explicit table, got: %s", stmt.TableExpr.SQL)
	}
}

func TestExplicitDbTableWithSchema(t *testing.T) {
	db := newTestDB(t)
	plugin := New(Config{DefaultSchema: "should_not_apply"})
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	stmt := db.Table("other_schema.my_table").Find(&struct{}{}).Statement
	// Already schema-qualified — should not double-prefix
	if stmt.TableExpr != nil && containsAll(stmt.TableExpr.SQL, "should_not_apply") {
		t.Errorf("should not double-prefix explicit schema.table, got: %s", stmt.TableExpr.SQL)
	}
}

func TestWithSchemaScope(t *testing.T) {
	db := newTestDB(t)
	plugin := New()
	if err := db.Use(plugin); err != nil {
		t.Fatal(err)
	}

	stmt := db.Scopes(WithSchemaScope("scoped_schema")).Model(&WxworkContact{}).Find(&WxworkContact{}).Statement
	if stmt.TableExpr == nil {
		t.Fatal("expected TableExpr for scoped schema")
	}
	if !containsAll(stmt.TableExpr.SQL, "scoped_schema", "contacts") {
		t.Errorf("expected scoped schema, got: %s", stmt.TableExpr.SQL)
	}
}

func TestSchemaNamingStrategy(t *testing.T) {
	ns := SchemaNamingStrategy{
		Namer:  schema.NamingStrategy{},
		Schema: "floral",
	}
	got := ns.TableName("Space")
	if got != "floral.spaces" {
		t.Errorf("expected floral.spaces, got %s", got)
	}

	// Already qualified — no double prefix
	nsBase := SchemaNamingStrategy{
		Namer:  schema.NamingStrategy{},
		Schema: "floral",
	}
	// NamingStrategy.TableName for a name with dot: it will lowercase and pluralize
	// Let's test that our wrapper doesn't add prefix when table already has a dot
	got2 := nsBase.TableName("custom.item")
	// The base NamingStrategy will transform "custom.item" → "custom.items"
	// Our wrapper sees the dot and skips prefix
	if containsAll(got2, "floral.") {
		t.Errorf("should not double-prefix, got %s", got2)
	}
}

// containsAll checks if s contains all substrings.
func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !contains(s, sub) {
			return false
		}
	}
	return true
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && searchString(s, sub)
}

func searchString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
