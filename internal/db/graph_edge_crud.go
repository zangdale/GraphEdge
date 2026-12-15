package db

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/model"
)

func (s *Store) applyGraphEdgeListFilters(tx *gorm.DB, q model.GraphEdgeQuery) *gorm.DB {
	node := strings.TrimSpace(q.Node)
	dir := strings.ToLower(strings.TrimSpace(q.Direction))
	if node != "" {
		switch dir {
		case model.GraphDirectionOut:
			tx = tx.Where("from_node = ?", node)
		case model.GraphDirectionIn:
			tx = tx.Where("to_node = ?", node)
		default:
			tx = tx.Where("(from_node = ? OR to_node = ?)", node, node)
		}
	}
	if from := strings.TrimSpace(q.From); from != "" {
		tx = tx.Where("from_node = ?", from)
	}
	if to := strings.TrimSpace(q.To); to != "" {
		tx = tx.Where("to_node = ?", to)
	}
	if rel := strings.TrimSpace(q.Relation); rel != "" {
		tx = tx.Where("relation = ?", rel)
	}
	if tag := strings.TrimSpace(q.Tag); tag != "" {
		tx = tx.Where("tags LIKE ?", graphTagLikePattern(tag))
	}
	if kw := strings.TrimSpace(q.Q); kw != "" {
		sql, args := likeIgnoreCaseSQL([]string{"from_node", "to_node", "relation", "props", "tags"}, kw)
		tx = tx.Where(sql, args...)
	}
	if kw := strings.TrimSpace(q.FromQ); kw != "" {
		sql, args := likeIgnoreCaseSQL([]string{"from_node"}, kw)
		tx = tx.Where(sql, args...)
	}
	if kw := strings.TrimSpace(q.ToQ); kw != "" {
		sql, args := likeIgnoreCaseSQL([]string{"to_node"}, kw)
		tx = tx.Where(sql, args...)
	}
	if kw := strings.TrimSpace(q.RelationQ); kw != "" {
		sql, args := likeIgnoreCaseSQL([]string{"relation"}, kw)
		tx = tx.Where(sql, args...)
	}
	if kw := strings.TrimSpace(q.NodeQ); kw != "" {
		switch dir {
		case model.GraphDirectionOut:
			sql, args := likeIgnoreCaseSQL([]string{"from_node"}, kw)
			tx = tx.Where(sql, args...)
		case model.GraphDirectionIn:
			sql, args := likeIgnoreCaseSQL([]string{"to_node"}, kw)
			tx = tx.Where(sql, args...)
		default:
			sql, args := likeIgnoreCaseSQL([]string{"from_node", "to_node"}, kw)
			tx = tx.Where(sql, args...)
		}
	}
	if t := strings.TrimSpace(q.CreatedAfter); t != "" {
		tx = tx.Where("created_at >= ?", t)
	}
	if t := strings.TrimSpace(q.CreatedBefore); t != "" {
		tx = tx.Where("created_at <= ?", t)
	}
	if t := strings.TrimSpace(q.UpdatedAfter); t != "" {
		tx = tx.Where("updated_at >= ?", t)
	}
	if t := strings.TrimSpace(q.UpdatedBefore); t != "" {
		tx = tx.Where("updated_at <= ?", t)
	}
	return tx
}

func (s *Store) listGraphEdgesFiltered(q model.GraphEdgeQuery) *gorm.DB {
	return s.applyGraphEdgeListFilters(notDeleted(s.db.Model(&model.GraphEdge{})), q)
}

func (s *Store) ListGraphEdges(q model.GraphEdgeQuery) (model.GraphEdgeListResult, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 200 {
		q.PageSize = 50
	}
	listKey := queryCacheKey("list", q)
	if v, ok := s.queryCacheGet(cacheNSGraph, listKey); ok {
		res := v.(model.GraphEdgeListResult)
		if res.Items == nil {
			res.Items = []model.GraphEdge{}
		}
		return res, nil
	}
	var total int64
	if err := s.listGraphEdgesFiltered(q).Count(&total).Error; err != nil {
		return model.GraphEdgeListResult{}, err
	}
	var items []model.GraphEdge
	err := s.listGraphEdgesFiltered(q).Order("id DESC").
		Limit(q.PageSize).
		Offset((q.Page - 1) * q.PageSize).
		Find(&items).Error
	if err != nil {
		return model.GraphEdgeListResult{}, err
	}
	if items == nil {
		items = []model.GraphEdge{}
	}
	res := model.GraphEdgeListResult{
		Items: items, Total: int(total), Page: q.Page, PageSize: q.PageSize,
	}
	s.queryCacheSet(cacheNSGraph, listKey, res)
	return res, nil
}

