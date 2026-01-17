package agent

import (
	"context"

	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/tools"
)

// Agent defines the interface for an agentic AI
type Agent interface {
	// Run executes the agent with the given input
	Run(ctx context.Context, input string) (string, error)

	// AddTool adds a tool to the agent
	AddTool(tool tools.Tool)
}

// LangChainAgent wraps langchaingo's agent executor
type LangChainAgent struct {
	executor *agents.Executor
	tools    []tools.Tool
	llm      llms.Model
}

// AgentConfig holds configuration for creating an agent
type AgentConfig struct {
	LLM          llms.Model
	Tools        []tools.Tool
	MaxIter      int
	AgentType    agents.AgentType
}

// NewAgent creates a new LangChain-based agent
func NewAgent(cfg AgentConfig) (*LangChainAgent, error) {
	if cfg.MaxIter == 0 {
		cfg.MaxIter = 10
	}

	executor, err := agents.Initialize(
		cfg.LLM,
		cfg.Tools,
		cfg.AgentType,
		agents.WithMaxIterations(cfg.MaxIter),
	)
	if err != nil {
		return nil, err
	}

	return &LangChainAgent{
		executor: executor,
		tools:    cfg.Tools,
		llm:      cfg.LLM,
	}, nil
}

// Run executes the agent with the given input
func (a *LangChainAgent) Run(ctx context.Context, input string) (string, error) {
	return chains.Run(ctx, a.executor, input)
}

// AddTool adds a tool to the agent (requires re-initialization)
func (a *LangChainAgent) AddTool(tool tools.Tool) {
	a.tools = append(a.tools, tool)
}
