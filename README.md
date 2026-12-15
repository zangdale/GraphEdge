# GraphEdge

通用图存储服务：节点与边为任意字符串。

## 功能

- **db**：SQLite / MySQL / Postgres，`graph_edges` 软删除与复合索引，查询缓存
- **web**：关系图列表与子图可视化、`/apikeys` 管理
- **api**：`/api/graph-edges` CRUD 与 `/api/graph-edges/subgraph` 子图展开
- **mcp**：Streamable HTTP `/mcp`（需 API Key），或本地 **stdio**（`-mcp-stdio`）

## 快速开始

```bash
cp config.example.json config.json   # 或直接使用 bin/config.json
make run
```

浏览器打开 `http://127.0.0.1:8080/`（或 `/graph-edges`）。节点子图页：`/graph-edges/entity?node=<节点名>`。

## 配置

| 字段 | 说明 |
|------|------|
| `listen` | HTTP 监听地址，默认 `:8080` |
| `database.driver` | `sqlite` / `mysql` / `postgres` |
| `database.dsn` | 连接串；SQLite 默认可写 `data/graphedge.db` |
| `mcp.enabled` | 是否挂载 `/mcp` |
| `mcp.token` | 可选固定 Token；与数据库 API Key 二选一即可鉴权 |

MCP 与 REST API 鉴权：在 `/apikeys` 创建 Key 后，请求头 `Authorization: Bearer <key>` 或 `?token=<key>`。

### MCP stdio（Cursor / Claude Desktop）

```json
{
  "mcpServers": {
    "graphedge": {
      "command": "/绝对路径/GraphEdge/bin/graphedge",
      "args": ["-config", "/绝对路径/GraphEdge/bin/config.json", "-mcp-stdio"]
    }
  }
}
```

或：`make mcp-stdio`（前台占用终端，日志在 stderr，stdout 仅 MCP 协议）。

## 开发

```bash
make test
make build
```