package mcpapi

import (
	"context"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/model"
)

func addGraphEdgeTools(s *mcpserver.MCPServer, store *db.Store) {
	s.AddTool(mcp.NewTool("list_graph_edges",
		mcp.WithDescription("分页查询图存储边（from/relation/to 均为任意字符串）。"),
		mcp.WithString("from", mcp.Description("精确匹配起点")),
		mcp.WithString("to", mcp.Description("精确匹配终点")),
		mcp.WithString("node", mcp.Description("节点名，配合 direction")),
		mcp.WithString("direction", mcp.Description("out 出边 / in 入边 / both，默认 both（设 node 时）")),
		mcp.WithString("relation", mcp.Description("精确匹配谓语")),
		mcp.WithString("tag", mcp.Description("tags JSON 包含该标签")),
		mcp.WithString("q", mcp.Description("全局模糊 OR")),
		mcp.WithString("from_q", mcp.Description("from 模糊")),
		mcp.WithString("to_q", mcp.Description("to 模糊")),
		mcp.WithString("relation_q", mcp.Description("relation 模糊")),
		mcp.WithString("node_q", mcp.Description("节点模糊，配合 direction")),
		mcp.WithString("created_after", mcp.Description("created_at 下限 RFC3339")),
		mcp.WithString("created_before", mcp.Description("created_at 上限 RFC3339")),
		mcp.WithString("updated_after", mcp.Description("updated_at 下限 RFC3339")),
		mcp.WithString("updated_before", mcp.Description("updated_at 上限 RFC3339")),
		mcp.WithNumber("page", mcp.Description("页码，默认 1")),
		mcp.WithNumber("page_size", mcp.Description("每页条数，默认 50，最大 200")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		res, err := store.ListGraphEdges(model.GraphEdgeQuery{
			From: req.GetString("from", ""), To: req.GetString("to", ""),
			Node: req.GetString("node", ""), Direction: req.GetString("direction", ""),
			Relation: req.GetString("relation", ""), Tag: req.GetString("tag", ""),
			Q: req.GetString("q", ""), FromQ: req.GetString("from_q", ""),
			ToQ: req.GetString("to_q", ""), RelationQ: req.GetString("relation_q", ""),
			NodeQ: req.GetString("node_q", ""),
			CreatedAfter: req.GetString("created_after", ""), CreatedBefore: req.GetString("created_before", ""),
			UpdatedAfter: req.GetString("updated_after", ""), UpdatedBefore: req.GetString("updated_before", ""),
			Page: req.GetInt("page", 1), PageSize: req.GetInt("page_size", 50),
		})
		return toolResult(res, err)
	})

	s.AddTool(mcp.NewTool("get_graph_edge",
		mcp.WithDescription("按边 id 获取单条图边。"),
		mcp.WithNumber("id", mcp.Description("边主键"), mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := int64(req.GetInt("id", 0))
		if id <= 0 {
			return mcp.NewToolResultError("id 必填"), nil
		}
		it, err := store.GetGraphEdge(id)
		if err != nil {
			return toolResult(it, err)
		}
		if it.ID == 0 {
			return mcp.NewToolResultError("边不存在"), nil
		}
		return toolResult(it, nil)
	})

	s.AddTool(mcp.NewTool("add_graph_edge",
		mcp.WithDescription("新增图边。必填 from、relation、to。"),
		mcp.WithString("from", mcp.Description("起点节点"), mcp.Required()),
		mcp.WithString("relation", mcp.Description("关系类型"), mcp.Required()),
		mcp.WithString("to", mcp.Description("终点节点"), mcp.Required()),
		mcp.WithString("props", mcp.Description("JSON 对象字符串，默认 {}")),
		mcp.WithString("tags", mcp.Description("JSON 字符串数组，默认 []")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		from, err := req.RequireString("from")
		if err != nil || strings.TrimSpace(from) == "" {
			return mcp.NewToolResultError("from 必填"), nil
		}
		relation, err := req.RequireString("relation")
		if err != nil || strings.TrimSpace(relation) == "" {
			return mcp.NewToolResultError("relation 必填"), nil
		}
		to, err := req.RequireString("to")
		if err != nil || strings.TrimSpace(to) == "" {
			return mcp.NewToolResultError("to 必填"), nil
		}
		props, err := db.NormalizeGraphPropsExported(req.GetString("props", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		tags, err := db.NormalizeGraphTagsExported(req.GetString("tags", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		it, err := store.CreateGraphEdge(model.GraphEdge{
			From: from, Relation: relation, To: to, Props: props, Tags: tags,
		})
		return toolResult(it, err)
	})

	s.AddTool(mcp.NewTool("update_graph_edge",
		mcp.WithDescription("按 id 局部更新图边。"),
		mcp.WithNumber("id", mcp.Description("边主键"), mcp.Required()),
		mcp.WithString("from", mcp.Description("起点")),
		mcp.WithString("relation", mcp.Description("谓语")),
		mcp.WithString("to", mcp.Description("终点")),
		mcp.WithString("props", mcp.Description("JSON 对象")),
		mcp.WithString("tags", mcp.Description("JSON 字符串数组")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := int64(req.GetInt("id", 0))
		if id <= 0 {
			return mcp.NewToolResultError("id 必填"), nil
		}
		upd := model.GraphEdgeUpdate{}
		args := req.GetArguments()
		setStr := func(key string, dst **string) {
			if _, ok := args[key]; !ok {
				return
			}
			v := req.GetString(key, "")
			*dst = &v
		}
		setStr("from", &upd.From)
		setStr("relation", &upd.Relation)
		setStr("to", &upd.To)
		if _, ok := args["props"]; ok {
			props, err := db.NormalizeGraphPropsExported(req.GetString("props", ""))
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			upd.Props = &props
		}
		if _, ok := args["tags"]; ok {
			tags, err := db.NormalizeGraphTagsExported(req.GetString("tags", ""))
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			upd.Tags = &tags
		}
		if upd.From == nil && upd.Relation == nil && upd.To == nil && upd.Props == nil && upd.Tags == nil {
			return mcp.NewToolResultError("至少提供一个要修改的字段"), nil
		}
		it, err := store.UpdateGraphEdge(id, upd)
		return toolResult(it, err)
	})

	s.AddTool(mcp.NewTool("remove_graph_edge",
		mcp.WithDescription("按 id 软删除图边。"),
		mcp.WithNumber("id", mcp.Description("边主键"), mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id := int64(req.GetInt("id", 0))
		if id <= 0 {
			return mcp.NewToolResultError("id 必填"), nil
		}
		if err := store.DeleteGraphEdge(id); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return toolResult(map[string]any{"ok": true, "id": id}, nil)
	})
}
