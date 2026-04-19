# soul-history 实现计划

## 命名结论

这类服务**不建议继续叫 `soul-context`**。

原因很直接：
- 它不负责返回模型可直接消费的上下文
- 它不负责生成 system prompt
- 它不负责替 agent 做 context assembly

它的职责是：
- 管理 session
- 持久化 turn / message
- 提供可靠的历史消息读取能力

所以更准确的名字应该是：
- **推荐：`soul-history`**
- 备选：`soul-session`

本文档后续统一按 **`soul-history`** 书写。  
如果后面真的再长出“上下文压缩 / summarization / retrieval / prompt synthesis”能力，那应该是这个服务上的第二阶段能力，而不是第一阶段就写进服务定义。

---

## Context

Soul Melody Agent 依赖一个外部历史消息服务管理会话与消息历史，当前没有正式实现。

目标：实现一个**独立部署的历史消息服务（soul-history）**：
- PostgreSQL 持久化存储
- Turn-based 历史消息管理
- gRPC 生产接口 + HTTP 调试接口
- 提供 session / turn / message 的可靠读写能力

非目标：
- 不直接返回模型上下文
- 不生成 system prompt
- 不做 context assembly
- 不把 tool results 压成 prompt

---

## 核心概念

### Turn 定义

```text
1 Turn = 用户输入（可多条合并）→ AI 回复（可多条+工具调用）→ 结束于下一用户输入
```

### 服务边界

本服务负责：
- `Session`
- `Turn`
- `Message`
- 历史追加与读取

本服务不负责：
- prompt 渲染
- system prompt 生成
- Recent / Early context 分层
- retrieval / memory / summary 策略

这些仍然属于主 agent 的 graph / prompt 节点职责。

---

## 目录结构

```text
soul-melody/
├── proto/
│   └── history/
│       └── v1/
│           ├── history.proto      # gRPC 接口定义
│           └── generate.go        # protoc 生成的代码（不提交）
├── cmd/
│   └── soul-history/
│       └── main.go               # 服务入口
├── internal/
│   └── history/
│       ├── store.go              # PostgreSQL 存储层
│       ├── store_test.go
│       ├── model.go              # 数据模型（Session, Turn, Message）
│       ├── service.go            # gRPC service 实现
│       ├── http.go               # HTTP 调试接口
│       ├── http_test.go
│       └── query.go              # 历史查询与裁剪逻辑
├── migrations/
│   └── 001_init.sql              # 数据库初始化 SQL
├── go.mod
└── go.sum
```

---

## 数据库 Schema

### migrations/001_init.sql

```sql
CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT,
    max_turns INT NOT NULL DEFAULT 50,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS turns (
    id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    turn_index INT NOT NULL,
    queries TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(session_id, turn_index)
);

CREATE TABLE IF NOT EXISTS messages (
    id TEXT PRIMARY KEY,
    turn_id TEXT NOT NULL REFERENCES turns(id) ON DELETE CASCADE,
    role TEXT NOT NULL CHECK (role IN ('user', 'assistant', 'tool')),
    content TEXT NOT NULL DEFAULT '',
    tool_calls JSONB DEFAULT '[]',
    tool_call_id TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_turns_session_id ON turns(session_id);
CREATE INDEX idx_turns_session_index ON turns(session_id, turn_index DESC);
CREATE INDEX idx_messages_turn_id ON messages(turn_id);
```

说明：
- `max_turns` 仅作为 session 级保留策略配置，不代表服务负责构建模型上下文
- 是否裁剪、如何裁剪、裁剪后如何送给模型，由调用侧决定

---

## 数据模型

### model.go

```go
type Session struct {
    ID        string    `json:"id"`
    UserID    string    `json:"user_id,omitempty"`
    MaxTurns  int       `json:"max_turns"`
    Turns     []*Turn   `json:"turns,omitempty"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type Turn struct {
    ID        string     `json:"id"`
    SessionID string     `json:"session_id"`
    Index     int        `json:"index"`
    Queries   []string   `json:"queries"`
    Messages  []*Message `json:"messages,omitempty"`
    CreatedAt time.Time  `json:"created_at"`
}

type Message struct {
    ID         string          `json:"id"`
    TurnID     string          `json:"turn_id"`
    Role       string          `json:"role"` // user/assistant/tool
    Content    string          `json:"content"`
    ToolCalls  json.RawMessage `json:"tool_calls,omitempty"`
    ToolCallID string          `json:"tool_call_id,omitempty"`
    CreatedAt  time.Time       `json:"created_at"`
}
```

---

## Proto 定义

### proto/history/v1/history.proto

```protobuf
syntax = "proto3";
package history.v1;

