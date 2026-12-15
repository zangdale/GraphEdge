package db

import "gorm.io/gorm"

// ensureGraphEdgesIndexes 为 graph_edges 补充复合索引（del_unix_at 在前，匹配 notDeleted 过滤）。
// 每次启动执行 CREATE INDEX IF NOT EXISTS，已有库无需仅靠 AutoMigrate。
func ensureGraphEdgesIndexes(gdb *gorm.DB) error {
	if !gdb.Migrator().HasTable("graph_edges") {
		return nil
	}
	stmts := []string{
		`CREATE INDEX IF NOT EXISTS idx_graph_edges_del_from ON graph_edges(del_unix_at, from_node)`,
		`CREATE INDEX IF NOT EXISTS idx_graph_edges_del_to ON graph_edges(del_unix_at, to_node)`,
		`CREATE INDEX IF NOT EXISTS idx_graph_edges_del_relation ON graph_edges(del_unix_at, relation)`,
		`CREATE INDEX IF NOT EXISTS idx_graph_edges_del_from_rel ON graph_edges(del_unix_at, from_node, relation)`,
		`CREATE INDEX IF NOT EXISTS idx_graph_edges_del_to_rel ON graph_edges(del_unix_at, to_node, relation)`,
		`CREATE INDEX IF NOT EXISTS idx_graph_edges_del_id ON graph_edges(del_unix_at, id)`,
	}
	for _, sql := range stmts {
		if err := gdb.Exec(sql).Error; err != nil {
			return err
		}
	}
	return nil
}