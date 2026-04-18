package config

import (
	"context"
	"encoding/json"
	"os"

	"github.com/Lint/soul-melody/internal/agent"
)

// FileConfigProvider 本地文件配置提供者
type FileConfigProvider struct {
	path string
}

// NewFileConfigProvider 创建文件配置提供者
func NewFileConfigProvider(path string) *FileConfigProvider {
	return &FileConfigProvider{path: path}
}

// GetAgent 从本地文件读取 Agent 配置
func (f *FileConfigProvider) GetAgent(ctx context.Context) (*agent.Agent, error) {
	data, err := os.ReadFile(f.path)
	if err != nil {
		return nil, err
	}

	var a agent.Agent
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, err
	}

	return &a, nil
}
