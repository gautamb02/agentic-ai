package router

import (
	"github.com/gautamb02/agentic-ai/api/handler"
	"github.com/gin-gonic/gin"
)

// Router wraps the gin engine
type Router struct {
	engine *gin.Engine
}

// New creates a new router with the given handlers
func New(chatHandler *handler.ChatHandler) *Router {
	engine := gin.Default()

	// Health check
	engine.GET("/health", chatHandler.Health)

	// API routes
	api := engine.Group("/api")
	{
		api.POST("/chat", chatHandler.Chat)
	}

	return &Router{engine: engine}
}

// Run starts the HTTP server
func (r *Router) Run(addr string) error {
	return r.engine.Run(addr)
}

// Engine returns the underlying gin engine
func (r *Router) Engine() *gin.Engine {
	return r.engine
}
