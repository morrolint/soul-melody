package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Lint/soul-melody/internal/agent"
	"github.com/Lint/soul-melody/internal/cozeloop"
	"github.com/Lint/soul-melody/internal/config"
	"github.com/Lint/soul-melody/internal/runtime"
)

type Config struct {
	APIKey            string
	SessionServiceURL string
	SessionID         string
	SpecPath          string
}

type App struct {
	Runtime   *runtime.AgentRuntime
	SessionID string
	Cleanup   func(context.Context) error
}

func Load(ctx context.Context, cfg Config) (*App, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, fmt.Errorf("load bootstrap app: empty api key")
	}
	if strings.TrimSpace(cfg.SessionServiceURL) == "" {
		return nil, fmt.Errorf("load bootstrap app: empty session service url")
	}

	sessionID := strings.TrimSpace(cfg.SessionID)
	if sessionID == "" {
		sessionID = "default"
	}

	spec, err := loadSpec(ctx, cfg.SpecPath)
	if err != nil {
		return nil, fmt.Errorf("load bootstrap app: %w", err)
	}

	tracer, err := cozeloop.NewAdapterFromEnv()
	if err != nil {
		fmt.Printf("初始化 Coze Loop 失败，已回退到 noop: %v\n", err)
	}

	builder := runtime.NewBuilder(runtime.WithTracer(tracer))
	sessionStore := runtime.NewHTTPSessionStore(cfg.SessionServiceURL)
	agentRuntime, err := builder.Build(ctx, spec, cfg.APIKey, sessionStore)
	if err != nil {
		tracer.Close(ctx)
		return nil, fmt.Errorf("load bootstrap app: %w", err)
	}

	return &App{
		Runtime:   agentRuntime,
		SessionID: sessionID,
		Cleanup: func(ctx context.Context) error {
			tracer.Flush(ctx)
			tracer.Close(ctx)
			return nil
		},
	}, nil
}

func loadSpec(ctx context.Context, path string) (*agent.Spec, error) {
	specPath := strings.TrimSpace(path)
	if specPath == "" {
		specPath = "config.json"
	}

	provider := config.NewFileConfigProvider(specPath)
	spec, err := provider.GetSpec(ctx)
	if err == nil {
		return spec, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return nil, err
}
