# 万象图录

**万象图录** · *GraphEdge*

**万物皆可入图** · *Everything is graphable.*

万物存在既有关联，有关联就可以存在图里。

*Everything that exists is connected; every connection can live in the graph.*

实现上极尽简单：一条边三个字符串 `from` → `relation` → `to`，不预设实体类型。需要时用 `props` / `tags` 补充即可。

## 模型

```
(A) --[关系]--> (B)
```

持久化为 `graph_edges`：增删改查、子图展开、软删除。支持 SQLite / MySQL / Postgres。

## 运行

```bash
cp config.example.json config.json   # 或使用 bin/config.json
make run
```

浏览器：`http://127.0.0.1:7788/` · 子图：`/graph-edges/entity?node=<节点名>`

**Docker**（数据在本地 `./data`）：

```bash
make docker-up          # 完整构建
make docker-up-fast     # 本机编译后打镜像，更快
make docker-down
```

## 能力

| 入口 | 说明 |
|------|------|
| Web | 关系列表、可视化、API Key 管理 |
| REST | `/api/graph-edges`、子图 `/api/graph-edges/subgraph` |
| MCP | HTTP `/mcp`（需 Key）或 `make mcp-stdio` |

鉴权：在 `/apikeys` 创建 Key，`Authorization: Bearer <key>` 或 `?token=<key>`。

配置见 `config.example.json`（`listen` 默认 `:7788`，SQLite 默认 `data/graphedge.db`）。

### MCP stdio（Cursor 等）

二进制名为 `graphedge`，配置键名可自定，例如：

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

## 开发

```bash
make test && make build
```