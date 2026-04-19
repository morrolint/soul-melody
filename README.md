# Soul Melody

Soul Melody 是一个基于 Go、Eino 和 MiniMax 的创意陪伴 Agent 原型。它目前提供一个命令行 REPL，通过显式的 `AgentRuntime` 运行单元处理用户输入、维护运行状态，并通过外部 session 服务管理会话历史。

当前项目更接近一个可运行的 PoC，而不是已经完成工程化打磨的正式产品。它的重点是先把“对话 + 工具调用 + 音乐生成”这条主链路跑通。

## 当前能力

- 通过命令行进行多轮输入输出
- 使用 `AgentRuntime` 管理生命周期和当前 session
- 使用 MiniMax Chat 接口驱动基于 Eino `compose.Graph` 的 ReAct graph
- 在用户请求生成音乐时调用 `generate_music` 工具
- 将生成的音频保存到本地 `outputs/` 目录
- 通过远端 session 服务加载、保存和重置会话历史
- 可选接入 Coze Loop 做 tracing 和 prompt 拉取/格式化

## 快速开始

### 环境要求

- Go 1.24
- 可用的 MiniMax API Key
- 可访问的 session 服务 HTTP 接口

### 设置环境变量

```bash
export MINIMAX_API_KEY=your-api-key
export SOUL_SESSION_SERVICE_URL=http://your-session-service
export SOUL_SESSION_ID=default
export COZELOOP_WORKSPACE_ID=your-workspace-id
export COZELOOP_JWT_OAUTH_CLIENT_ID=your-client-id
export COZELOOP_JWT_OAUTH_PRIVATE_KEY='your-private-key'
export COZELOOP_JWT_OAUTH_PUBLIC_KEY_ID=your-public-key-id
```

说明：

- `SOUL_SESSION_SERVICE_URL` 必填，指向外部 session 服务
- `SOUL_SESSION_ID` 可选，默认值为 `default`
- Coze Loop 相关环境变量可选；未配置时会自动回退到 noop tracing 和本地 prompt

### 运行项目

```bash
go run .
```

启动后会进入命令行交互模式。输入普通内容会触发对话；输入和音乐创作相关的请求时，Agent 会尝试调用音乐生成工具。

当前 CLI 不在本地持久化对话历史。会话历史由外部 session 服务负责保存和读取。

退出命令：

```text
quit
exit
```

## 项目结构

```text
.
├── main.go
├── config.json
├── internal
│   ├── agent
│   ├── bootstrap
│   ├── config
│   ├── graph
│   ├── httpx
│   ├── llm
│   ├── runtime
│   ├── tools
│   └── cozeloop
└── go.mod
```

各模块职责：

- `main.go`：程序入口，负责环境变量读取、启动 runtime 和运行 REPL
- `internal/bootstrap`：应用装配层，负责加载配置、初始化 Coze Loop/session store 并构造 `AgentRuntime`
- `internal/agent`：持久化配置结构与共享 Agent 配置逻辑
- `internal/graph`：主 agent 的 Eino graph 编排层，负责编译与运行主 graph
- `internal/graph/nodes`：自定义节点与 prompt 组件实现；Eino 有原生组件语义的 prompt/model/tool 节点优先直接用原生组件节点接入 graph
- `internal/llm`：MiniMax ChatModel 的 HTTP 封装
- `internal/runtime`：`AgentRuntime`、runtime builder、session store 抽象和 HTTP session store
- `internal/tools`：音乐生成工具实现
- `internal/config`：配置读取接口与本地文件提供者
- `internal/httpx`：共享 HTTP 错误处理辅助逻辑
- `internal/cozeloop`：Coze Loop SDK adapter，负责 Eino callback 注册辅助和 prompt 拉取/格式化
- `config.json`：Agent 运行配置，当前用于选择模型、工具开关和可选的 system prompt

## Session 服务契约

当前默认的 HTTP session store 约定如下：

- `GET /sessions/{id}`：读取 session，不存在时返回 `404`
- `PUT /sessions/{id}`：保存 session，请求体为 session JSON
- `DELETE /sessions/{id}`：清空或重置 session

当前 session 数据至少包含：

- `id`
- `history`
- `created_at`
- `updated_at`

## Coze Loop 集成

当前 Coze Loop 的角色是可选 SDK，而不是业务 runtime 本身：

- 节点级 tracing：通过 Eino `callbacks/cozeloop` 自动采集 prompt/model/tool 以及自定义 Lambda 节点 span
- prompt：当 `config.json` 中配置了 `nodes.chat.prompt_key` 或全局 `prompt.key` / `prompt.version`，运行时会优先从 Coze Loop 获取并格式化 chat 节点对应的 prompt

prompt 解析顺序：

1. Coze Loop prompt
2. 本地 `prompt.system_prompt`
3. 内置默认 prompt

## 运行与检查

运行测试：

```bash
go test ./...
```

当前仓库已经有最小自动化测试，但覆盖范围仍然有限，重点还在配置解析、模型错误处理和音乐工具关键路径。

当前主 agent 的 `Generate` 和 `Stream` 都已经 graph 化。当前 `Stream` 会在 graph 内部消费 tool-call 轮次，只对最终 assistant 响应做真实流式输出。

## 已知限制

- `config.json` 当前只接入了模型选择、工具开关和 `system_prompt`，还没有完整用到所有配置字段
- runtime 已经建立，但 session 服务协议目前是仓库内部约定，还没有独立文档或版本管理
- 当前仅接入 `nodes.chat.prompt_key`；其他节点级 prompt 字段仍未真正接入运行时
- HTTP 错误处理已经补齐基础状态码和错误消息提取，但还没有更细粒度的重试、限流和可观测性策略
- 自动化测试仍然偏少，主要覆盖 runtime 生命周期、graph 基本循环、模型错误处理和音乐工具关键路径
- 当前程序是本地 CLI 原型，不是服务端或可部署的多用户系统

## 近期建议的改进方向

- 继续扩展配置字段的真实运行语义
- 为 streaming、REPL 和更多 session/store 失败场景补测试
- 明确 session 服务协议并独立维护
- 继续扩展 graph 节点语义，例如显式的 `tool-router`
- 在主 agent 演进出显式的 planner / tool-router / tool-executor 节点后，再接入 `nodes.tool.prompt_key`

## 仓库地址

- GitHub: <https://github.com/morrolint/soul-melody>
