package apidoc

// types.go: Core types for OpenAPI-like docs, metadata, routes.
// (Separated per request for better organization.)

// Docs collects OpenAPI-like metadata from routes/structs (via reflection on tags like `desc`/`json`).
type Docs struct {
	OpenAPI          string              `json:"openapi"`
	Info             Info                `json:"info"`
	Paths            map[string]PathItem `json:"paths"`
	// RegisteredRoutes collects routes with RouteMeta (from WithRequest/WithResponse etc.) for Build to consume.
	// Internal (not serialized to output).
	RegisteredRoutes []RegisteredRoute `json:"-"`
}

// Info holds API metadata.
type Info struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Version     string `json:"version"`
}

// PathItem groups operations by path.
type PathItem struct {
	Get    *Operation `json:"get,omitempty"`
	Post   *Operation `json:"post,omitempty"`
	Put    *Operation `json:"put,omitempty"`
	Delete *Operation `json:"delete,omitempty"`
}

// Operation describes an endpoint (params, body, responses).
type Operation struct {
	Summary     string              `json:"summary"`
	Description string              `json:"description"`
	Parameters  []Parameter         `json:"parameters,omitempty"`
	RequestBody *RequestBody        `json:"requestBody,omitempty"`
	Responses   map[string]Response `json:"responses"`
}

// Parameter for query/path/etc.
type Parameter struct {
	Name        string `json:"name"`
	In          string `json:"in"` // query, path, header
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// RequestBody for request payloads.
type RequestBody struct {
	Description string              `json:"description"`
	Content     map[string]MediaType `json:"content"`
	Required    bool                `json:"required"`
}

// MediaType wraps schema.
type MediaType struct {
	Schema Schema `json:"schema"`
}

// Schema for types (populated via reflection).
type Schema struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties,omitempty"`
}

// Property for struct fields (from tags).
type Property struct {
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// Response for endpoint responses.
type Response struct {
	Description string               `json:"description"`
	Content     map[string]MediaType `json:"content,omitempty"`
}

// Format const for Build (selects writer).
type Format string

const (
	JSON Format = "json"
	YAML Format = "yaml"
)

// Writer interface for OpenAPI serialization (JSON/YAML impls; impls in generators.go).
type Writer interface {
	Write(oas *OpenAPI) ([]byte, error)
}

// jsonWriter impl (in generators.go).
type jsonWriter struct{}

// yamlWriter impl (in generators.go).
type yamlWriter struct{}

// OpenAPI is the built spec struct (embeds Docs; holds writer impl set by Build).
// (json/yaml tags for serialization in generators.)
type OpenAPI struct {
	*Docs  `json:",inline" yaml:",inline"`
	Writer Writer `json:"-" yaml:"-"`
}

// Option for route registration (returns RouteMeta for metadata collection).
type Option func(*Operation) RouteMeta

// RouteMeta holds metadata extracted for a route's request/response (via reflection on structs and tags like `json`/`desc`).
// Used in inner funcs WithRequest/WithResponse.
type RouteMeta struct {
	RequestSchema  Schema `json:"requestSchema,omitempty"`
	ResponseSchema Schema `json:"responseSchema,omitempty"`
}

// RegisteredRoute represents a registered API route, containing RouteMeta along with path and method.
// Collected in Docs for use in Build/OpenAPI spec generation.
type RegisteredRoute struct {
	Path   string    `json:"path"`
	Method string    `json:"method"`
	Meta   RouteMeta `json:"meta"`
}
