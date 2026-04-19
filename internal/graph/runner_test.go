package graph

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/Lint/soul-melody/internal/agent"
	"github.com/Lint/soul-melody/internal/graph/nodes"
	einomodel "github.com/cloudwego/eino/components/model"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func TestReactGraphRunnerGenerateWithoutToolCall(t *testing.T) {
	model := &stubToolCallingModel{
		generate: func(ctx context.Context, input []*schema.Message, opts ...einomodel.Option) (*schema.Message, error) {
			return schema.AssistantMessage("final", nil), nil
		},
	}

	runner, err := newTestRunner(model, nil, 3)
	if err != nil {
		t.Fatalf("newTestRunner returned error: %v", err)
	}
	msg, err := runner.Generate(context.Background(), []*schema.Message{schema.UserMessage("hi")})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if msg.Content != "final" {
		t.Fatalf("unexpected content: %q", msg.Content)
	}
}

func TestReactGraphRunnerGenerateWithToolCall(t *testing.T) {
	call := 0
	model := &stubToolCallingModel{
		generate: func(ctx context.Context, input []*schema.Message, opts ...einomodel.Option) (*schema.Message, error) {
			call++
			if call == 1 {
				return schema.AssistantMessage("", []schema.ToolCall{{
					ID: "call-1",
					Function: schema.FunctionCall{
						Name:      "generate_music",
						Arguments: `{"prompt":"indie"}`,
					},
				}}), nil
			}
			if len(input) != 4 {
				t.Fatalf("expected system + user + assistant + tool history, got %d messages", len(input))
			}
			return schema.AssistantMessage("final answer", nil), nil
		},
	}

	runner, err := newTestRunner(model, []einotool.BaseTool{
		&nodesStubInvokableTool{
			name: "generate_music",
			run: func(ctx context.Context, arguments string, opts ...einotool.Option) (string, error) {
				return "tool result", nil
			},
		},
	}, 3)
	if err != nil {
		t.Fatalf("newTestRunner returned error: %v", err)
	}
	msg, err := runner.Generate(context.Background(), []*schema.Message{schema.UserMessage("hi")})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if msg.Content != "final answer" {
		t.Fatalf("unexpected content: %q", msg.Content)
	}
}

func TestReactGraphRunnerMaxStep(t *testing.T) {
	model := &stubToolCallingModel{
		generate: func(ctx context.Context, input []*schema.Message, opts ...einomodel.Option) (*schema.Message, error) {
			return schema.AssistantMessage("", []schema.ToolCall{{
				ID:       "call-1",
				Function: schema.FunctionCall{Name: "generate_music", Arguments: `{"prompt":"indie"}`},
			}}), nil
		},
	}

	runner, err := newTestRunner(model, []einotool.BaseTool{
		&nodesStubInvokableTool{name: "generate_music", run: func(ctx context.Context, arguments string, opts ...einotool.Option) (string, error) {
			return "tool result", nil
		}},
	}, 1)
	if err != nil {
		t.Fatalf("newTestRunner returned error: %v", err)
	}
	if _, err := runner.Generate(context.Background(), []*schema.Message{schema.UserMessage("hi")}); err == nil {
		t.Fatal("expected max step error")
	}
}

func TestReactGraphRunnerToolError(t *testing.T) {
	model := &stubToolCallingModel{
		generate: func(ctx context.Context, input []*schema.Message, opts ...einomodel.Option) (*schema.Message, error) {
			return schema.AssistantMessage("", []schema.ToolCall{{
				ID:       "call-1",
				Function: schema.FunctionCall{Name: "generate_music", Arguments: `{"prompt":"indie"}`},
			}}), nil
		},
	}

	runner, err := newTestRunner(model, []einotool.BaseTool{
		&nodesStubInvokableTool{name: "generate_music", run: func(ctx context.Context, arguments string, opts ...einotool.Option) (string, error) {
			return "", errors.New("boom")
		}},
	}, 2)
	if err != nil {
		t.Fatalf("newTestRunner returned error: %v", err)
	}
	if _, err := runner.Generate(context.Background(), []*schema.Message{schema.UserMessage("hi")}); err == nil {
		t.Fatal("expected tool error")
	}
}

