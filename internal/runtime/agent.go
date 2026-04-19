package runtime

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/Lint/soul-melody/internal/agent"
	"github.com/cloudwego/eino/schema"
)

type Status string

const (
	StatusCreated  Status = "created"
	StatusStarting Status = "starting"
	StatusRunning  Status = "running"
	StatusStopping Status = "stopping"
	StatusStopped  Status = "stopped"
	StatusFailed   Status = "failed"
)

var ErrInvalidState = errors.New("invalid agent runtime state")

type Snapshot struct {
	ID               string
	Status           Status
	CurrentSessionID string
	StartedAt        *time.Time
	StoppedAt        *time.Time
	LastError        string
	SpecName         string
	SpecVersion      string
}

type GraphRunner interface {
	Generate(ctx context.Context, messages []*schema.Message) (*schema.Message, error)
	Stream(ctx context.Context, messages []*schema.Message) (*schema.StreamReader[*schema.Message], error)
}

type AgentRuntime struct {
	mu               sync.RWMutex
	id               string
	status           Status
	spec             *agent.Spec
	graph            GraphRunner
	sessionStore     SessionStore
	currentSessionID string
	lastError        error
	startedAt        *time.Time
	stoppedAt        *time.Time
}

func NewAgentRuntime(id string, spec *agent.Spec, graph GraphRunner, sessionStore SessionStore) *AgentRuntime {
	return &AgentRuntime{
		id:           id,
		status:       StatusCreated,
		spec:         spec,
		graph:        graph,
		sessionStore: sessionStore,
	}
}

func (a *AgentRuntime) Start(ctx context.Context, sessionID string) error {
	if strings.TrimSpace(sessionID) == "" {
		return a.recordError(fmt.Errorf("start agent runtime: empty session id"))
	}

	a.mu.Lock()
	if a.status != StatusCreated && a.status != StatusStopped && a.status != StatusFailed {
		current := a.status
		a.mu.Unlock()
		return a.recordError(fmt.Errorf("%w: start from %s", ErrInvalidState, current))
	}
	a.status = StatusStarting
	a.mu.Unlock()

	if _, err := a.ensureSession(ctx, sessionID); err != nil {
		a.mu.Lock()
		a.status = StatusFailed
		a.mu.Unlock()
		return a.recordError(fmt.Errorf("start agent runtime: %w", err))
	}

	now := time.Now()
	a.mu.Lock()
	a.currentSessionID = sessionID
	a.startedAt = &now
	a.stoppedAt = nil
	a.status = StatusRunning
	a.lastError = nil
	a.mu.Unlock()
	return nil
}

func (a *AgentRuntime) Generate(ctx context.Context, sessionID string, input string) (*schema.Message, error) {
	session, err := a.prepareSession(ctx, sessionID, input)
	if err != nil {
		return nil, err
	}

	resp, err := a.graph.Generate(ctx, session.History)
	if err != nil {
		return nil, a.recordError(err)
	}

	session.History = append(session.History, resp)
	session.UpdatedAt = time.Now()
	if err := a.sessionStore.Save(ctx, session); err != nil {
		return nil, a.recordError(fmt.Errorf("save session after generate: %w", err))
	}

	a.clearError()
	return resp, nil
}

func (a *AgentRuntime) Stream(ctx context.Context, sessionID string, input string) (*schema.StreamReader[*schema.Message], error) {
	session, err := a.prepareSession(ctx, sessionID, input)
	if err != nil {
		return nil, err
	}

	stream, err := a.graph.Stream(ctx, session.History)
	if err != nil {
		return nil, a.recordError(err)
	}

	reader, writer := schema.Pipe[*schema.Message](0)
	go func() {
		defer writer.Close()
		defer stream.Close()

		var assistant strings.Builder

		for {
			chunk, recvErr := stream.Recv()
			if errors.Is(recvErr, io.EOF) {
				if assistant.Len() > 0 {
					session.History = append(session.History, schema.AssistantMessage(assistant.String(), nil))
					session.UpdatedAt = time.Now()
					if saveErr := a.sessionStore.Save(ctx, session); saveErr != nil {
						writer.Send(nil, a.recordError(fmt.Errorf("save session after stream: %w", saveErr)))
						return
					}
				}
				a.clearError()
				return
			}
			if recvErr != nil {
				writer.Send(nil, a.recordError(recvErr))
				return
			}
			if chunk != nil {
				assistant.WriteString(chunk.Content)
				writer.Send(chunk, nil)
			}
		}
	}()

	return reader, nil
}

