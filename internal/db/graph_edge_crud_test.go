package db

import (
	"path/filepath"
	"testing"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/config"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/model"
)

func TestGraphEdgeCRUDAndQuery(t *testing.T) {
	store, err := Open(config.Database{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "graph.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	e1, err := store.CreateGraphEdge(model.GraphEdge{
		From: "香港", Relation: "属于", To: "中国", Props: "{}", Tags: `["geo"]`,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.CreateGraphEdge(model.GraphEdge{
		From: "中国", Relation: "位于", To: "亚洲", Props: "{}", Tags: `[]`,
	})
	if err != nil {
		t.Fatal(err)
	}

	list, err := store.ListGraphEdges(model.GraphEdgeQuery{
		Node: "香港", Direction: model.GraphDirectionBoth, Page: 1, PageSize: 50,
	})
	if err != nil || list.Total != 1 {
		t.Fatalf("node filter: %+v err=%v", list, err)
	}

	list, err = store.ListGraphEdges(model.GraphEdgeQuery{Q: "中国", Page: 1, PageSize: 50})
	if err != nil || list.Total < 2 {
		t.Fatalf("q filter: total=%d err=%v", list.Total, err)
	}

	sub, err := store.BuildGraphSubgraph(model.GraphSubgraphQuery{
		Center: "香港", Depth: 2, MaxEdges: 50,
	})
	if err != nil || len(sub.Edges) < 2 {
		t.Fatalf("subgraph: %+v err=%v", sub, err)
	}

	from := "中国香港"
	if _, err := store.UpdateGraphEdge(e1.ID, model.GraphEdgeUpdate{From: &from}); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteGraphEdge(e1.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := store.GetGraphEdge(e1.ID)
	if got.ID != 0 {
		t.Fatalf("expected soft deleted hidden")
	}
}
