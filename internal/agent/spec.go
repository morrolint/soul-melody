package agent

import (
	"github.com/cloudwego/eino/schema"
)

// Agent 定义完整 Agent 配置
type Agent struct {
	Name    string       `json:"name"`
	Version string       `json:"version"`
	Model   ModelConfig  `json:"model"`    // 全局默认模型
	Prompt  PromptDef    `json:"prompt"`   // 全局 prompt 定义
	Tools   []ToolDef    `json:"tools"`    // 可用工具
	Nodes   NodesConfig  `json:"nodes"`    // 各节点配置
}

// ModelConfig 模型配置
type ModelConfig struct {
	Provider string         `json:"provider"`  // minimax / openai
	Model   string          `json:"model"`     // MiniMax-M2.1
	Params  map[string]any `json:"params"`    // temperature, max_tokens 等
}

// PromptDef Prompt 定义
type PromptDef struct {
	Key     string `json:"key"`                  // Coze Loop prompt key
	Version string `json:"version,omitempty"`    // 可选，空白取最新
}

// ToolDef 工具定义
type ToolDef struct {
	Name    string         `json:"name"`
	Enabled bool           `json:"enabled"`
	Config  map[string]any `json:"config,omitempty"`
}

// NodesConfig 节点配置
type NodesConfig struct {
	ChatNode NodeConfig `json:"chat"`  // 聊天节点（流式）
	ToolNode NodeConfig `json:"tool"`  // 工具节点
}

// NodeConfig 单个节点配置
type NodeConfig struct {
	Enabled   bool          `json:"enabled"`
	PromptKey string        `json:"prompt_key"`
	Model     ModelConfig   `json:"model,omitempty"`   // 可覆盖全局 model
	Params    map[string]any `json:"params,omitempty"`  // 节点特定参数
}

// Session 运行时状态
type Session struct {
	ID         string
	Input      string
	Output     string
	History    []*schema.Message  // 对话历史
	State      map[string]any     // 中间状态
	ToolCall   *schema.ToolCall   // 当前工具调用
	ToolResult string             // 工具执行结果
	LoopCount  int
}
