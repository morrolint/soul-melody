# CODEX.md

本文件面向 Codex 和其他协作者，目的是在进入仓库后快速建立一致的上下文，避免重复判断和无效抽象。

## 项目定位

`soul-melody` 当前是一个可运行的 Agent 原型，核心目标是验证并逐步打磨这条链路：

用户输入 -> AgentRuntime -> session store -> Eino `compose.Graph` ReAct graph -> 必要时调用音乐工具 -> 返回文本与本地音频产物

可选增强链路：

底层 Eino 执行链路 -> Coze Loop callback -> 节点级 tracing

当前优先级不是扩展复杂功能，而是先提高已有主链路的清晰度、稳定性和可维护性。

## 当前模块职责

- `main.go`
  - 负责读取 `MINIMAX_API_KEY`
  - 负责读取 `SOUL_SESSION_SERVICE_URL` 和可选的 `SOUL_SESSION_ID`
  - 通过 `internal/bootstrap` 初始化 AgentRuntime
  - 运行命令行 REPL

- `internal/bootstrap`
  - 负责应用装配
  - 负责读取 `config.json`
  - 负责初始化 `internal/cozeloop` adapter 与 HTTP session store
  - 负责构造 `AgentRuntime`

- `internal/agent`
  - 负责持久化配置结构和共享 Agent 配置逻辑
  - 不负责 runtime 生命周期和 session 管理

- `internal/graph`
  - 负责主 agent 的 Eino graph 编排与 ReAct 循环
  - `state.go` 放图状态与中间结果类型
  - `generate_graph.go` / `stream_graph.go` 放图编排
- `internal/graph/nodes`
  - 只放节点实现，不放编排逻辑
  - Eino 有原生组件语义的 prompt/model/tool 节点优先直接用原生组件节点接入 graph
  - 自定义业务步骤继续使用 `LambdaNode`

- `internal/runtime`
  - 负责 `AgentRuntime` 生命周期、session store 接口、HTTP session store 和 runtime builder
  - 运行时多 session 能力通过 `sessionID` 和外部 session 服务边界体现

- `internal/llm`
  - 负责对 MiniMax Chat 接口的 HTTP 封装
  - 当前实现支持基础生成与流式返回

- `internal/tools`
  - 负责 `generate_music` 工具实现
  - 调用音乐接口并将返回音频保存到本地文件
  - 不直接依赖 Coze Loop SDK

- `internal/config`
  - 负责配置读取抽象
  - 当前已经接入主运行路径，负责读取本地 `config.json`

- `internal/httpx`
  - 负责共享 HTTP 错误处理辅助逻辑

- `internal/cozeloop`
  - 负责 Coze Loop SDK adapter
  - 负责 callback 注册辅助和 prompt 解析

## 工作原则

- 优先做小步、可验证的修改，不要一次性引入与当前规模不匹配的抽象
- 如果某个配置、接口或目录已经存在，就优先考虑沿用并扩展，而不是继续新增平行实现
- 避免继续把业务逻辑堆进 `main.go`，入口文件只保留 env 校验、runtime 启动和 REPL；装配逻辑统一放进 `internal/bootstrap`
- `AgentRuntime` 负责生命周期与 session 编排，`internal/graph` 负责主执行循环，不要重新混回一个包里
- session 历史不在本地落盘；如果要扩展 session 能力，优先通过 `SessionStore` 边界演进
- Coze Loop 是可选 SDK/client，不是新的 agent runtime 抽象；不要再引入 `TraceAgent` 这种包装器风格
- 节点级 trace 统一走 Eino callback，不再并行维护 runtime 手工 span
- 修改模型层或工具层时，优先补齐错误处理和可诊断性，再考虑扩展能力
- 保持项目仍然可以通过 `go test ./...`

## 常用命令

本地运行：

```bash
export MINIMAX_API_KEY=your-api-key
export SOUL_SESSION_SERVICE_URL=http://your-session-service
export SOUL_SESSION_ID=default
export COZELOOP_WORKSPACE_ID=your-workspace-id
export COZELOOP_JWT_OAUTH_CLIENT_ID=your-client-id
export COZELOOP_JWT_OAUTH_PRIVATE_KEY='your-private-key'
export COZELOOP_JWT_OAUTH_PUBLIC_KEY_ID=your-public-key-id
go run .
```

检查：

```bash
go test ./...
```

## 当前技术债

- 还有部分配置字段只停留在结构定义层，未形成完整运行语义
- session 服务协议目前只体现在代码里，没有单独版本化文档
- 当前已接入 `nodes.chat.prompt_key`，但其他节点级 prompt 字段仍未接入；tool 节点 prompt 仍不生效
- HTTP 错误处理只覆盖了基础诊断，未加入重试或限流策略
- 自动化测试覆盖仍然偏少
- Coze Loop 已接入主链路；节点级 trace 依赖 Eino callback，prompt 目前支持 chat 节点 `prompt_key` 覆盖全局配置
- `Stream` 已 graph 化，但当前只流式输出最终 assistant 响应，不暴露中间 tool-call 轮次

## TODO

- 在主 agent 演进出显式的 planner / tool-router / tool-executor 节点后，接入 `nodes.tool.prompt_key`，不要在当前统一 system prompt 架构下硬拼一个伪独立 tool prompt。

## 修改文档的约定

如果后续改动涉及以下内容，必须同步更新 `README.md` 或本文件：

- 启动方式改变
- 必要环境变量改变
- 目录职责改变
- 新增或删除核心工具能力
- 项目从 CLI 原型演进为服务端程序或其他运行形态

## 当前默认取向

- `README.md` 面向项目读者和使用者，描述项目是什么、怎么跑、现在缺什么
- `CODEX.md` 面向协作者和代理，描述边界、约定、技术债和修改原则
- 在代码尚未补全前，文档应明确标出“当前状态”，不要把未实现能力写成既成事实