func (a *AgentRuntime) Reset(ctx context.Context, sessionID string) error {
	if err := a.requireState(StatusRunning, StatusFailed); err != nil {
		return err
	}
	if strings.TrimSpace(sessionID) == "" {
		return a.recordError(fmt.Errorf("reset session: empty session id"))
	}
	if err := a.sessionStore.Reset(ctx, sessionID); err != nil {
		return a.recordError(fmt.Errorf("reset session: %w", err))
	}
	a.clearError()
	return nil
}

func (a *AgentRuntime) Stop(ctx context.Context) error {
	a.mu.Lock()
	if a.status != StatusRunning && a.status != StatusFailed {
		current := a.status
		a.mu.Unlock()
		return a.recordError(fmt.Errorf("%w: stop from %s", ErrInvalidState, current))
	}
	a.status = StatusStopping
	now := time.Now()
	a.stoppedAt = &now
	a.currentSessionID = ""
	a.status = StatusStopped
	a.lastError = nil
	a.mu.Unlock()
	return nil
}

func (a *AgentRuntime) Status() Status {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.status
}

func (a *AgentRuntime) Snapshot() Snapshot {
	a.mu.RLock()
	defer a.mu.RUnlock()

	lastError := ""
	if a.lastError != nil {
		lastError = a.lastError.Error()
	}

	specName := ""
	specVersion := ""
	if a.spec != nil {
		specName = a.spec.Name
		specVersion = a.spec.Version
	}

	return Snapshot{
		ID:               a.id,
		Status:           a.status,
		CurrentSessionID: a.currentSessionID,
		StartedAt:        a.startedAt,
		StoppedAt:        a.stoppedAt,
		LastError:        lastError,
		SpecName:         specName,
		SpecVersion:      specVersion,
	}
}

func (a *AgentRuntime) prepareSession(ctx context.Context, sessionID string, input string) (*Session, error) {
	if err := a.requireState(StatusRunning); err != nil {
		return nil, err
	}
	if strings.TrimSpace(sessionID) == "" {
		return nil, a.recordError(fmt.Errorf("prepare session: empty session id"))
	}
	if strings.TrimSpace(input) == "" {
		return nil, a.recordError(fmt.Errorf("prepare session: empty input"))
	}

	session, err := a.ensureSession(ctx, sessionID)
	if err != nil {
		return nil, a.recordError(fmt.Errorf("prepare session: %w", err))
	}

	session.History = append(session.History, schema.UserMessage(input))
	session.UpdatedAt = time.Now()
	if err := a.sessionStore.Save(ctx, session); err != nil {
		return nil, a.recordError(fmt.Errorf("save session before model call: %w", err))
	}

	a.mu.Lock()
	a.currentSessionID = sessionID
	a.mu.Unlock()
	return session, nil
}

func (a *AgentRuntime) ensureSession(ctx context.Context, sessionID string) (*Session, error) {
	session, err := a.sessionStore.Load(ctx, sessionID)
	if err == nil {
		return session, nil
	}
	if !errors.Is(err, ErrSessionNotFound) {
		return nil, err
	}

	now := time.Now()
	session = &Session{
		ID:        sessionID,
		History:   nil,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := a.sessionStore.Save(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (a *AgentRuntime) requireState(allowed ...Status) error {
	a.mu.RLock()
	current := a.status
	a.mu.RUnlock()

	for _, candidate := range allowed {
		if current == candidate {
			return nil
		}
	}

	return a.recordError(fmt.Errorf("%w: current state %s", ErrInvalidState, current))
}

func (a *AgentRuntime) recordError(err error) error {
	a.mu.Lock()
	a.lastError = err
	a.mu.Unlock()
	return err
}

func (a *AgentRuntime) clearError() {
	a.mu.Lock()
	a.lastError = nil
	a.mu.Unlock()
}
