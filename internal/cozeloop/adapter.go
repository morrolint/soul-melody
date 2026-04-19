package cozeloop

import (
	"context"
	"os"
	"strings"
	"sync"

	"github.com/Lint/soul-melody/internal/agent"
	einoloop "github.com/cloudwego/eino-ext/callbacks/cozeloop"
	einocallbacks "github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/schema"
	"github.com/coze-dev/cozeloop-go"
	"github.com/coze-dev/cozeloop-go/entity"
)

type Client interface {
	GetPrompt(ctx context.Context, param cozeloop.GetPromptParam, options ...cozeloop.GetPromptOption) (*entity.Prompt, error)
	PromptFormat(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloop.PromptFormatOption) ([]*entity.Message, error)
	Flush(ctx context.Context)
	Close(ctx context.Context)
}

type Adapter struct {
	client Client
}

var registerEinoCallbackOnce sync.Once

type ResolvedMessages struct {
	Messages []*schema.Message
	Prompt   *entity.Prompt
	FromCoze bool
}

func NewAdapter(client Client) *Adapter {
	if client == nil {
		return &Adapter{client: &noopClient{}}
	}
	return &Adapter{client: client}
}

func NewAdapterFromEnv() (*Adapter, error) {
	if !hasCozeLoopEnv() {
		return NewAdapter(nil), nil
	}

	client, err := cozeloop.NewClient(cozeloop.WithPromptTrace(true))
	if err != nil {
		return NewAdapter(nil), err
	}
	return NewAdapter(&sdkClient{client: client}), nil
}

func (a *Adapter) Enabled() bool {
	_, ok := a.client.(*noopClient)
	return !ok
}

func (a *Adapter) RegisterEinoCallback() {
	client := a.loopClient()
	if client == nil {
		return
	}

	registerEinoCallbackOnce.Do(func() {
		einocallbacks.AppendGlobalHandlers(einoloop.NewLoopHandler(client))
	})
}

func (a *Adapter) ResolvePromptMessages(ctx context.Context, spec *agent.Spec, history []*schema.Message, variables map[string]any) ResolvedMessages {
	effectivePrompt := resolvePromptDef(spec)
	localMessages := localPromptMessages(strings.TrimSpace(effectivePrompt.SystemPrompt), history)
	if strings.TrimSpace(effectivePrompt.Key) == "" || !a.Enabled() {
		return ResolvedMessages{Messages: localMessages}
	}

	prompt, err := a.client.GetPrompt(ctx, cozeloop.GetPromptParam{
		PromptKey: effectivePrompt.Key,
		Version:   effectivePrompt.Version,
	})
	if err != nil || prompt == nil {
		return ResolvedMessages{Messages: localMessages}
	}

	messages, err := a.client.PromptFormat(ctx, prompt, variables)
	if err != nil {
		return ResolvedMessages{Messages: localMessages, Prompt: prompt}
	}

	rendered := cozeMessagesToSchema(messages)
	if len(rendered) == 0 {
		return ResolvedMessages{Messages: localMessages, Prompt: prompt}
	}

	rendered = append(rendered, cloneSchemaMessages(history)...)
	return ResolvedMessages{
		Messages: rendered,
		Prompt:   prompt,
		FromCoze: true,
	}
}

func (a *Adapter) Flush(ctx context.Context) {
	a.client.Flush(ctx)
}

func (a *Adapter) Close(ctx context.Context) {
	a.client.Close(ctx)
}

func (a *Adapter) loopClient() cozeloop.Client {
	sdk, ok := a.client.(*sdkClient)
	if !ok {
		return nil
	}
	return sdk.client
}

func resolveLocalPrompt(spec *agent.Spec) string {
	return strings.TrimSpace(resolvePromptDef(spec).SystemPrompt)
}

func localPromptMessages(systemPrompt string, history []*schema.Message) []*schema.Message {
	messages := make([]*schema.Message, 0, len(history)+1)
	if systemPrompt != "" {
		messages = append(messages, schema.SystemMessage(systemPrompt))
	}
	return append(messages, cloneSchemaMessages(history)...)
}

