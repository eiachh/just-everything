package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	// Aliases to match requested usage: api.POST(...) from api/routes.go , apidoc.WithRequest/WithResponse from apidoc/metadata.go .
	// (api pkg for routes/handlers; apidoc split into types/metadata/generators.)
	api "github.com/gin-gonic/gin/internal/api"
	apidoc "github.com/gin-gonic/gin/internal/apidoc"
)

// Example structs with metadata for reflection.
// Tags can be used to hold description, etc. Future: custom tags.

type User struct {
	ID    int    `json:"id" desc:"User ID"`
	Name  string `json:"name" desc:"User name"`
	Email string `json:"email" desc:"User email"`
}

type CreateUserRequest struct {
	Name  string `json:"name" desc:"Name of the user"`
	Email string `json:"email" desc:"Email of the user"`
}

type UserResponse struct {
	Data User `json:"data"`
	// etc.
}

type ErrorResponse struct {
	Error string `json:"error" desc:"Error message"`
}

// Example handlers for CRUD.

func getUsers(c *gin.Context) {
	users := []User{{ID: 1, Name: "John", Email: "john@example.com"}}
	c.JSON(http.StatusOK, users)
}

func createUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	user := User{ID: 1, Name: req.Name, Email: req.Email}
	c.JSON(http.StatusCreated, user)
}

func updateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)
	var req CreateUserRequest
	c.ShouldBindJSON(&req)
	user := User{ID: id, Name: req.Name, Email: req.Email}
	c.JSON(http.StatusOK, user)
}

func deleteUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func main() {
	r := gin.Default()

	// Docs instance from apidoc/generators (aliased import).
	docs := apidoc.NewDocs()

	// Example CRUD routes with 4 operations using the skeleton wrappers.
	// This matches exactly: api.POST(r, docs, route, handlerFunc, apidoc.WithRequest, apidoc.WithResponse)
	// Uses reflection-based metadata from structs (tags like `desc:"..."` for future OpenAPI schema).

	// GET /users - List
	api.GET(r, docs, "/users", getUsers,
		// apidoc.WithResponse to register response struct metadata via reflection
		apidoc.WithResponse(UserResponse{}), // placeholder
	)

	// POST /users - Create
	api.POST(r, docs, "/users", createUser,
		// apidoc.WithRequest for request body, apidoc.WithResponse for response
		apidoc.WithRequest(CreateUserRequest{}),
		apidoc.WithResponse(User{}),
	)

	// PUT /users/:id - Update
	api.PUT(r, docs, "/users/:id", updateUser,
		apidoc.WithRequest(CreateUserRequest{}),
		apidoc.WithResponse(User{}),
	)

	// DELETE /users/:id - Delete
	api.DELETE(r, docs, "/users/:id", deleteUser,
		// no request body usually for delete
		apidoc.WithResponse(gin.H{}), // or apidoc.WithResponse(ErrorResponse{})
	)

	// TODO: add docs endpoint to serve OpenAPI spec, e.g.,
	// r.GET("/docs.json", func(c *gin.Context) {
	// 	// Could call docs.Build(apidoc.JSON) then c.Data(200, "application/json", data)
	// })
	// This would output OpenAPI-like spec collected from registered routes and struct reflections.

	// Per requirements: before starting server, call docs.Build(format) to build/return *OpenAPI (format selects writer).
	// (Clean: no dummy data/for-loop on RegisteredRoutes/Paths; reflection/RouteMeta from CRUD integrated upstream.)
	// Print the OpenAPI struct before r.Run.
	fmt.Println("Building and printing OpenAPI spec (registered CRUD routes + metadata):")
	built, err := docs.Build(apidoc.JSON) // or apidoc.YAML for YAML format
	if err != nil {
		panic(err) // simple for example; real: handle
	}
	if err := built.Print(); err != nil {
		panic(err)
	}

	// For now, run server
	fmt.Println("Starting server on :8080...")
	r.Run(":8080")
}
