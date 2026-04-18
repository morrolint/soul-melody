package config

import (
	"context"

	"github.com/Lint/soul-melody/internal/agent"
)

// ConfigProvider 配置提供者接口
type ConfigProvider interface {
	GetAgent(ctx context.Context) (*agent.Agent, error)
}
