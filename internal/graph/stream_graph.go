package graph

import (
	"context"
	"fmt"

	"github.com/Lint/soul-melody/internal/graph/nodes"
	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func buildStreamGraph(promptNode *nodes.Prompt, modelNode einomodel.ToolCallingChatModel, toolNode *compose.ToolsNode, maxStep int) (compose.Runnable[*reactState, *schema.Message], error) {
	g := compose.NewGraph[*reactState, *schema.Message](compose.WithGenLocalState(func(ctx context.Context) *reactState {
		return &reactState{}
	}))
	promptInputNode := compose.InvokableLambda(func(ctx context.Context, in *reactState) (map[string]any, error) {
		var vars map[string]any
		err := compose.ProcessState[*reactState](ctx, func(_ context.Context, state *reactState) error {
			if err := applyIncomingState(state, in); err != nil {
				return err
			}
			if state.Steps >= maxStep {
				return fmt.Errorf("react graph runner: exceeded max step %d", maxStep)
			}
			vars = map[string]any{"history": cloneMessages(state.History)}
			return nil
		})
		return vars, err
	})
	toolPrepareNode := nodes.NewToolPrepare()
	observeNode := nodes.NewObserve()
	respondNode := nodes.NewRespond()

	if err := g.AddLambdaNode("prompt_input", promptInputNode); err != nil {
		return nil, err
	}

	if err := g.AddChatTemplateNode("prompt", promptNode); err != nil {
		return nil, err
	}

	if err := g.AddChatModelNode("model", modelNode); err != nil {
		return nil, err
	}

	if err := g.AddLambdaNode("tool_prepare", compose.CollectableLambda(func(ctx context.Context, stream *schema.StreamReader[*schema.Message]) (*schema.Message, error) {
		msg, err := collectAssistantMessage(stream)
		if err != nil {
			return nil, err
		}
		return toolPrepareNode.Collect(msg)
	}),
		compose.WithStatePostHandler(func(ctx context.Context, out *schema.Message, state *reactState) (*schema.Message, error) {
			if out == nil {
				return nil, fmt.Errorf("tool_prepare node: empty assistant message")
			}
			state.Assistant = cloneMessage(out)
			return out, nil
		}),
	); err != nil {
		return nil, err
	}

	if err := g.AddToolsNode("tool_call", toolNode); err != nil {
		return nil, err
	}

	if err := g.AddLambdaNode("observe", compose.InvokableLambda(func(ctx context.Context, toolMessages []*schema.Message) (*reactState, error) {
		var next *reactState
		err := compose.ProcessState[*reactState](ctx, func(_ context.Context, state *reactState) error {
			if state == nil || state.Assistant == nil {
				return fmt.Errorf("observe node: missing assistant state")
			}
			history, steps, err := observeNode.Run(state.History, state.Assistant, toolMessages, state.Steps)
			if err != nil {
				return err
			}
			next = &reactState{History: history, Steps: steps}
			return nil
		})
		return next, err
	})); err != nil {
		return nil, err
	}

	if err := g.AddLambdaNode("respond", compose.TransformableLambda(func(ctx context.Context, stream *schema.StreamReader[*schema.Message]) (*schema.StreamReader[*schema.Message], error) {
		return schema.StreamReaderWithConvert(stream, func(msg *schema.Message) (*schema.Message, error) {
			return respondNode.StreamMessage(msg)
		}), nil
	})); err != nil {
		return nil, err
	}

	if err := g.AddBranch("model", compose.NewStreamGraphBranch(func(ctx context.Context, stream *schema.StreamReader[*schema.Message]) (string, error) {
		hasToolCalls, err := streamHasToolCalls(stream)
		if err != nil {
			return "", err
		}
		if hasToolCalls {
			return "tool_prepare", nil
		}
		return "respond", nil
	}, map[string]bool{"tool_prepare": true, "respond": true})); err != nil {
		return nil, err
	}

	if err := g.AddEdge(compose.START, "prompt_input"); err != nil {
		return nil, err
	}
	if err := g.AddEdge("prompt_input", "prompt"); err != nil {
		return nil, err
	}
	if err := g.AddEdge("prompt", "model"); err != nil {
		return nil, err
	}
	if err := g.AddEdge("tool_prepare", "tool_call"); err != nil {
		return nil, err
	}
	if err := g.AddEdge("tool_call", "observe"); err != nil {
		return nil, err
	}
	if err := g.AddEdge("observe", "prompt_input"); err != nil {
		return nil, err
	}
	if err := g.AddEdge("respond", compose.END); err != nil {
		return nil, err
	}

	return g.Compile(context.Background(), compose.WithMaxRunSteps(maxStep*6+6))
}
