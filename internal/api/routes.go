package api

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/internal/apidoc" // for types/metadata (Docs, Option, etc.)
)

// routes.go: Route registration wrappers (POST/GET/etc.) for API with docs/metadata collection.
// (Separates from apidoc pkg; aliased as 'api' in usage e.g. api.POST(r, docs, ...).)

// Common helpers to reduce duplication (init + meta/op build from opts/reflection).

// initDocsCollections ensures Docs.Paths and RegisteredRoutes are initialized (shared).
func initDocsCollections(docs *apidoc.Docs) {
	if docs.Paths == nil {
		docs.Paths = make(map[string]apidoc.PathItem)
	}
	// Init RegisteredRoutes if needed.
	if docs.RegisteredRoutes == nil {
		docs.RegisteredRoutes = []apidoc.RegisteredRoute{}
	}
}

// buildOperationAndMeta applies opts to create/populate Operation and merged RouteMeta
// (shared; With* opts perform reflection on structs/tags for schemas/RouteMeta).
func buildOperationAndMeta(opts ...apidoc.Option) (*apidoc.Operation, apidoc.RouteMeta) {
	// Operation defaults.
	op := &apidoc.Operation{
		Responses: make(map[string]apidoc.Response),
	}
	// Collect/merge meta from opts (inner funcs).
	meta := apidoc.RouteMeta{}
	for _, opt := range opts {
		m := opt(op) // Option returns RouteMeta
		// Merge req/resp schemas.
		if m.RequestSchema.Type != "" {
			meta.RequestSchema = m.RequestSchema
		}
		if m.ResponseSchema.Type != "" {
			meta.ResponseSchema = m.ResponseSchema
		}
	}
	return op, meta
}

// POST registers a POST route with docs.
// Uses shared helpers for clean registration (stores in docs.RegisteredRoutes + Paths for OpenAPI).
func POST(r *gin.Engine, docs *apidoc.Docs, relativePath string, handler gin.HandlerFunc, opts ...apidoc.Option) {
	initDocsCollections(docs)
	// Build op/meta via shared helper (opts/reflection for schemas/RouteMeta).
	op, meta := buildOperationAndMeta(opts...)
	pi := docs.Paths[relativePath]
	pi.Post = op
	docs.Paths[relativePath] = pi
	// Record RegisteredRoute (path, method, meta).
	docs.RegisteredRoutes = append(docs.RegisteredRoutes, apidoc.RegisteredRoute{
		Path:   relativePath,
		Method: "POST",
		Meta:   meta,
	})
	r.POST(relativePath, handler)
}

// GET registers a GET route with docs.
func GET(r *gin.Engine, docs *apidoc.Docs, relativePath string, handler gin.HandlerFunc, opts ...apidoc.Option) {
	initDocsCollections(docs)
	pi := docs.Paths[relativePath]
	// Build op/meta via shared helper (opts/reflection for schemas/RouteMeta).
	op, meta := buildOperationAndMeta(opts...)
	pi.Get = op
	docs.Paths[relativePath] = pi
	// Record RegisteredRoute.
	docs.RegisteredRoutes = append(docs.RegisteredRoutes, apidoc.RegisteredRoute{
		Path:   relativePath,
		Method: "GET",
		Meta:   meta,
	})
	r.GET(relativePath, handler)
}

// PUT registers a PUT route with docs.
func PUT(r *gin.Engine, docs *apidoc.Docs, relativePath string, handler gin.HandlerFunc, opts ...apidoc.Option) {
	initDocsCollections(docs)
	pi := docs.Paths[relativePath]
	// Build op/meta via shared helper (opts/reflection for schemas/RouteMeta).
	op, meta := buildOperationAndMeta(opts...)
	pi.Put = op
	docs.Paths[relativePath] = pi
	// Record RegisteredRoute.
	docs.RegisteredRoutes = append(docs.RegisteredRoutes, apidoc.RegisteredRoute{
		Path:   relativePath,
		Method: "PUT",
		Meta:   meta,
	})
	r.PUT(relativePath, handler)
}

// DELETE registers a DELETE route with docs.
func DELETE(r *gin.Engine, docs *apidoc.Docs, relativePath string, handler gin.HandlerFunc, opts ...apidoc.Option) {
	initDocsCollections(docs)
	pi := docs.Paths[relativePath]
	// Build op/meta via shared helper (opts/reflection for schemas/RouteMeta).
	op, meta := buildOperationAndMeta(opts...)
	pi.Delete = op
	docs.Paths[relativePath] = pi
	// Record RegisteredRoute.
	docs.RegisteredRoutes = append(docs.RegisteredRoutes, apidoc.RegisteredRoute{
		Path:   relativePath,
		Method: "DELETE",
		Meta:   meta,
	})
	r.DELETE(relativePath, handler)
}
