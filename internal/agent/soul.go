package agent

import (
	"context"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

// NewSoulAgent creates a ReAct agent for Soul Melody.
func NewSoulAgent(ctx context.Context, chatModel model.ToolCallingChatModel, musicTool tool.InvokableTool) (*react.Agent, error) {
	return react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: []tool.BaseTool{musicTool},
		},
		MaxStep: 10,
		MessageModifier: func(ctx context.Context, input []*schema.Message) []*schema.Message {
			res := make([]*schema.Message, 0, len(input)+1)
			res = append(res, schema.SystemMessage(
				"You are Soul Melody, a creative companion who can help users create music and have meaningful conversations. "+
					"When users want to generate music, use the generate_music tool.",
			))
			res = append(res, input...)
			return res
		},
	})
}
