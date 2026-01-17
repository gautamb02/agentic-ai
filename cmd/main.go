package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gautamb02/agentic-ai/api/handler"
	"github.com/gautamb02/agentic-ai/api/router"
	"github.com/gautamb02/agentic-ai/config"
	"github.com/gautamb02/agentic-ai/internal/agent"
	"github.com/gautamb02/agentic-ai/internal/llm"
	"github.com/gautamb02/agentic-ai/internal/service"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/tools"
)

func main() {
	cfg := config.GetConfig()

	fmt.Printf("Starting %s v%s\n", cfg.AppName, cfg.Version)

	// Initialize HuggingFace provider
	provider, err := llm.NewHuggingFaceProvider(llm.HuggingFaceConfig{
		Token: cfg.HuggingFaceToken,
		Model: cfg.HuggingFaceModel,
	})
	if err != nil {
		log.Fatalf("Failed to initialize HuggingFace provider: %v", err)
	}

	// Create custom tools
	customTools := []tools.Tool{
		agent.NewCustomTool(
			"calculator",
			"Useful for performing mathematical calculations. Input should be a mathematical expression.",
			func(ctx context.Context, input string) (string, error) {
				// Placeholder - implement actual calculation logic
				return fmt.Sprintf("Calculated: %s", input), nil
			},
		),
	}

	// Initialize agent
	agnt, err := agent.NewAgent(agent.AgentConfig{
		LLM:       provider.GetModel(),
		Tools:     customTools,
		MaxIter:   10,
		AgentType: agents.ZeroShotReactDescription,
	})
	if err != nil {
		log.Printf("Warning: Failed to initialize agent: %v. Running without agent support.", err)
		agnt = nil
	}

	// Initialize services
	chatService := service.NewChatService(provider, agnt)

	// Initialize handlers
	chatHandler := handler.NewChatHandler(chatService)

	// Initialize router
	r := router.New(chatHandler)

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