func (s *Store) GetGraphEdge(id int64) (model.GraphEdge, error) {
	if id <= 0 {
		return model.GraphEdge{}, fmt.Errorf("invalid id")
	}
	itemKey := queryCacheKey("id", id)
	if v, ok := s.queryCacheGet(cacheNSGraph, itemKey); ok {
		return v.(model.GraphEdge), nil
	}
	var row model.GraphEdge
	err := notDeleted(s.db).First(&row, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.GraphEdge{}, nil
	}
	if err != nil {
		return model.GraphEdge{}, err
	}
	s.queryCacheSet(cacheNSGraph, itemKey, row)
	return row, nil
}

func (s *Store) CreateGraphEdge(in model.GraphEdge) (model.GraphEdge, error) {
	from, relation, to, err := normalizeGraphTriple(in.From, in.Relation, in.To)
	if err != nil {
		return model.GraphEdge{}, err
	}
	props, err := normalizeGraphProps(in.Props)
	if err != nil {
		return model.GraphEdge{}, err
	}
	tags, err := normalizeGraphTagsJSON(in.Tags)
	if err != nil {
		return model.GraphEdge{}, err
	}
	now := model.NowUTC()
	row := model.GraphEdge{
		From: from, Relation: relation, To: to,
		Props: props, Tags: tags,
		CreatedAt: now, UpdatedAt: now, DelUnixAt: 0,
	}
	if err := s.db.Create(&row).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return model.GraphEdge{}, fmt.Errorf("edge already exists")
		}
		return model.GraphEdge{}, err
	}
	s.invalidateGraphCaches()
	return row, nil
}

func (s *Store) UpdateGraphEdge(id int64, upd model.GraphEdgeUpdate) (model.GraphEdge, error) {
	if id <= 0 {
		return model.GraphEdge{}, fmt.Errorf("invalid id")
	}
	row, err := s.GetGraphEdge(id)
	if err != nil {
		return model.GraphEdge{}, err
	}
	if row.ID == 0 {
		return model.GraphEdge{}, fmt.Errorf("not found")
	}
	if upd.From == nil && upd.Relation == nil && upd.To == nil && upd.Props == nil && upd.Tags == nil {
		return model.GraphEdge{}, fmt.Errorf("no fields to update")
	}
	from, relation, to := row.From, row.Relation, row.To
	if upd.From != nil {
		from = strings.TrimSpace(*upd.From)
	}
	if upd.Relation != nil {
		relation = strings.TrimSpace(*upd.Relation)
	}
	if upd.To != nil {
		to = strings.TrimSpace(*upd.To)
	}
	from, relation, to, err = normalizeGraphTriple(from, relation, to)
	if err != nil {
		return model.GraphEdge{}, err
	}
	row.From, row.Relation, row.To = from, relation, to
	if upd.Props != nil {
		props, err := normalizeGraphProps(*upd.Props)
		if err != nil {
			return model.GraphEdge{}, err
		}
		row.Props = props
	}
	if upd.Tags != nil {
		tags, err := normalizeGraphTagsJSON(*upd.Tags)
		if err != nil {
			return model.GraphEdge{}, err
		}
		row.Tags = tags
	}
	row.UpdatedAt = model.NowUTC()
	if err := s.db.Save(&row).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return model.GraphEdge{}, fmt.Errorf("edge already exists")
		}
		return model.GraphEdge{}, err
	}
	s.invalidateGraphCaches()
	return row, nil
}

