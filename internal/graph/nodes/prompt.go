package nodes

import (
	"context"

	"github.com/Lint/soul-melody/internal/agent"
	"github.com/Lint/soul-melody/internal/cozeloop"
	einoprompt "github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

var _ einoprompt.ChatTemplate = (*Prompt)(nil)

type Prompt struct {
	tracer *cozeloop.Adapter
	spec   *agent.Spec
}

func NewPrompt(tracer *cozeloop.Adapter, spec *agent.Spec) *Prompt {
	if tracer == nil {
		tracer = cozeloop.NewAdapter(nil)
	}
	return &Prompt{tracer: tracer, spec: spec}
}

func (p *Prompt) Format(ctx context.Context, vs map[string]any, opts ...einoprompt.Option) ([]*schema.Message, error) {
	var history []*schema.Message
	if raw, ok := vs["history"]; ok {
		if typed, ok := raw.([]*schema.Message); ok {
			history = typed
		}
	}
	resolved := p.tracer.ResolvePromptMessages(ctx, p.spec, history, vs)
	return resolved.Messages, nil
}
