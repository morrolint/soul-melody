package cozeloop

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/Lint/soul-melody/internal/agent"
	"github.com/cloudwego/eino/schema"
	"github.com/coze-dev/cozeloop-go"
	"github.com/coze-dev/cozeloop-go/entity"
)

type stubClient struct {
	getPrompt    func(ctx context.Context, param cozeloop.GetPromptParam, options ...cozeloop.GetPromptOption) (*entity.Prompt, error)
	promptFormat func(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloop.PromptFormatOption) ([]*entity.Message, error)
}

func (s *stubClient) GetPrompt(ctx context.Context, param cozeloop.GetPromptParam, options ...cozeloop.GetPromptOption) (*entity.Prompt, error) {
	return s.getPrompt(ctx, param, options...)
}
func (s *stubClient) PromptFormat(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloop.PromptFormatOption) ([]*entity.Message, error) {
	return s.promptFormat(ctx, prompt, variables, options...)
}
func (s *stubClient) Flush(ctx context.Context) {}
func (s *stubClient) Close(ctx context.Context) {}

func TestNewAdapterFromEnvFallsBackToNoop(t *testing.T) {
	t.Setenv("COZELOOP_WORKSPACE_ID", "")
	t.Setenv("COZELOOP_API_TOKEN", "")
	t.Setenv("COZELOOP_JWT_OAUTH_CLIENT_ID", "")
	t.Setenv("COZELOOP_JWT_OAUTH_PRIVATE_KEY", "")
	t.Setenv("COZELOOP_JWT_OAUTH_PUBLIC_KEY_ID", "")

	adapter, err := NewAdapterFromEnv()
	if err != nil {
		t.Fatalf("NewAdapterFromEnv returned error: %v", err)
	}
	if adapter.Enabled() {
		t.Fatal("expected adapter to be disabled without env")
	}
}

func TestResolvePromptMessagesUsesCozeWhenAvailable(t *testing.T) {
	content := "coze system"
	var gotPromptKey string
	adapter := NewAdapter(&stubClient{
		getPrompt: func(ctx context.Context, param cozeloop.GetPromptParam, options ...cozeloop.GetPromptOption) (*entity.Prompt, error) {
			gotPromptKey = param.PromptKey
			return &entity.Prompt{PromptKey: param.PromptKey, Version: param.Version}, nil
		},
		promptFormat: func(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloop.PromptFormatOption) ([]*entity.Message, error) {
			return []*entity.Message{{Role: entity.RoleSystem, Content: &content}}, nil
		},
	})

	resolved := adapter.ResolvePromptMessages(context.Background(), &agent.Spec{
		Prompt: agent.PromptDef{Key: "system-key", Version: "1"},
	}, []*schema.Message{schema.UserMessage("hi")}, map[string]any{"history": []*schema.Message{schema.UserMessage("hi")}})
	if !resolved.FromCoze || resolved.Prompt == nil {
		t.Fatalf("unexpected resolved prompt: %#v", resolved)
	}
	if len(resolved.Messages) != 2 || resolved.Messages[0].Content != "coze system" || resolved.Messages[1].Content != "hi" {
		t.Fatalf("unexpected resolved messages: %#v", resolved.Messages)
	}
	if gotPromptKey != "system-key" {
		t.Fatalf("expected global prompt key, got %q", gotPromptKey)
	}
}

func TestResolvePromptMessagesPrefersChatNodePromptKey(t *testing.T) {
	content := "chat prompt"
	var gotPromptKey string
	adapter := NewAdapter(&stubClient{
		getPrompt: func(ctx context.Context, param cozeloop.GetPromptParam, options ...cozeloop.GetPromptOption) (*entity.Prompt, error) {
			gotPromptKey = param.PromptKey
			return &entity.Prompt{PromptKey: param.PromptKey, Version: param.Version}, nil
		},
		promptFormat: func(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloop.PromptFormatOption) ([]*entity.Message, error) {
			return []*entity.Message{{Role: entity.RoleSystem, Content: &content}}, nil
		},
	})

	resolved := adapter.ResolvePromptMessages(context.Background(), &agent.Spec{
		Prompt: agent.PromptDef{Key: "system-key", Version: "1", SystemPrompt: "local prompt"},
		Nodes: agent.NodesConfig{
			ChatNode: agent.NodeConfig{PromptKey: "chat-key"},
		},
	}, nil, nil)
	if !resolved.FromCoze || len(resolved.Messages) != 1 || resolved.Messages[0].Content != "chat prompt" {
		t.Fatalf("unexpected resolved prompt: %#v", resolved)
	}
	if gotPromptKey != "chat-key" {
		t.Fatalf("expected chat prompt key override, got %q", gotPromptKey)
	}
}

func TestResolvePromptMessagesFallsBackToLocal(t *testing.T) {
	adapter := NewAdapter(&stubClient{
		getPrompt: func(ctx context.Context, param cozeloop.GetPromptParam, options ...cozeloop.GetPromptOption) (*entity.Prompt, error) {
			return nil, errors.New("boom")
		},
		promptFormat: func(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloop.PromptFormatOption) ([]*entity.Message, error) {
			return nil, nil
		},
	})

	resolved := adapter.ResolvePromptMessages(context.Background(), &agent.Spec{
		Prompt: agent.PromptDef{Key: "system-key", SystemPrompt: "local prompt"},
	}, []*schema.Message{schema.UserMessage("hi")}, map[string]any{"history": []*schema.Message{schema.UserMessage("hi")}})
	if len(resolved.Messages) != 2 || resolved.Messages[0].Content != "local prompt" || resolved.Messages[1].Content != "hi" {
		t.Fatalf("expected local fallback, got %#v", resolved.Messages)
	}
}

func TestHasCozeLoopEnv(t *testing.T) {
	for _, key := range []string{
		"COZELOOP_WORKSPACE_ID",
		"COZELOOP_API_TOKEN",
		"COZELOOP_JWT_OAUTH_CLIENT_ID",
		"COZELOOP_JWT_OAUTH_PRIVATE_KEY",
		"COZELOOP_JWT_OAUTH_PUBLIC_KEY_ID",
	} {
		_ = os.Unsetenv(key)
	}
	if hasCozeLoopEnv() {
		t.Fatal("expected env check to fail without configuration")
	}
}
