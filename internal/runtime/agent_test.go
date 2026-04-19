package runtime

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/Lint/soul-melody/internal/agent"
	"github.com/cloudwego/eino/schema"
)

type stubGraphRunner struct {
	generate func(ctx context.Context, messages []*schema.Message) (*schema.Message, error)
	stream   func(ctx context.Context, messages []*schema.Message) (*schema.StreamReader[*schema.Message], error)
}

func (s *stubGraphRunner) Generate(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	return s.generate(ctx, messages)
}

func (s *stubGraphRunner) Stream(ctx context.Context, messages []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
	return s.stream(ctx, messages)
}

type stubSessionStore struct {
	sessions   map[string]*Session
	loadErr    error
	saveErr    error
	resetErr   error
	saveCount  int
	resetCount int
}

func newStubSessionStore() *stubSessionStore {
	return &stubSessionStore{sessions: map[string]*Session{}}
}

func (s *stubSessionStore) Load(ctx context.Context, sessionID string) (*Session, error) {
	_ = ctx
	if s.loadErr != nil {
		return nil, s.loadErr
	}
	session, ok := s.sessions[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}
	clone := *session
	clone.History = append([]*schema.Message(nil), session.History...)
	return &clone, nil
}

func (s *stubSessionStore) Save(ctx context.Context, session *Session) error {
	_ = ctx
	if s.saveErr != nil {
		return s.saveErr
	}
	clone := *session
	clone.History = append([]*schema.Message(nil), session.History...)
	s.sessions[session.ID] = &clone
	s.saveCount++
	return nil
}

func (s *stubSessionStore) Reset(ctx context.Context, sessionID string) error {
	_ = ctx
	if s.resetErr != nil {
		return s.resetErr
	}
	s.sessions[sessionID] = &Session{ID: sessionID}
	s.resetCount++
	return nil
}

func TestAgentRuntimeStartAndGenerate(t *testing.T) {
	store := newStubSessionStore()
	graph := &stubGraphRunner{
		generate: func(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
			if len(messages) != 1 || messages[0].Role != schema.User {
				t.Fatalf("unexpected messages: %#v", messages)
			}
			return schema.AssistantMessage("hello", nil), nil
		},
	}

	rt := NewAgentRuntime("agent-1", &agent.Spec{Name: "soul"}, graph, store)
	if err := rt.Start(context.Background(), "session-1"); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if rt.Status() != StatusRunning {
		t.Fatalf("unexpected status: %s", rt.Status())
	}

	msg, err := rt.Generate(context.Background(), "session-1", "hi")
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if msg.Content != "hello" {
		t.Fatalf("unexpected assistant content: %q", msg.Content)
	}

	saved := store.sessions["session-1"]
	if len(saved.History) != 2 {
		t.Fatalf("expected 2 history messages, got %d", len(saved.History))
	}
}

func TestAgentRuntimeGenerateRequiresRunning(t *testing.T) {
	rt := NewAgentRuntime("agent-1", nil, &stubGraphRunner{}, newStubSessionStore())
	if _, err := rt.Generate(context.Background(), "session-1", "hi"); err == nil {
		t.Fatal("expected invalid state error")
	}
}

func TestAgentRuntimeStreamPersistsAssistantOnEOF(t *testing.T) {
	store := newStubSessionStore()
	graph := &stubGraphRunner{
		stream: func(ctx context.Context, messages []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
			reader, writer := schema.Pipe[*schema.Message](0)
			go func() {
				defer writer.Close()
				writer.Send(schema.AssistantMessage("hel", nil), nil)
				writer.Send(schema.AssistantMessage("lo", nil), nil)
			}()
			return reader, nil
		},
	}

	rt := NewAgentRuntime("agent-1", nil, graph, store)
	if err := rt.Start(context.Background(), "session-1"); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	stream, err := rt.Stream(context.Background(), "session-1", "hi")
	if err != nil {
		t.Fatalf("Stream returned error: %v", err)
	}

	for {
		_, recvErr := stream.Recv()
		if errors.Is(recvErr, io.EOF) {
			break
		}
		if recvErr != nil {
			t.Fatalf("unexpected stream error: %v", recvErr)
		}
	}

	saved := store.sessions["session-1"]
	if len(saved.History) != 2 {
		t.Fatalf("expected 2 history messages, got %d", len(saved.History))
	}
	if saved.History[1].Content != "hello" {
		t.Fatalf("unexpected assistant history: %q", saved.History[1].Content)
	}
}

func TestAgentRuntimeStreamDoesNotPersistPartialAssistantOnError(t *testing.T) {
	store := newStubSessionStore()
	graph := &stubGraphRunner{
		stream: func(ctx context.Context, messages []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
			reader, writer := schema.Pipe[*schema.Message](0)
			go func() {
				defer writer.Close()
				writer.Send(schema.AssistantMessage("hel", nil), nil)
				writer.Send(nil, errors.New("boom"))
			}()
			return reader, nil
		},
	}

	rt := NewAgentRuntime("agent-1", nil, graph, store)
	if err := rt.Start(context.Background(), "session-1"); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	stream, err := rt.Stream(context.Background(), "session-1", "hi")
	if err != nil {
		t.Fatalf("Stream returned error: %v", err)
	}
	for {
		_, recvErr := stream.Recv()
		if recvErr != nil {
			break
		}
	}

	saved := store.sessions["session-1"]
	if len(saved.History) != 1 {
		t.Fatalf("expected only user message to persist, got %d", len(saved.History))
	}
}

func TestAgentRuntimeReset(t *testing.T) {
	store := newStubSessionStore()
	graph := &stubGraphRunner{}
	rt := NewAgentRuntime("agent-1", nil, graph, store)
	if err := rt.Start(context.Background(), "session-1"); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if err := rt.Reset(context.Background(), "session-1"); err != nil {
		t.Fatalf("Reset returned error: %v", err)
	}
	if store.resetCount != 1 {
		t.Fatalf("expected reset to be called once, got %d", store.resetCount)
	}
}

func TestAgentRuntimeStop(t *testing.T) {
	rt := NewAgentRuntime("agent-1", nil, &stubGraphRunner{}, newStubSessionStore())
	if err := rt.Start(context.Background(), "session-1"); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if err := rt.Stop(context.Background()); err != nil {
		t.Fatalf("Stop returned error: %v", err)
	}
	if rt.Status() != StatusStopped {
		t.Fatalf("unexpected status: %s", rt.Status())
	}
}
