package gormschema

import "context"

type contextKey struct{}

// WithSchema returns a context that overrides the PostgreSQL schema for all queries.
func WithSchema(ctx context.Context, schema string) context.Context {
	return context.WithValue(ctx, contextKey{}, schema)
}

// SchemaFromContext retrieves the schema override from context, or "" if none.
func SchemaFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(contextKey{}).(string); ok {
		return v
	}
	return ""
}
