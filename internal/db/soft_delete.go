package db

import (
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/model"
	"gorm.io/gorm"
)

// notDeleted 仅未软删记录（del_unix_at = 0）。
func notDeleted(db *gorm.DB) *gorm.DB {
	return db.Where("del_unix_at = ?", 0)
}

func notDeletedCol(db *gorm.DB, table string) *gorm.DB {
	return db.Where(table+".del_unix_at = ?", 0)
}

// nextDelUnixAt 取不小于 now 的删除时间戳，避免与同唯一键已删行在同一秒冲突。
func nextDelUnixAt(db *gorm.DB, table, where string, args ...any) int64 {
	now := model.NowUnix()
	var max int64
	q := db.Table(table).Select("COALESCE(MAX(del_unix_at), 0)")
	if where != "" {
		q = q.Where(where, args...)
	}
	_ = q.Scan(&max).Error
	if max >= now {
		return max + 1
	}
	return now
}
