package trace

import (
	"context"

	"github.com/cloudwego/eino/schema"
	"github.com/coze-dev/cozeloop-go"
)

// TraceAgent wraps an agent with Coze Loop tracing.
type TraceAgent struct {
	agent  AgentInterface
	client cozeloop.Client
}

// AgentInterface defines the agent interface for tracing.
type AgentInterface interface {
	Generate(ctx context.Context, messages []*schema.Message) (*schema.Message, error)
}

// NewTraceAgent creates a new TraceAgent.
func NewTraceAgent(agent AgentInterface, client cozeloop.Client) *TraceAgent {
	return &TraceAgent{
		agent:  agent,
		client: client,
	}
}

// Generate runs the agent with tracing.
func (t *TraceAgent) Generate(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	ctx, span := t.client.StartSpan(ctx, "soul_agent", "agent", nil)
	defer span.Finish(ctx)

	span.SetInput(ctx, messages)
	resp, err := t.agent.Generate(ctx, messages)
	if err != nil {
		span.SetError(ctx, err)
		return nil, err
	}
	span.SetOutput(ctx, resp)
	return resp, nil
}
