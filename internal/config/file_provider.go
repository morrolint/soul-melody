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

// GetSpec 从本地文件读取 Agent 配置
func (f *FileConfigProvider) GetSpec(ctx context.Context) (*agent.Spec, error) {
	data, err := os.ReadFile(f.path)
	if err != nil {
		return nil, err
	}

	var spec agent.Spec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, err
	}

	return &spec, nil
}
