package service

import (
	"context"

	"github.com/gautamb02/agentic-ai/internal/agent"
	"github.com/gautamb02/agentic-ai/internal/llm"
	"github.com/tmc/langchaingo/llms"
)

// ChatService handles chat interactions
type ChatService interface {
	// Chat sends a message and gets a response
	Chat(ctx context.Context, message string) (string, error)

	// ChatWithAgent sends a message to an agent
	ChatWithAgent(ctx context.Context, message string) (string, error)
}

// chatService implements ChatService
type chatService struct {
	provider llm.Provider
	agent    agent.Agent
}

// NewChatService creates a new chat service
func NewChatService(provider llm.Provider, agnt agent.Agent) ChatService {
	return &chatService{
		provider: provider,
		agent:    agnt,
	}
}

// Chat sends a message and gets a response
func (s *chatService) Chat(ctx context.Context, message string) (string, error) {
	return s.provider.Call(ctx, message)
}

// ChatWithAgent sends a message to an agent
func (s *chatService) ChatWithAgent(ctx context.Context, message string) (string, error) {
	if s.agent == nil {
		return s.Chat(ctx, message)
	}
	return s.agent.Run(ctx, message)
}

// ChatRequest represents a chat request
type ChatRequest struct {
	Message   string            `json:"message"`
	UseAgent  bool              `json:"use_agent,omitempty"`
	Options   ChatOptions       `json:"options,omitempty"`
}

// ChatOptions contains optional parameters for chat
type ChatOptions struct {
	Temperature float64 `json:"temperature,omitempty"`
	MaxTokens   int     `json:"max_tokens,omitempty"`
}

// ChatResponse represents a chat response
type ChatResponse struct {
	Response string `json:"response"`
	Error    string `json:"error,omitempty"`
}

// ToCallOptions converts ChatOptions to langchaingo CallOptions
func (o ChatOptions) ToCallOptions() []llms.CallOption {
	var opts []llms.CallOption

	if o.Temperature > 0 {
		opts = append(opts, llms.WithTemperature(o.Temperature))
	}
	if o.MaxTokens > 0 {
		opts = append(opts, llms.WithMaxTokens(o.MaxTokens))
	}

	return opts
}
