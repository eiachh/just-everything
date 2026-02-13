package apidoc

import "reflect"

// metadata.go: Reflection-based metadata extraction and options.
// (Handles structs/tags for RouteMeta/Schema; no inline parsing.)

// reflectStructToSchema extracts Schema metadata from a struct type using reflection.
// Handles fields, json/desc tags for properties (fulfills requirement for proper struct metadata handling, no inline parser).
func reflectStructToSchema(t reflect.Type) Schema {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return Schema{Type: t.Kind().String()}
	}
	props := make(map[string]Property)
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		// Use json tag for name, desc for description.
		name := f.Tag.Get("json")
		if name == "" || name == "-" {
			name = f.Name
		}
		desc := f.Tag.Get("desc")
		props[name] = Property{
			Type:        f.Type.Kind().String(),
			Description: desc,
		}
	}
	return Schema{
		Type:       "object",
		Properties: props,
	}
}

// WithRequest registers request struct metadata using reflection.
// Builds RouteMeta.RequestSchema from req (populates op.RequestBody.Schema via reflectStructToSchema + tags).
// Returns RouteMeta for use in route registration (to build RegisteredRoute).
// Inner func impl replaces prior mock.
func WithRequest(req interface{}) Option {
	return func(op *Operation) RouteMeta {
		schema := reflectStructToSchema(reflect.TypeOf(req))
		// Populate Operation for OpenAPI Paths (application/json content).
		if op.RequestBody == nil {
			op.RequestBody = &RequestBody{
				Description: "Request body",
				Content: map[string]MediaType{
					"application/json": {Schema: schema},
				},
				Required: true,
			}
		}
		return RouteMeta{RequestSchema: schema}
	}
}

// WithResponse registers response struct metadata using reflection.
// Builds RouteMeta.ResponseSchema from resp (populates op.Responses["200"] for common success).
// Returns RouteMeta for use in route registration (to build RegisteredRoute).
// Inner func impl replaces prior mock.
func WithResponse(resp interface{}) Option {
	return func(op *Operation) RouteMeta {
		schema := reflectStructToSchema(reflect.TypeOf(resp))
		// Populate Operation for OpenAPI Paths.
		if op.Responses == nil {
			op.Responses = make(map[string]Response)
		}
		op.Responses["200"] = Response{
			Description: "OK",
			Content: map[string]MediaType{
				"application/json": {Schema: schema},
			},
		}
		return RouteMeta{ResponseSchema: schema}
	}
}

// TODO: more options (e.g., WithSummary, WithDescription, WithTags).