option go_package = "github.com/Lint/soul-melody/proto/history/v1;historyv1";

service HistoryService {
  rpc CreateSession(CreateSessionRequest) returns (CreateSessionResponse);
  rpc GetSession(GetSessionRequest) returns (GetSessionResponse);
  rpc DeleteSession(DeleteSessionRequest) returns (DeleteSessionResponse);
  rpc AppendTurn(AppendTurnRequest) returns (AppendTurnResponse);
  rpc ListMessages(ListMessagesRequest) returns (ListMessagesResponse);
}

message Session {
  string id = 1;
  string user_id = 2;
  int32 max_turns = 3;
  string created_at = 4;
  string updated_at = 5;
}

message Turn {
  string id = 1;
  string session_id = 2;
  int32 index = 3;
  repeated string queries = 4;
  repeated Message messages = 5;
  string created_at = 6;
}

message Message {
  string id = 1;
  string turn_id = 2;
  string role = 3;
  string content = 4;
  bytes tool_calls = 5;
  string tool_call_id = 6;
  string created_at = 7;
}

message CreateSessionRequest {
  string id = 1;
  string user_id = 2;
  int32 max_turns = 3;
}
message CreateSessionResponse { Session session = 1; }

message GetSessionRequest { string id = 1; }
message GetSessionResponse { Session session = 1; }

message DeleteSessionRequest { string id = 1; }
message DeleteSessionResponse {}

message AppendTurnRequest {
  string session_id = 1;
  repeated string queries = 2;
  repeated Message messages = 3;
}
message AppendTurnResponse { Turn turn = 1; }

message ListMessagesRequest {
  string session_id = 1;
  int32 limit_turns = 2;
  bool ascending = 3;
}
message ListMessagesResponse {
  repeated Message messages = 1;
}
```

说明：
- 这里用 `ListMessages`，而不是 `GetContext`
- 服务返回历史消息事实，不返回模型上下文
- `limit_turns` 只是查询裁剪参数，不带任何 prompt 语义

---

## gRPC Service 实现

### service.go

```go
type GRPCService struct {
    historyv1.UnimplementedHistoryServiceServer
    store Store
}

func (s *GRPCService) CreateSession(ctx context.Context, req *historyv1.CreateSessionRequest) (*historyv1.CreateSessionResponse, error)
func (s *GRPCService) GetSession(ctx context.Context, req *historyv1.GetSessionRequest) (*historyv1.GetSessionResponse, error)
func (s *GRPCService) DeleteSession(ctx context.Context, req *historyv1.DeleteSessionRequest) (*historyv1.DeleteSessionResponse, error)

func (s *GRPCService) AppendTurn(ctx context.Context, req *historyv1.AppendTurnRequest) (*historyv1.AppendTurnResponse, error) {
    // 1. 获取 session 配置
    // 2. 插入新 turn（turn_index = 最新 + 1）
    // 3. 插入 messages
    // 4. 如有保留策略，可在存储层裁剪最老 turns
    // 5. 返回新 turn
}

func (s *GRPCService) ListMessages(ctx context.Context, req *historyv1.ListMessagesRequest) (*historyv1.ListMessagesResponse, error) {
    // 1. 获取 session 下的 turn/message
    // 2. 按 turn 聚合并按请求裁剪
    // 3. 扁平化返回 messages
}
```

---

## 历史查询逻辑

### query.go

```go
// FlattenTurns 将 turns 中的 messages 按 turn 顺序展开为模型可消费的 message 序列。
// 注意：这里只做数据展开，不添加 system prompt，不做总结，不做压缩策略。
func FlattenTurns(turns []*Turn) []*Message

