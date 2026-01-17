package llm

import (
	"context"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/huggingface"
)

// HuggingFaceProvider implements Provider for HuggingFace models
type HuggingFaceProvider struct {
	model *huggingface.LLM
}

// HuggingFaceConfig holds configuration for HuggingFace provider
type HuggingFaceConfig struct {
	Token string
	Model string
}

// NewHuggingFaceProvider creates a new HuggingFace provider
func NewHuggingFaceProvider(cfg HuggingFaceConfig) (*HuggingFaceProvider, error) {
	opts := []huggingface.Option{
		huggingface.WithToken(cfg.Token),
	}

	if cfg.Model != "" {
		opts = append(opts, huggingface.WithModel(cfg.Model))
	}

	model, err := huggingface.New(opts...)
	if err != nil {
		return nil, err
	}

	return &HuggingFaceProvider{model: model}, nil
}

// Call generates a response for the given prompt
func (p *HuggingFaceProvider) Call(ctx context.Context, prompt string, opts ...llms.CallOption) (string, error) {
	return llms.GenerateFromSinglePrompt(ctx, p.model, prompt, opts...)
}

// GenerateContent generates content from messages
func (p *HuggingFaceProvider) GenerateContent(ctx context.Context, messages []llms.MessageContent, opts ...llms.CallOption) (*llms.ContentResponse, error) {
	return p.model.GenerateContent(ctx, messages, opts...)
}

// GetModel returns the underlying langchaingo model
func (p *HuggingFaceProvider) GetModel() llms.Model {
	return p.model
}
