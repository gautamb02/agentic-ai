package agent

import (
	"context"

	"github.com/tmc/langchaingo/tools"
)

// CustomTool allows creating tools with custom logic
type CustomTool struct {
	name        string
	description string
	handler     func(ctx context.Context, input string) (string, error)
}

// NewCustomTool creates a new custom tool
func NewCustomTool(name, description string, handler func(ctx context.Context, input string) (string, error)) *CustomTool {
	return &CustomTool{
		name:        name,
		description: description,
		handler:     handler,
	}
}

// Name returns the tool name
func (t *CustomTool) Name() string {
	return t.name
}

// Description returns the tool description
func (t *CustomTool) Description() string {
	return t.description
}

// Call executes the tool with the given input
func (t *CustomTool) Call(ctx context.Context, input string) (string, error) {
	return t.handler(ctx, input)
}

// Ensure CustomTool implements the Tool interface
var _ tools.Tool = (*CustomTool)(nil)