func (s *Store) DeleteGraphEdge(id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid id")
	}
	row, err := s.GetGraphEdge(id)
	if err != nil {
		return err
	}
	if row.ID == 0 {
		return fmt.Errorf("not found")
	}
	now := nextDelUnixAt(s.db, "graph_edges",
		"from_node = ? AND relation = ? AND to_node = ? AND del_unix_at > 0",
		row.From, row.Relation, row.To)
	res := s.db.Model(&model.GraphEdge{}).
		Where("id = ? AND del_unix_at = ?", id, 0).
		Updates(map[string]any{
			"del_unix_at": now,
			"updated_at":  model.NowUTC(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("not found")
	}
	s.invalidateGraphCaches()
	return nil
}

func (s *Store) graphEdgesByEndpoint(nodes []string, col, relation, tag string) ([]model.GraphEdge, error) {
	tx := notDeleted(s.db.Model(&model.GraphEdge{})).Where(col+" IN ?", nodes)
	if rel := strings.TrimSpace(relation); rel != "" {
		tx = tx.Where("relation = ?", rel)
	}
	if tag := strings.TrimSpace(tag); tag != "" {
		tx = tx.Where("tags LIKE ?", graphTagLikePattern(tag))
	}
	var items []model.GraphEdge
	if err := tx.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func mergeGraphEdgesByID(chunks ...[]model.GraphEdge) []model.GraphEdge {
	byID := make(map[int64]model.GraphEdge)
	for _, chunk := range chunks {
		for _, e := range chunk {
			byID[e.ID] = e
		}
	}
	out := make([]model.GraphEdge, 0, len(byID))
	for _, e := range byID {
		out = append(out, e)
	}
	return out
}

func (s *Store) graphEdgesTouchingNodes(nodes []string, relation, tag string) ([]model.GraphEdge, error) {
	if len(nodes) == 0 {
		return nil, nil
	}
	fromItems, err := s.graphEdgesByEndpoint(nodes, "from_node", relation, tag)
	if err != nil {
		return nil, err
	}
	toItems, err := s.graphEdgesByEndpoint(nodes, "to_node", relation, tag)
	if err != nil {
		return nil, err
	}
	items := mergeGraphEdgesByID(fromItems, toItems)
	if tag := strings.TrimSpace(tag); tag != "" {
		filtered := items[:0]
		for _, it := range items {
			if graphEdgeHasTag(it.Tags, tag) {
				filtered = append(filtered, it)
			}
		}
		items = filtered
	}
	return items, nil
}

func (s *Store) BuildGraphSubgraph(q model.GraphSubgraphQuery) (model.GraphSubgraphResult, error) {
	center := strings.TrimSpace(q.Center)
	if center == "" {
		return model.GraphSubgraphResult{}, fmt.Errorf("center required")
	}
	subKey := queryCacheKey("subgraph", q)
	if v, ok := s.queryCacheGet(cacheNSGraph, subKey); ok {
		return v.(model.GraphSubgraphResult), nil
	}
	depth := q.Depth
	if depth < 1 {
		depth = 1
	}
	if depth > 3 {
		depth = 3
	}
	maxEdges := q.MaxEdges
	if maxEdges < 1 {
		maxEdges = 200
	}
	if maxEdges > 2000 {
		maxEdges = 2000
	}

	visited := map[string]bool{center: true}
	edgeByID := map[int64]model.GraphEdge{}
	truncated := false
	frontier := []string{center}

	for hop := 0; hop < depth; hop++ {
		if len(frontier) == 0 {
			break
		}
		edges, err := s.graphEdgesTouchingNodes(frontier, q.Relation, q.Tag)
		if err != nil {
			return model.GraphSubgraphResult{}, err
		}
		nextFrontier := make([]string, 0)
		for _, e := range edges {
			if _, ok := edgeByID[e.ID]; !ok {
				if len(edgeByID) >= maxEdges {
					truncated = true
					break
				}
				edgeByID[e.ID] = e
			}
			for _, n := range []string{e.From, e.To} {
				if !visited[n] {
					visited[n] = true
					nextFrontier = append(nextFrontier, n)
				}
			}
		}
		if truncated {
			break
		}
		frontier = nextFrontier
	}

	nodes := make([]string, 0, len(visited))
	for n := range visited {
		nodes = append(nodes, n)
	}
	edges := make([]model.GraphEdge, 0, len(edgeByID))
	for _, e := range edgeByID {
		edges = append(edges, e)
	}
	out := model.GraphSubgraphResult{
		Center: center, Depth: depth, Nodes: nodes, Edges: edges, Truncated: truncated,
	}
	s.queryCacheSet(cacheNSGraph, subKey, out)
	return out, nil
}
