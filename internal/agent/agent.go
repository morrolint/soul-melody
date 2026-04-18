package agent

import (
	"context"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

// Config 用于创建 Agent 的配置
type Config struct {
	SystemPrompt string
	MaxStep      int
}

// NewAgent creates a ReAct agent with streaming support.
func NewAgent(ctx context.Context, chatModel model.ToolCallingChatModel, musicTool tool.InvokableTool, cfg *Config) (*react.Agent, error) {
	if cfg == nil {
		cfg = &Config{}
	}
	if cfg.MaxStep == 0 {
		cfg.MaxStep = 10
	}
	if cfg.SystemPrompt == "" {
		cfg.SystemPrompt = "You are Soul Melody, a creative companion who can help users create music and have meaningful conversations. " +
			"When users want to generate music, use the generate_music tool."
	}

	return react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: []tool.BaseTool{musicTool},
		},
		MaxStep: cfg.MaxStep,
		MessageModifier: func(ctx context.Context, input []*schema.Message) []*schema.Message {
			res := make([]*schema.Message, 0, len(input)+1)
			res = append(res, schema.SystemMessage(cfg.SystemPrompt))
			res = append(res, input...)
			return res
		},
	})
}

// Generate 非流式生成（保留兼容性）
func Generate(ctx context.Context, agent *react.Agent, messages []*schema.Message) (*schema.Message, error) {
	return agent.Generate(ctx, messages)
}

// Stream 流式生成
func Stream(ctx context.Context, agent *react.Agent, messages []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
	return agent.Stream(ctx, messages)
}

// LoadAgent 从配置加载 Agent（未来扩展用）
func LoadAgent(ctx context.Context, chatModel model.ToolCallingChatModel, musicTool tool.InvokableTool, cfg *Config) (*react.Agent, error) {
	return NewAgent(ctx, chatModel, musicTool, cfg)
}
