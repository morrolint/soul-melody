package graph

import (
	"context"
	"fmt"

	"github.com/Lint/soul-melody/internal/graph/nodes"
	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func buildGenerateGraph(promptNode *nodes.Prompt, modelNode einomodel.ToolCallingChatModel, toolNode *compose.ToolsNode, maxStep int) (compose.Runnable[*reactState, *schema.Message], error) {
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
	observeNode := nodes.NewObserve()
	respondNode := nodes.NewRespond()

	if err := g.AddLambdaNode("prompt_input", promptInputNode); err != nil {
		return nil, err
	}

	if err := g.AddChatTemplateNode("prompt", promptNode); err != nil {
		return nil, err
	}

	if err := g.AddChatModelNode("model", modelNode,
		compose.WithStatePostHandler(func(ctx context.Context, out *schema.Message, state *reactState) (*schema.Message, error) {
			if out == nil {
				return nil, fmt.Errorf("model node: empty assistant message")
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
	}),
	); err != nil {
		return nil, err
	}

	if err := g.AddLambdaNode("respond", compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (*schema.Message, error) {
		return respondNode.FinalMessage(msg)
	})); err != nil {
		return nil, err
	}

	if err := g.AddBranch("model", compose.NewGraphBranch(func(ctx context.Context, msg *schema.Message) (string, error) {
		if msg == nil {
			return "", fmt.Errorf("model branch: empty result")
		}
		if len(msg.ToolCalls) > 0 {
			return "tool_call", nil
		}
		return "respond", nil
	}, map[string]bool{"tool_call": true, "respond": true})); err != nil {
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
	if err := g.AddEdge("tool_call", "observe"); err != nil {
		return nil, err
	}
	if err := g.AddEdge("observe", "prompt_input"); err != nil {
		return nil, err
	}
	if err := g.AddEdge("respond", compose.END); err != nil {
		return nil, err
	}

	return g.Compile(context.Background(), compose.WithMaxRunSteps(maxStep*5+5))
}
