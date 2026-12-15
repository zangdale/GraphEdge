package db

import (
	"errors"
	"fmt"
	"log"

	"gorm.io/gorm"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/model"
)

// gormSchemaVersion 仅在 AutoMigrate 模型集合或字段/索引变更时递增。
const gormSchemaVersion = 1

type graphedgeSchemaVersion struct {
	ID        int    `gorm:"primaryKey"`
	Version   int    `gorm:"not null"`
	AppBuild  string `gorm:"size:64"`
	UpdatedAt string `gorm:"size:64;not null"`
}

func (graphedgeSchemaVersion) TableName() string { return "graphedge_schema_version" }

func ensureSchemaVersionTable(gdb *gorm.DB) error {
	return gdb.AutoMigrate(&graphedgeSchemaVersion{})
}

func readGORMSchemaVersion(gdb *gorm.DB) (int, bool) {
	var row graphedgeSchemaVersion
	err := gdb.First(&row, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, false
	}
	if err != nil {
		return 0, false
	}
	return row.Version, true
}

func writeGORMSchemaVersion(gdb *gorm.DB, appBuild string) error {
	row := graphedgeSchemaVersion{
		ID:        1,
		Version:   gormSchemaVersion,
		AppBuild:  appBuild,
		UpdatedAt: model.NowUTC(),
	}
	return gdb.Save(&row).Error
}

var gormCoreTables = []string{"graph_edges", "api_keys"}

func gormCoreTablesPresent(gdb *gorm.DB) bool {
	for _, table := range gormCoreTables {
		if !gdb.Migrator().HasTable(table) {
			return false
		}
	}
	return true
}

func adoptGORMSchemaVersionIfReady(gdb *gorm.DB, appBuild string) (bool, error) {
	if _, ok := readGORMSchemaVersion(gdb); ok {
		return false, nil
	}
	if !gormCoreTablesPresent(gdb) {
		return false, nil
	}
	log.Printf("graphedge db: adopt existing schema as version %d", gormSchemaVersion)
	if err := writeGORMSchemaVersion(gdb, appBuild); err != nil {
		return false, err
	}
	return true, nil
}

func gormAutoMigrateRequired(gdb *gorm.DB) bool {
	stored, ok := readGORMSchemaVersion(gdb)
	if !ok {
		return true
	}
	if stored != gormSchemaVersion {
		return true
	}
	return !gormCoreTablesPresent(gdb)
}

func runGORMSchemaMigrate(gdb *gorm.DB, migrateModels []any, appBuild string) error {
	log.Printf("graphedge db: gorm AutoMigrate (schema version %d)", gormSchemaVersion)
	if err := gdb.AutoMigrate(migrateModels...); err != nil {
		return err
	}
	if err := writeGORMSchemaVersion(gdb, appBuild); err != nil {
		return fmt.Errorf("record schema version: %w", err)
	}
	return nil
}