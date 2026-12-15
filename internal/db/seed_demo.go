package db

import (
	"fmt"
	"strings"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/model"
)

var demoGraphEdges = []model.GraphEdge{
	{From: "香港", Relation: "属于", To: "中国", Props: `{"type":"admin"}`, Tags: `["geo","demo"]`},
	{From: "中国", Relation: "位于", To: "亚洲", Props: `{"type":"continent"}`, Tags: `["geo","demo"]`},
	{From: "亚洲", Relation: "包含", To: "日本", Props: `{}`, Tags: `["geo","demo"]`},
	{From: "日本", Relation: "贸易伙伴", To: "中国", Props: `{"weight":0.8}`, Tags: `["trade","demo"]`},
	{From: "深圳", Relation: "属于", To: "广东", Props: `{}`, Tags: `["geo","demo"]`},
	{From: "广东", Relation: "属于", To: "中国", Props: `{}`, Tags: `["geo","demo"]`},
	{From: "平安银行", Relation: "总部位于", To: "深圳", Props: `{"industry":"bank"}`, Tags: `["org","demo"]`},
	{From: "特斯拉", Relation: "上市于", To: "纳斯达克", Props: `{"ticker":"TSLA"}`, Tags: `["equity","demo"]`},
	{From: "苹果", Relation: "竞争", To: "特斯拉", Props: `{"domain":"mobility"}`, Tags: `["equity","demo"]`},
	{From: "红杉资本", Relation: "投资", To: "特斯拉", Props: `{"round":"growth"}`, Tags: `["vc","demo"]`},
}

// SeedDemoGraphEdges 写入演示边，已存在的三元组（from/relation/to）会跳过。
func (s *Store) SeedDemoGraphEdges() (created int, skipped int, err error) {
	for _, in := range demoGraphEdges {
		_, err := s.CreateGraphEdge(in)
		if err != nil {
			if strings.Contains(err.Error(), "already exists") {
				skipped++
				continue
			}
			return created, skipped, fmt.Errorf("%s —[%s]→ %s: %w", in.From, in.Relation, in.To, err)
		}
		created++
	}
	return created, skipped, nil
}