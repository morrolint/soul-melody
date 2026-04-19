package nodes

import (
	"context"
	"testing"

	"github.com/Lint/soul-melody/internal/agent"
	"github.com/Lint/soul-melody/internal/cozeloop"
	"github.com/cloudwego/eino/schema"
	"github.com/coze-dev/cozeloop-go/entity"
	cozeloopsdk "github.com/coze-dev/cozeloop-go"
)

type stubPromptClient struct {
	getPrompt    func(ctx context.Context, param cozeloopsdk.GetPromptParam, options ...cozeloopsdk.GetPromptOption) (*entity.Prompt, error)
	promptFormat func(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloopsdk.PromptFormatOption) ([]*entity.Message, error)
}
func (s *stubPromptClient) GetPrompt(ctx context.Context, param cozeloopsdk.GetPromptParam, options ...cozeloopsdk.GetPromptOption) (*entity.Prompt, error) {
	return s.getPrompt(ctx, param, options...)
}
func (s *stubPromptClient) PromptFormat(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloopsdk.PromptFormatOption) ([]*entity.Message, error) {
	return s.promptFormat(ctx, prompt, variables, options...)
}
func (s *stubPromptClient) Flush(ctx context.Context) {}
func (s *stubPromptClient) Close(ctx context.Context) {}

func TestPromptFormatUsesTracerResolvedMessages(t *testing.T) {
	content := "coze system"
	node := NewPrompt(cozeloop.NewAdapter(&stubPromptClient{
		getPrompt: func(ctx context.Context, param cozeloopsdk.GetPromptParam, options ...cozeloopsdk.GetPromptOption) (*entity.Prompt, error) {
			return &entity.Prompt{PromptKey: param.PromptKey}, nil
		},
		promptFormat: func(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloopsdk.PromptFormatOption) ([]*entity.Message, error) {
			return []*entity.Message{{Role: entity.RoleSystem, Content: &content}}, nil
		},
	}), &agent.Spec{
		Prompt: agent.PromptDef{Key: "chat-key"},
	})

	msgs, err := node.Format(context.Background(), map[string]any{
		"history": []*schema.Message{schema.UserMessage("hi")},
	})
	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}
	if len(msgs) != 2 || msgs[0].Role != schema.System || msgs[0].Content != "coze system" || msgs[1].Content != "hi" {
		t.Fatalf("unexpected messages: %#v", msgs)
	}
}
