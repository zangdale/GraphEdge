package model

// GraphEdge 图存储边，表 graph_edges。
type GraphEdge struct {
	ID        int64  `json:"id" gorm:"primaryKey"`
	From      string `json:"from" gorm:"column:from_node;size:512;not null;uniqueIndex:uk_graph_edge_del;index:idx_graph_from_rel,priority:1;index:idx_graph_edges_del_from,priority:2;index:idx_graph_edges_del_from_rel,priority:2"`
	Relation  string `json:"relation" gorm:"size:128;not null;uniqueIndex:uk_graph_edge_del;index:idx_graph_from_rel,priority:2;index;index:idx_graph_edges_del_relation,priority:2;index:idx_graph_edges_del_from_rel,priority:3;index:idx_graph_edges_del_to_rel,priority:3"`
	To        string `json:"to" gorm:"column:to_node;size:512;not null;uniqueIndex:uk_graph_edge_del;index;index:idx_graph_edges_del_to,priority:2;index:idx_graph_edges_del_to_rel,priority:2"`
	Props     string `json:"props" gorm:"type:text;not null;default:'{}'"`
	Tags      string `json:"tags" gorm:"type:text;not null;default:'[]'"`
	CreatedAt string `json:"created_at" gorm:"size:64;not null"`
	UpdatedAt string `json:"updated_at" gorm:"size:64;not null"`
	DelUnixAt int64  `json:"del_unix_at" gorm:"not null;default:0;uniqueIndex:uk_graph_edge_del;index;index:idx_graph_edges_del_from,priority:1;index:idx_graph_edges_del_to,priority:1;index:idx_graph_edges_del_relation,priority:1;index:idx_graph_edges_del_from_rel,priority:1;index:idx_graph_edges_del_to_rel,priority:1;index:idx_graph_edges_del_id,priority:1"`
}

func (GraphEdge) TableName() string { return "graph_edges" }

const (
	GraphDirectionOut  = "out"
	GraphDirectionIn   = "in"
	GraphDirectionBoth = "both"
)

type GraphEdgeQuery struct {
	From          string
	To            string
	Node          string
	Direction     string
	Relation      string
	Tag           string
	Q             string
	FromQ         string
	ToQ           string
	RelationQ     string
	NodeQ         string
	CreatedAfter  string
	CreatedBefore string
	UpdatedAfter  string
	UpdatedBefore string
	Page          int
	PageSize      int
}

type GraphEdgeListResult struct {
	Items    []GraphEdge `json:"items"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type GraphEdgeUpdate struct {
	From     *string
	Relation *string
	To       *string
	Props    *string
	Tags     *string
}

type GraphSubgraphQuery struct {
	Center   string
	Depth    int
	MaxEdges int
	Relation string
	Tag      string
}

type GraphSubgraphResult struct {
	Center    string      `json:"center"`
	Depth     int         `json:"depth"`
	Nodes     []string    `json:"nodes"`
	Edges     []GraphEdge `json:"edges"`
	Truncated bool        `json:"truncated"`
}