func cloneSchemaMessages(messages []*schema.Message) []*schema.Message {
	if len(messages) == 0 {
		return nil
	}
	cloned := make([]*schema.Message, 0, len(messages))
	for _, msg := range messages {
		if msg == nil {
			continue
		}
		copied := *msg
		if len(msg.ToolCalls) > 0 {
			copied.ToolCalls = append([]schema.ToolCall(nil), msg.ToolCalls...)
		}
		cloned = append(cloned, &copied)
	}
	return cloned
}

func cozeMessagesToSchema(messages []*entity.Message) []*schema.Message {
	if len(messages) == 0 {
		return nil
	}
	out := make([]*schema.Message, 0, len(messages))
	for _, message := range messages {
		if message == nil {
			continue
		}
		schemaMsg := &schema.Message{
			Role:            cozeRoleToSchemaRole(message.Role),
			ReasoningContent: stringValue(message.ReasoningContent),
			Content:         stringValue(message.Content),
		}
		if message.ToolCallID != nil {
			schemaMsg.ToolCallID = *message.ToolCallID
		}
		if len(message.ToolCalls) > 0 {
			schemaMsg.ToolCalls = make([]schema.ToolCall, 0, len(message.ToolCalls))
			for _, toolCall := range message.ToolCalls {
				if toolCall == nil || toolCall.FunctionCall == nil {
					continue
				}
				schemaMsg.ToolCalls = append(schemaMsg.ToolCalls, schema.ToolCall{
					ID: toolCall.ID,
					Function: schema.FunctionCall{
						Name:      toolCall.FunctionCall.Name,
						Arguments: stringValue(toolCall.FunctionCall.Arguments),
					},
				})
			}
		}
		out = append(out, schemaMsg)
	}
	return out
}

func cozeRoleToSchemaRole(role entity.Role) schema.RoleType {
	switch role {
	case entity.RoleSystem:
		return schema.System
	case entity.RoleAssistant:
		return schema.Assistant
	case entity.RoleTool:
		return schema.Tool
	default:
		return schema.User
	}
}

func stringValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func resolvePromptDef(spec *agent.Spec) agent.PromptDef {
	if spec == nil {
		return agent.PromptDef{}
	}
	return spec.ResolveChatPrompt()
}

func hasCozeLoopEnv() bool {
	if strings.TrimSpace(os.Getenv("COZELOOP_WORKSPACE_ID")) == "" {
		return false
	}
	if strings.TrimSpace(os.Getenv("COZELOOP_API_TOKEN")) != "" {
		return true
	}

	return strings.TrimSpace(os.Getenv("COZELOOP_JWT_OAUTH_CLIENT_ID")) != "" &&
		strings.TrimSpace(os.Getenv("COZELOOP_JWT_OAUTH_PRIVATE_KEY")) != "" &&
		strings.TrimSpace(os.Getenv("COZELOOP_JWT_OAUTH_PUBLIC_KEY_ID")) != ""
}

type noopClient struct{}

func (n *noopClient) GetPrompt(ctx context.Context, param cozeloop.GetPromptParam, options ...cozeloop.GetPromptOption) (*entity.Prompt, error) {
	return nil, nil
}

func (n *noopClient) PromptFormat(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloop.PromptFormatOption) ([]*entity.Message, error) {
	return nil, nil
}

func (n *noopClient) Flush(ctx context.Context) {}
func (n *noopClient) Close(ctx context.Context) {}

type sdkClient struct {
	client cozeloop.Client
}

func (s *sdkClient) GetPrompt(ctx context.Context, param cozeloop.GetPromptParam, options ...cozeloop.GetPromptOption) (*entity.Prompt, error) {
	return s.client.GetPrompt(ctx, param, options...)
}

func (s *sdkClient) PromptFormat(ctx context.Context, prompt *entity.Prompt, variables map[string]any, options ...cozeloop.PromptFormatOption) ([]*entity.Message, error) {
	return s.client.PromptFormat(ctx, prompt, variables, options...)
}

func (s *sdkClient) Flush(ctx context.Context) {
	s.client.Flush(ctx)
}

func (s *sdkClient) Close(ctx context.Context) {
	s.client.Close(ctx)
}
