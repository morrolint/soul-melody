package runtime

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Lint/soul-melody/internal/agent"
	"github.com/Lint/soul-melody/internal/cozeloop"
	"github.com/Lint/soul-melody/internal/graph"
	"github.com/Lint/soul-melody/internal/graph/nodes"
	llm "github.com/Lint/soul-melody/internal/llm"
	"github.com/Lint/soul-melody/internal/tools"
	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type Builder struct {
	tracer *cozeloop.Adapter
}

func NewBuilder(opts ...func(*Builder)) *Builder {
	builder := &Builder{tracer: cozeloop.NewAdapter(nil)}
	for _, opt := range opts {
		opt(builder)
	}
	return builder
}

func WithTracer(tracer *cozeloop.Adapter) func(*Builder) {
	return func(b *Builder) {
		if tracer != nil {
			b.tracer = tracer
		}
	}
}

func (b *Builder) Build(ctx context.Context, spec *agent.Spec, apiKey string, sessionStore SessionStore) (*AgentRuntime, error) {
	if sessionStore == nil {
		return nil, fmt.Errorf("build agent runtime: nil session store")
	}

	chatModel, err := newChatModel(apiKey, spec)
	if err != nil {
		return nil, err
	}

	enabledTools := newTools(apiKey, spec)
	b.tracer.RegisterEinoCallback()
	promptNode := nodes.NewPrompt(b.tracer, spec)
	modelNode, err := bindToolsToModel(chatModel, enabledTools)
	if err != nil {
		return nil, fmt.Errorf("build agent runtime: %w", err)
	}
	toolNode, err := compose.NewToolNode(ctx, &compose.ToolsNodeConfig{Tools: enabledTools})
	if err != nil {
		return nil, fmt.Errorf("build agent runtime: %w", err)
	}
	graphRunner, err := graph.NewReactGraphRunner(promptNode, modelNode, toolNode, runtimeMaxStep(spec))
	if err != nil {
		return nil, fmt.Errorf("build agent runtime: %w", err)
	}

	return NewAgentRuntime(newRuntimeID(spec), spec, graphRunner, sessionStore), nil
}

func newChatModel(apiKey string, spec *agent.Spec) (einomodel.ToolCallingChatModel, error) {
	modelConfig := agent.ModelConfig{Provider: "minimax", Model: "MiniMax-M2.1"}
	if spec != nil {
		modelConfig = spec.ResolveChatModel()
	}
	if strings.TrimSpace(modelConfig.Provider) == "" {
		modelConfig.Provider = "minimax"
	}
	if strings.TrimSpace(modelConfig.Model) == "" {
		modelConfig.Model = "MiniMax-M2.1"
	}

	switch strings.ToLower(modelConfig.Provider) {
	case "minimax":
		return llm.NewMiniMaxChatModelWithModel(apiKey, modelConfig.Model), nil
	default:
		return nil, fmt.Errorf("unsupported model provider: %s", modelConfig.Provider)
	}
}

func newTools(apiKey string, spec *agent.Spec) []tool.BaseTool {
	enabledTools := make([]tool.BaseTool, 0, 1)
	musicTool := tools.NewMusicTool(apiKey)
	if spec == nil || spec.IsToolEnabled("generate_music") {
		enabledTools = append(enabledTools, musicTool)
	}
	return enabledTools
}

func bindToolsToModel(chatModel einomodel.ToolCallingChatModel, tools []tool.BaseTool) (einomodel.ToolCallingChatModel, error) {
	toolInfos := make([]*schema.ToolInfo, 0, len(tools))
	for _, toolImpl := range tools {
		info, err := toolImpl.Info(context.Background())
		if err != nil {
			return nil, fmt.Errorf("inspect tool info: %w", err)
		}
		toolInfos = append(toolInfos, info)
	}

	modelWithTools, err := chatModel.WithTools(toolInfos)
	if err != nil {
		return nil, fmt.Errorf("bind tools to chat model: %w", err)
	}

	return modelWithTools, nil
}

func runtimeMaxStep(spec *agent.Spec) int {
	var runtimeCfg *agent.RuntimeConfig
	if spec != nil {
		runtimeCfg = spec.ToRuntimeConfig()
	}
	return agent.NormalizeRuntimeConfig(runtimeCfg, 0).MaxStep
}

func newRuntimeID(spec *agent.Spec) string {
	base := "runtime-agent"
	if spec != nil && strings.TrimSpace(spec.Name) != "" {
		base = spec.Name
	}
	return fmt.Sprintf("%s-%d", base, time.Now().UnixNano())
}
