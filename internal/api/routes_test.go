package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/internal/apidoc"
	"github.com/stretchr/testify/assert"
)

// routes_test.go: Unit tests for route registration (GET/POST/PUT/DELETE) and docs filling.
// Checks RegisteredRoutes, Paths, and metadata from With*/reflection on structs/tags.

// Test structs for metadata (fields/tags -> RouteMeta/Schema).
type TestRequest struct {
	Name  string `json:"name" desc:"Test name"`
	Email string `json:"email" desc:"Test email"`
}

type TestResponse struct {
	ID   int    `json:"id" desc:"Test ID"`
	Data string `json:"data" desc:"Test data"`
}

// Test handler (noop).
func testHandler(c *gin.Context) {
	c.Status(http.StatusOK)
}

// TestPOSTRegistrationAndDocsFilling verifies POST fills RegisteredRoute + Paths.Post with metadata from WithRequest/WithResponse (reflection on structs/tags).
func TestPOSTRegistrationAndDocsFilling(t *testing.T) {
	r := gin.New()
	docs := apidoc.NewDocs()

	POST(r, docs, "/test-post", testHandler,
		apidoc.WithRequest(TestRequest{}),
		apidoc.WithResponse(TestResponse{}),
	)

	assert.Len(t, docs.RegisteredRoutes, 1)
	route := docs.RegisteredRoutes[0]
	assert.Equal(t, "/test-post", route.Path)
	assert.Equal(t, "POST", route.Method)
	// RouteMeta schemas from reflection (props + desc/json tags).
	assert.Equal(t, "object", route.Meta.RequestSchema.Type)
	assert.Contains(t, route.Meta.RequestSchema.Properties, "name")
	assert.Equal(t, "string", route.Meta.RequestSchema.Properties["name"].Type)
	assert.Equal(t, "Test name", route.Meta.RequestSchema.Properties["name"].Description)
	assert.Contains(t, route.Meta.RequestSchema.Properties, "email")
	assert.Equal(t, "Test email", route.Meta.RequestSchema.Properties["email"].Description)
	assert.Equal(t, "object", route.Meta.ResponseSchema.Type)
	assert.Contains(t, route.Meta.ResponseSchema.Properties, "id")
	// Paths/Operation populated (RequestBody/Responses with schema).
	assert.Contains(t, docs.Paths, "/test-post")
	op := docs.Paths["/test-post"].Post
	assert.NotNil(t, op.RequestBody)
	assert.Equal(t, true, op.RequestBody.Required)
	assert.Equal(t, "object", op.RequestBody.Content["application/json"].Schema.Type)
	assert.Contains(t, op.Responses, "200")
	assert.Equal(t, "object", op.Responses["200"].Content["application/json"].Schema.Type)

	// Router integration smoke test.
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/test-post", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestGETRegistrationAndDocsFilling verifies GET fills RegisteredRoute + Paths.Get (response-only meta).
func TestGETRegistrationAndDocsFilling(t *testing.T) {
	r := gin.New()
	docs := apidoc.NewDocs()

	GET(r, docs, "/test-get", testHandler, apidoc.WithResponse(TestResponse{}))

	assert.Len(t, docs.RegisteredRoutes, 1)
	route := docs.RegisteredRoutes[0]
	assert.Equal(t, "/test-get", route.Path)
	assert.Equal(t, "GET", route.Method)
	assert.Equal(t, "", route.Meta.RequestSchema.Type) // no request for GET
	assert.Equal(t, "object", route.Meta.ResponseSchema.Type)
	// Paths/Operation.
	assert.Contains(t, docs.Paths, "/test-get")
	op := docs.Paths["/test-get"].Get
	assert.Nil(t, op.RequestBody)
	assert.Contains(t, op.Responses, "200")

	// Router smoke.
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test-get", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestPUTRegistrationAndDocsFilling verifies PUT fills RegisteredRoute + Paths.Put (request+response meta).
func TestPUTRegistrationAndDocsFilling(t *testing.T) {
	r := gin.New()
	docs := apidoc.NewDocs()

	PUT(r, docs, "/test-put", testHandler,
		apidoc.WithRequest(TestRequest{}),
		apidoc.WithResponse(TestResponse{}),
	)

	assert.Len(t, docs.RegisteredRoutes, 1)
	route := docs.RegisteredRoutes[0]
	assert.Equal(t, "/test-put", route.Path)
	assert.Equal(t, "PUT", route.Method)
	assert.Equal(t, "object", route.Meta.RequestSchema.Type)
	assert.Equal(t, "object", route.Meta.ResponseSchema.Type)
	// Paths/Operation.
	assert.Contains(t, docs.Paths, "/test-put")
	op := docs.Paths["/test-put"].Put
	assert.NotNil(t, op.RequestBody)

	// Router smoke.
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/test-put", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestDELETERegistrationAndDocsFilling verifies DELETE fills RegisteredRoute + Paths.Delete (response-only meta).
func TestDELETERegistrationAndDocsFilling(t *testing.T) {
	r := gin.New()
	docs := apidoc.NewDocs()

	DELETE(r, docs, "/test-delete", testHandler, apidoc.WithResponse(TestResponse{}))

	assert.Len(t, docs.RegisteredRoutes, 1)
	route := docs.RegisteredRoutes[0]
	assert.Equal(t, "/test-delete", route.Path)
	assert.Equal(t, "DELETE", route.Method)
	assert.Equal(t, "object", route.Meta.ResponseSchema.Type)
	// Paths/Operation.
	assert.Contains(t, docs.Paths, "/test-delete")
	op := docs.Paths["/test-delete"].Delete
	assert.NotNil(t, op)

	// Router smoke.
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/test-delete", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

