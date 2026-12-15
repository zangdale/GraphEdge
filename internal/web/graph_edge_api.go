package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/model"
)

type graphEdgeJSON struct {
	From     string          `json:"from"`
	Relation string          `json:"relation"`
	To       string          `json:"to"`
	Props    json.RawMessage `json:"props,omitempty"`
	Tags     []string        `json:"tags,omitempty"`
}

func (s *Server) graphEdgesPage(w http.ResponseWriter, r *http.Request) {
	s.renderPage(w, r, "graph_edges.html")
}

func (s *Server) graphEntityPage(w http.ResponseWriter, r *http.Request) {
	s.renderPage(w, r, "graph_entity.html")
}

func graphEdgeQueryFromURL(q map[string][]string) model.GraphEdgeQuery {
	get := func(k string) string { return strings.TrimSpace(first(q[k])) }
	page, _ := strconv.Atoi(get("page"))
	pageSize, _ := strconv.Atoi(get("page_size"))
	return model.GraphEdgeQuery{
		From: get("from"), To: get("to"), Node: get("node"), Direction: get("direction"),
		Relation: get("relation"), Tag: get("tag"), Q: get("q"),
		FromQ: get("from_q"), ToQ: get("to_q"), RelationQ: get("relation_q"), NodeQ: get("node_q"),
		CreatedAfter: get("created_after"), CreatedBefore: get("created_before"),
		UpdatedAfter: get("updated_after"), UpdatedBefore: get("updated_before"),
		Page: page, PageSize: pageSize,
	}
}

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}

func propsFromBody(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "{}", nil
	}
	return db.NormalizeGraphPropsExported(string(raw))
}

func tagsFromSlice(tags []string) (string, error) {
	b, err := json.Marshal(tags)
	if err != nil {
		return "", err
	}
	return db.NormalizeGraphTagsExported(string(b))
}

func (s *Server) listGraphEdges(w http.ResponseWriter, r *http.Request) {
	res, err := s.store.ListGraphEdges(graphEdgeQueryFromURL(r.URL.Query()))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, res)
}

func (s *Server) getGraphSubgraph(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	center := strings.TrimSpace(first(q["center"]))
	depth, _ := strconv.Atoi(first(q["depth"]))
	maxEdges, _ := strconv.Atoi(first(q["max_edges"]))
	res, err := s.store.BuildGraphSubgraph(model.GraphSubgraphQuery{
		Center: center, Depth: depth, MaxEdges: maxEdges,
		Relation: first(q["relation"]), Tag: first(q["tag"]),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, res)
}

func (s *Server) getGraphEdge(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	it, err := s.store.GetGraphEdge(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if it.ID == 0 {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, it)
}

func (s *Server) createGraphEdge(w http.ResponseWriter, r *http.Request) {
	var body graphEdgeJSON
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	props, err := propsFromBody(body.Props)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	tags, err := tagsFromSlice(body.Tags)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	it, err := s.store.CreateGraphEdge(model.GraphEdge{
		From: body.From, Relation: body.Relation, To: body.To,
		Props: props, Tags: tags,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, it)
}

func (s *Server) updateGraphEdge(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	var body graphEdgeJSON
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	upd := model.GraphEdgeUpdate{}
	if body.From != "" {
		upd.From = &body.From
	}
	if body.Relation != "" {
		upd.Relation = &body.Relation
	}
	if body.To != "" {
		upd.To = &body.To
	}
	if len(body.Props) > 0 {
		props, err := propsFromBody(body.Props)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		upd.Props = &props
	}
	if body.Tags != nil {
		tags, err := tagsFromSlice(body.Tags)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		upd.Tags = &tags
	}
	it, err := s.store.UpdateGraphEdge(id, upd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, it)
}

func (s *Server) deleteGraphEdge(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	if err := s.store.DeleteGraphEdge(id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "id": id})
}
