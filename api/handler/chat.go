package handler

import (
	"net/http"

	"github.com/gautamb02/agentic-ai/internal/service"
	"github.com/gin-gonic/gin"
)

// ChatHandler handles chat-related HTTP requests
type ChatHandler struct {
	chatService service.ChatService
}

// NewChatHandler creates a new chat handler
func NewChatHandler(chatService service.ChatService) *ChatHandler {
	return &ChatHandler{chatService: chatService}
}

// Chat handles POST /api/chat
func (h *ChatHandler) Chat(c *gin.Context) {
	var req service.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, service.ChatResponse{
			Error: err.Error(),
		})
		return
	}

	var response string
	var err error

	if req.UseAgent {
		response, err = h.chatService.ChatWithAgent(c.Request.Context(), req.Message)
	} else {
		response, err = h.chatService.Chat(c.Request.Context(), req.Message)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, service.ChatResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, service.ChatResponse{
		Response: response,
	})
}

// Health handles GET /health
func (h *ChatHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
