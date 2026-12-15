package mcpapi

import (
	"fmt"
	"sort"
	"strings"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
)

// ToolParam MCP 工具参数说明（从 inputSchema 提取）。
type ToolParam struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// ToolInfo MCP 工具目录项。
type ToolInfo struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Params      []ToolParam `json:"params"`
}

// ListToolCatalog 返回当前 MCP 服务注册的全部工具（按名称排序）。
func ListToolCatalog(store *db.Store) []ToolInfo {
	core := NewMCPServer(store)
	raw := core.ListTools()
	out := make([]ToolInfo, 0, len(raw))
	for name, st := range raw {
		if st == nil {
			continue
		}
		info := ToolInfo{
			Name:        name,
			Description: strings.TrimSpace(st.Tool.Description),
			Params:      extractToolParams(st.Tool.InputSchema.Properties, st.Tool.InputSchema.Required),
		}
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func extractToolParams(props map[string]any, required []string) []ToolParam {
	if len(props) == 0 {
		return []ToolParam{}
	}
	reqSet := make(map[string]struct{}, len(required))
	for _, r := range required {
		reqSet[r] = struct{}{}
	}
	names := make([]string, 0, len(props))
	for name := range props {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]ToolParam, 0, len(names))
	for _, name := range names {
		p := ToolParam{Name: name, Type: "any"}
		if _, ok := reqSet[name]; ok {
			p.Required = true
		}
		switch v := props[name].(type) {
		case map[string]any:
			if t, ok := v["type"].(string); ok && t != "" {
				p.Type = t
			}
			if d, ok := v["description"].(string); ok {
				p.Description = strings.TrimSpace(d)
			}
		default:
			p.Description = fmt.Sprintf("%v", v)
		}
		out = append(out, p)
	}
	return out
}