func TestReactGraphRunnerStreamWithoutToolCall(t *testing.T) {
	model := &stubToolCallingModel{
		stream: func(ctx context.Context, input []*schema.Message, opts ...einomodel.Option) (*schema.StreamReader[*schema.Message], error) {
			reader, writer := schema.Pipe[*schema.Message](2)
			go func() {
				defer writer.Close()
				writer.Send(schema.AssistantMessage("fi", nil), nil)
				writer.Send(schema.AssistantMessage("nal", nil), nil)
			}()
			return reader, nil
		},
	}

	runner, err := newTestRunner(model, nil, 2)
	if err != nil {
		t.Fatalf("newTestRunner returned error: %v", err)
	}
	stream, err := runner.Stream(context.Background(), []*schema.Message{schema.UserMessage("hi")})
	if err != nil {
		t.Fatalf("Stream returned error: %v", err)
	}
	defer stream.Close()

	msg1, err := stream.Recv()
	if err != nil {
		t.Fatalf("Recv returned error: %v", err)
	}
	msg2, err := stream.Recv()
	if err != nil {
		t.Fatalf("Recv returned error: %v", err)
	}
	if msg1.Content+msg2.Content != "final" {
		t.Fatalf("unexpected content: %q", msg1.Content+msg2.Content)
	}
	if _, err := stream.Recv(); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestReactGraphRunnerStreamAfterToolCall(t *testing.T) {
	call := 0
	model := &stubToolCallingModel{
		stream: func(ctx context.Context, input []*schema.Message, opts ...einomodel.Option) (*schema.StreamReader[*schema.Message], error) {
			call++
			reader, writer := schema.Pipe[*schema.Message](4)
			go func() {
				defer writer.Close()
				if call == 1 {
					writer.Send(schema.AssistantMessage("", []schema.ToolCall{{
						ID: "call-1",
						Function: schema.FunctionCall{
							Name:      "generate_music",
							Arguments: `{"prompt":"indie"}`,
						},
					}}), nil)
					return
				}
				writer.Send(schema.AssistantMessage("fi", nil), nil)
				writer.Send(schema.AssistantMessage("nal", nil), nil)
			}()
			return reader, nil
		},
	}

	runner, err := newTestRunner(model, []einotool.BaseTool{
		&nodesStubInvokableTool{name: "generate_music", run: func(ctx context.Context, arguments string, opts ...einotool.Option) (string, error) {
			return "tool result", nil
		}},
	}, 3)
	if err != nil {
		t.Fatalf("newTestRunner returned error: %v", err)
	}
	stream, err := runner.Stream(context.Background(), []*schema.Message{schema.UserMessage("hi")})
	if err != nil {
		t.Fatalf("Stream returned error: %v", err)
	}
	defer stream.Close()

	msg1, err := stream.Recv()
	if err != nil {
		t.Fatalf("Recv returned error: %v", err)
	}
	msg2, err := stream.Recv()
	if err != nil {
		t.Fatalf("Recv returned error: %v", err)
	}
	if msg1.Content+msg2.Content != "final" {
		t.Fatalf("unexpected streamed content: %q", msg1.Content+msg2.Content)
	}
	if _, err := stream.Recv(); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
	if call != 2 {
		t.Fatalf("expected 2 streaming rounds, got %d", call)
	}
}

func newTestRunner(model einomodel.ToolCallingChatModel, tools []einotool.BaseTool, maxStep int) (*ReactGraphRunner, error) {
	toolsNode, err := compose.NewToolNode(context.Background(), &compose.ToolsNodeConfig{Tools: tools})
	if err != nil {
		return nil, err
	}
	return NewReactGraphRunner(nodes.NewPrompt(nil, &agent.Spec{
		Prompt: agent.PromptDef{SystemPrompt: "system"},
	}), model, toolsNode, maxStep)
}

type nodesStubInvokableTool struct {
	name string
	run  func(ctx context.Context, arguments string, opts ...einotool.Option) (string, error)
}

func (s *nodesStubInvokableTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{Name: s.name}, nil
}

func (s *nodesStubInvokableTool) InvokableRun(ctx context.Context, arguments string, opts ...einotool.Option) (string, error) {
	return s.run(ctx, arguments, opts...)
}

type stubToolCallingModel struct {
	generate  func(ctx context.Context, input []*schema.Message, opts ...einomodel.Option) (*schema.Message, error)
	stream    func(ctx context.Context, input []*schema.Message, opts ...einomodel.Option) (*schema.StreamReader[*schema.Message], error)
	withTools func(tools []*schema.ToolInfo) (einomodel.ToolCallingChatModel, error)
}

func (s *stubToolCallingModel) Generate(ctx context.Context, input []*schema.Message, opts ...einomodel.Option) (*schema.Message, error) {
	return s.generate(ctx, input, opts...)
}

func (s *stubToolCallingModel) Stream(ctx context.Context, input []*schema.Message, opts ...einomodel.Option) (*schema.StreamReader[*schema.Message], error) {
	if s.stream == nil {
		reader, writer := schema.Pipe[*schema.Message](1)
		go func() {
			defer writer.Close()
			writer.Send(schema.AssistantMessage("stream", nil), nil)
		}()
		return reader, nil
	}
	return s.stream(ctx, input, opts...)
}

func (s *stubToolCallingModel) BindTools(ctx context.Context, tools []*schema.ToolInfo) error {
	return nil
}

func (s *stubToolCallingModel) WithTools(tools []*schema.ToolInfo) (einomodel.ToolCallingChatModel, error) {
	if s.withTools != nil {
		return s.withTools(tools)
	}
	return s, nil
}
