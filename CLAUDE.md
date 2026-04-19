# CLAUDE.md

This project is **Soul Melody**, a creative companion Agent prototype built with Go, Eino, and MiniMax.

## Project Overview

Soul Melody is a CLI REPL that processes user input through an AgentRuntime, manages sessions via an external service, and can generate music through a `generate_music` tool.

**Current status**: PoC/原型阶段，重点是先把"对话 + 工具调用 + 音乐生成"这条主链路跑通。

## Architecture

```
用户输入 -> AgentRuntime -> session store -> Eino `compose.Graph` ReAct graph -> 音乐工具 -> 文本+音频
```

### Module Responsibilities

| Module | Responsibility |
|--------|---------------|
| `main.go` | 环境变量读取、runtime 启动、REPL 运行 |
| `internal/bootstrap` | 应用装配：配置加载、Coze Loop 初始化、session store 初始化、AgentRuntime 构造 |
| `internal/agent` | 持久化配置结构、共享 Agent 配置逻辑 |
| `internal/graph` | 主 agent 的 Eino graph 编排层 |
| `internal/runtime` | AgentRuntime 生命周期、session store 接口、HTTP session store |
| `internal/llm` | MiniMax Chat 接口 HTTP 封装 |
| `internal/tools` | `generate_music` 工具实现（纯业务逻辑） |
| `internal/config` | 配置读取抽象（本地 config.json） |
| `internal/httpx` | 共享 HTTP 错误处理辅助 |
| `internal/cozeloop` | Coze Loop SDK adapter、callback 注册辅助、prompt 解析 |

## Key Principles

1. **小步验证** - 优先做小步、可验证的修改，不要一次性引入与当前规模不匹配的抽象
2. **复用优于新建** - 配置、接口或目录已存在时，优先沿用扩展，而不是新增平行实现
3. **职责分离** - `main.go` 只负责启动和 REPL；装配逻辑放进 `internal/bootstrap`；AgentRuntime 管生命周期，internal/agent 管共享配置
4. **Session 边界** - session 历史不本地落盘；扩展 session 能力通过 SessionStore 边界演进
5. **先补可诊断性** - 修改模型/工具层时，优先补齐错误处理，再考虑扩展能力
6. **Graph First** - 主 agent 的执行循环应优先落在 `internal/graph`，不要再把整体执行退回单个黑盒 `react.Agent`

## Environment Variables

```bash
MINIMAX_API_KEY=your-api-key        # 必填
SOUL_SESSION_SERVICE_URL=http://... # 必填
SOUL_SESSION_ID=default             # 可选

# Coze Loop（可选，未配置时自动回退到 noop tracing 和本地 prompt）
COZELOOP_WORKSPACE_ID=your-workspace-id
COZELOOP_JWT_OAUTH_CLIENT_ID=your-client-id
COZELOOP_JWT_OAUTH_PRIVATE_KEY='your-private-key'
COZELOOP_JWT_OAUTH_PUBLIC_KEY_ID=your-public-key-id
```

## Coze Loop Integration (Optional)

Coze Loop acts as an optional SDK, not the core runtime:

- **Node tracing**: Uses Eino Coze Loop callback for prompt/model/tool and custom Lambda node spans
- **Prompt**: When `config.json` has `nodes.chat.prompt_key` or global `prompt.key` / `prompt.version`, fetches and formats the effective chat prompt from Coze Loop

Prompt resolution order:
1. Coze Loop prompt
2. Local `prompt.system_prompt`
3. Built-in default prompt

## Common Commands

```bash
# 运行
go run .

# 测试
go test ./...

# 构建
go build -o soul-melody .
```

## Technical Debt (Known)

- 配置字段只停留在结构定义层，未形成完整运行语义
- session 服务协议只有代码，没有版本化文档
- 当前只接入 `nodes.chat.prompt_key`；其他节点级 prompt key 仍未接入运行时
- HTTP 错误处理缺少重试/限流策略
- 自动化测试覆盖偏少
- Coze Loop 已接入；节点级 trace 统一走 Eino callback
- `Stream` 已 graph 化，但当前只对最终 assistant 响应做真实流式输出，不暴露中间 tool-call 轮次

## What NOT to Do

- 不要把业务逻辑堆进 `main.go`
- 不要把 `AgentRuntime` 和底层 agent 混在一个包
- 不要在文档中把未实现能力写成既成事实
- 修改启动方式、环境变量、目录职责或工具能力时，必须同步更新 README.md 或 CODEX.md

## Session Service Contract

HTTP session store:
- `GET /sessions/{id}` - 读取 session
- `PUT /sessions/{id}` - 保存 session
- `DELETE /sessions/{id}` - 清空/重置 session

Session data: `id`, `history`, `created_at`, `updated_at`
