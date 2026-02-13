package apidoc

import (
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

// generators.go: Functions for creating/building/serving docs (NewDocs, Build, Print, writers).
// (Separated for clarity; uses types/metadata.)

// NewDocs creates a new Docs instance with defaults.
func NewDocs() *Docs {
	return &Docs{
		OpenAPI:          "3.0.0", // OpenAPI spec like
		Info: Info{
			Title:       "Example API",
			Description: "Skeleton for inbuilt API docs using reflection",
			Version:     "1.0.0",
		},
		Paths:            make(map[string]PathItem),
		RegisteredRoutes: []RegisteredRoute{},
	}
}

// Build constructs an OpenAPI struct from the collected Docs metadata (keeps docs.Build(docs, ...) call style as preferred).
// - Accepts format const (JSON or YAML) to select writer impl (jsonWriter/yamlWriter).
// - Removed dummy data and RegisteredRoutes for-loop (per request; clean, no mutation/fallbacks).
// - Returns *OpenAPI with Writer set; call to output before server start.
// This enables OpenAPI spec generation inbuilt (vs external swag).
// TODO: integrate/enhance from RegisteredRoutes/RouteMeta here.
func (d *Docs) Build(format Format) (*OpenAPI, error) {
	// Select writer impl based on format.
	var w Writer
	switch format {
	case JSON:
		w = jsonWriter{}
	case YAML:
		w = yamlWriter{}
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}

	return &OpenAPI{
		Docs:   d,
		Writer: w,
	}, nil
}


// jsonWriter impl for Writer.
func (j jsonWriter) Write(oas *OpenAPI) ([]byte, error) {
	return json.MarshalIndent(oas, "", "  ")
}

// yamlWriter impl for Writer.
func (y yamlWriter) Write(oas *OpenAPI) ([]byte, error) {
	return yaml.Marshal(oas)
}

// Print outputs the built OpenAPI struct using its Writer (JSON/YAML).
// Useful for logging/debug before starting server (as requested).
func (oas *OpenAPI) Print() error {
	data, err := oas.Writer.Write(oas)
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

// TODO: enhance Build with full reflection/merge from RegisteredRoutes.
// TODO: func to serve docs, e.g., r.GET("/docs.json", ...)
// (Reflection-based, no inline parser.)
