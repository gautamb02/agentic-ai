package llm

import (
	"context"

	"github.com/tmc/langchaingo/llms"
)

// Provider defines the interface for LLM providers
type Provider interface {
	// Call generates a response for the given prompt
	Call(ctx context.Context, prompt string, opts ...llms.CallOption) (string, error)

	// GenerateContent generates content from messages
	GenerateContent(ctx context.Context, messages []llms.MessageContent, opts ...llms.CallOption) (*llms.ContentResponse, error)

	// GetModel returns the underlying langchaingo model
	GetModel() llms.Model
}
