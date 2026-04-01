package gormschema

import "testing"

type pointerOnlySchema struct{}

func (*pointerOnlySchema) SchemaName() string { return "pointer_schema" }

func TestResolveSchemaFromTablerMatchesPointerAndValue(t *testing.T) {
	value := pointerOnlySchema{}

	if got := resolveSchemaFromTabler(value); got != "pointer_schema" {
		t.Fatalf("expected value match schema %q, got %q", "pointer_schema", got)
	}

	if got := resolveSchemaFromTabler(&value); got != "pointer_schema" {
		t.Fatalf("expected pointer match schema %q, got %q", "pointer_schema", got)
	}
}

func TestResolveSchemaFromTablerNilPointer(t *testing.T) {
	var value *pointerOnlySchema
	if got := resolveSchemaFromTabler(value); got != "" {
		t.Fatalf("expected nil pointer to return empty schema, got %q", got)
	}
}
