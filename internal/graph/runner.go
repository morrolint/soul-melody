package graph

import (
	"context"
	"fmt"

	"github.com/Lint/soul-melody/internal/graph/nodes"
	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type ReactGraphRunner struct {
	generate compose.Runnable[*reactState, *schema.Message]
	stream   compose.Runnable[*reactState, *schema.Message]
}

func NewReactGraphRunner(promptNode *nodes.Prompt, modelNode einomodel.ToolCallingChatModel, toolNode *compose.ToolsNode, maxStep int) (*ReactGraphRunner, error) {
	if promptNode == nil || modelNode == nil || toolNode == nil {
		return nil, fmt.Errorf("react graph runner: incomplete configuration")
	}
	if maxStep <= 0 {
		maxStep = 10
	}

	generateGraph, err := buildGenerateGraph(promptNode, modelNode, toolNode, maxStep)
	if err != nil {
		return nil, err
	}
	streamGraph, err := buildStreamGraph(promptNode, modelNode, toolNode, maxStep)
	if err != nil {
		return nil, err
	}

	return &ReactGraphRunner{
		generate: generateGraph,
		stream:   streamGraph,
	}, nil
}

func (r *ReactGraphRunner) Generate(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	if r == nil || r.generate == nil {
		return nil, fmt.Errorf("react graph runner: generate graph not initialized")
	}
	return r.generate.Invoke(ctx, newReactState(messages))
}

func (r *ReactGraphRunner) Stream(ctx context.Context, messages []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
	if r == nil || r.stream == nil {
		return nil, fmt.Errorf("react graph runner: stream graph not initialized")
	}
	return r.stream.Stream(ctx, newReactState(messages))
}
