package agent

import (
	"strings"
)

// Spec 定义持久化的 Agent 配置。
type Spec struct {
	Name    string      `json:"name"`
	Version string      `json:"version"`
	Model   ModelConfig `json:"model"`  // 全局默认模型
	Prompt  PromptDef   `json:"prompt"` // 全局 prompt 定义
	Tools   []ToolDef   `json:"tools"`  // 可用工具
	Nodes   NodesConfig `json:"nodes"`  // 各节点配置
}

// ModelConfig 模型配置
type ModelConfig struct {
	Provider string         `json:"provider"` // minimax / openai
	Model    string         `json:"model"`    // MiniMax-M2.1
	Params   map[string]any `json:"params"`   // temperature, max_tokens 等
}

// PromptDef Prompt 定义
type PromptDef struct {
	Key          string `json:"key"`                     // Coze Loop prompt key
	Version      string `json:"version,omitempty"`       // 可选，空白取最新
	SystemPrompt string `json:"system_prompt,omitempty"` // 本地直接使用的 system prompt
}

// ToolDef 工具定义
type ToolDef struct {
	Name    string         `json:"name"`
	Enabled bool           `json:"enabled"`
	Config  map[string]any `json:"config,omitempty"`
}

// NodesConfig 节点配置
type NodesConfig struct {
	ChatNode NodeConfig `json:"chat"` // 聊天节点（流式）
	ToolNode NodeConfig `json:"tool"` // 工具节点
}

// NodeConfig 单个节点配置
type NodeConfig struct {
	Enabled   bool           `json:"enabled"`
	PromptKey string         `json:"prompt_key"`
	Model     ModelConfig    `json:"model,omitempty"`  // 可覆盖全局 model
	Params    map[string]any `json:"params,omitempty"` // 节点特定参数
}

// ResolveChatModel returns the effective chat model config, preferring node-level overrides.
func (s *Spec) ResolveChatModel() ModelConfig {
	if s == nil {
		return ModelConfig{}
	}

	if s.Nodes.ChatNode.Model.Provider != "" || s.Nodes.ChatNode.Model.Model != "" {
		return s.Nodes.ChatNode.Model
	}

	return s.Model
}

// ResolveChatPrompt returns the effective prompt config for the chat node,
// preferring node-level prompt_key overrides while keeping the global fallback
// fields such as version and local system prompt.
func (s *Spec) ResolveChatPrompt() PromptDef {
	if s == nil {
		return PromptDef{}
	}

	prompt := s.Prompt
	if key := strings.TrimSpace(s.Nodes.ChatNode.PromptKey); key != "" {
		prompt.Key = key
	}

	return prompt
}

// IsToolEnabled reports whether a tool should be registered at runtime.
func (s *Spec) IsToolEnabled(name string) bool {
	if s == nil {
		return true
	}

	if !s.Nodes.ToolNode.Enabled {
		return false
	}

	for _, tool := range s.Tools {
		if tool.Name == name {
			return tool.Enabled
		}
	}

	return true
}

// ToRuntimeConfig converts persisted agent settings into runtime agent config.
func (s *Spec) ToRuntimeConfig() *RuntimeConfig {
	runtimeCfg := &RuntimeConfig{}
	if s == nil {
		return runtimeCfg
	}

	runtimeCfg.SystemPrompt = strings.TrimSpace(s.ResolveChatPrompt().SystemPrompt)
	return runtimeCfg
}