// LimitRecentTurns 裁剪最近 N 个 turns。
// 注意：这是通用查询裁剪，不是上下文压缩策略。
func LimitRecentTurns(turns []*Turn, limit int) []*Turn
```

设计约束：
- 只做历史消息查询与整理
- 不生成 system prompt
- 不做 tool result synthesis
- 不把服务输出伪装成“最终上下文”

---

## HTTP 调试接口

### http.go

```text
GET    /sessions/{id}               → 获取 session
POST   /sessions                    → 创建 session
DELETE /sessions/{id}               → 删除 session
POST   /sessions/{id}/turns         → 追加 turn
GET    /sessions/{id}/messages      → 获取历史消息
```

说明：
- HTTP 只作为调试与联调接口
- 生产接口仍以 gRPC 为主

---

## 主入口

### cmd/soul-history/main.go

```go
func main() {
    grpcPort      := envOrDefault("HISTORY_GRPC_PORT", "50051")
    httpPort      := envOrDefault("HISTORY_HTTP_PORT", "8080")
    dbURL         := os.Getenv("DATABASE_URL")
    migrationsDir := envOrDefault("HISTORY_MIGRATIONS_DIR", "./migrations")

    // 1. 连接数据库并迁移
    db, _ := sql.Open("postgres", dbURL)
    runMigrations(db, migrationsDir)

    // 2. 创建服务
    store := NewPostgresStore(db)
    svc := NewGRPCService(store)
    httpHandler := NewHTTPHandler(store)

    // 3. 启动 gRPC server
    go func() {
        lis, _ := net.Listen("tcp", ":"+grpcPort)
        grpcServer := grpc.NewServer()
        historyv1.RegisterHistoryServiceServer(grpcServer, svc)
        grpcServer.Serve(lis)
    }()

    // 4. 启动 HTTP server
    httpServer := &http.Server{
        Addr:    ":" + httpPort,
        Handler: httpHandler,
    }
    httpServer.ListenAndServe()
}
```

### 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `HISTORY_GRPC_PORT` | `50051` | gRPC 端口 |
| `HISTORY_HTTP_PORT` | `8080` | HTTP 调试端口 |
| `DATABASE_URL` | (必填) | PostgreSQL 连接串 |
| `HISTORY_MIGRATIONS_DIR` | `./migrations` | 迁移文件目录 |

---

## 与当前 soul-melody 的对接关系

当前 `soul-melody` 的 [`SessionStore`](/Users/morro/GolandProjects/soul-melody/internal/runtime/session.go) 还是 message-based：
- `Load`
- `Save`
- `Reset`

而 `soul-history` 是 turn/message-based。

所以接入分两步：

### Phase A
- 先实现 `soul-history` 服务本身
- 不立即替换现有 `HTTPSessionStore`
- 先保证 proto / store / service / HTTP debug API 稳定

### Phase B
- 在 `soul-melody` 内新增 history client
- 再决定是：
  - 继续保留 `SessionStore` 适配层
  - 或把 runtime 逐步迁到 turn/message 语义

这能避免一边做服务，一边强行重写主 agent runtime。

---

## 实施步骤

### Phase 1: 基础骨架
1. 创建目录结构
2. 编写 `migrations/001_init.sql`
3. 创建 `model.go`
4. 编写 `proto/history/v1/history.proto`
5. 生成 proto 代码

### Phase 2: 存储层
1. 实现 `internal/history/store.go`
2. 编写 `store_test.go`

### Phase 3: 业务逻辑
1. 实现 `internal/history/query.go`
2. 实现 `internal/history/service.go`

### Phase 4: HTTP 接口
1. 实现 `internal/history/http.go`
2. 编写 `http_test.go`

### Phase 5: 服务入口
1. 实现 `cmd/soul-history/main.go`
2. 端到端测试

### Phase 6: 集成
1. 更新 `soul-melody` 客户端
2. 新增 history client 或适配层
3. 集成测试

---

## 关键文件清单

| 文件 | 状态 |
|------|------|
| `migrations/001_init.sql` | 新建 |
| `proto/history/v1/history.proto` | 新建 |
| `internal/history/model.go` | 新建 |
| `internal/history/store.go` | 新建 |
| `internal/history/query.go` | 新建 |
| `internal/history/service.go` | 新建 |
| `internal/history/http.go` | 新建 |
| `cmd/soul-history/main.go` | 新建 |

---

## 依赖

```text
github.com/lib/pq v1.10.9
google.golang.org/grpc v1.60.0
google.golang.org/protobuf v1.32.0
github.com/google/uuid v1.5.0
```

---

## 验证方案

### 1. 数据库迁移

```bash
psql $DATABASE_URL -f migrations/001_init.sql
```

### 2. 单元测试

```bash
go test ./internal/history/... -v
```

### 3. HTTP 接口测试

```bash
DATABASE_URL="postgres://..." go run ./cmd/soul-history &
curl -X POST http://localhost:8080/sessions -d '{"id":"test","max_turns":50}'
curl http://localhost:8080/sessions/test
curl http://localhost:8080/sessions/test/messages?limit_turns=10
```

### 4. 历史消息验证

```bash
# 1. 创建 session
# 2. 追加多个 turn
# 3. 校验 turn 顺序、message 顺序和 tool message 持久化是否正确
```

---

## 后续扩展点

- [ ] Redis 缓存层
- [ ] 多租户支持
- [ ] 健康检查 / metrics
- [ ] 连接池优化
- [ ] 历史消息检索接口
- [ ] context assembly / summarization / memory 策略（第二阶段，不放进第一版核心协议）
