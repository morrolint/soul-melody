package config

import (
	"context"

	"github.com/Lint/soul-melody/internal/agent"
)

// ConfigProvider 配置提供者接口
type ConfigProvider interface {
	GetSpec(ctx context.Context) (*agent.Spec, error)
}
