package api

import (
	"github.com/gin-gonic/gin"
	db "github.com/keerth5/simplebank/db/sqlc"
)

// Server serves HTTP requests for our banking service
type Server struct {
	store  *db.Store
	router *gin.Engine
}

// NewServer creates a new HTTP server and setup routing.
func NewServer(store *db.Store) *Server {
	server := &Server{store: store}
	router := gin.Default()

	// Add API route to create a new account
	// Note: If you pass in multiple handler functions, then the last one is the real handler. The rest are middlewares.
	// The reason server.CreateAccount is a method of a server struct is to get access to the store object to save new account to the database.
	router.POST("/accounts", server.createAccount)
	router.GET("/accounts/:id", server.getAccount)
	router.GET("/accounts", server.listAccount)
	// router.PUT("/accounts/:id", server.updateAccount)
	// router.DELETE("/accounts/:id", server.deleteAccount)

	server.router = router
	return server
}

// Start runs the HTTP server on a specific address
func (server *Server) Start(address string) error {
	return server.router.Run(address)
}

func errorResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}
