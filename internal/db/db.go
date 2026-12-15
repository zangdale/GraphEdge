package db

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/config"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/model"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/version"
)

type Store struct {
	db     *gorm.DB
	driver string
	mu     sync.Mutex
	qcache queryCache
}

func Open(cfg config.Database) (*Store, error) {
	driver := strings.ToLower(strings.TrimSpace(cfg.Driver))
	dsn := strings.TrimSpace(cfg.DSN)
	if driver == "" {
		driver = "sqlite"
	}

	gormCfg := &gorm.Config{
		Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
		}),
		DisableForeignKeyConstraintWhenMigrating: true,
	}
	var (
		gdb *gorm.DB
		err error
	)
	switch driver {
	case "sqlite", "sqlite3":
		driver = "sqlite"
		if dsn == "" {
			dsn = "data/graphedge.db"
		}
		if dir := filepath.Dir(dsn); dir != "." && !strings.Contains(dsn, "://") {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create db dir: %w", err)
			}
		}
		if !strings.Contains(dsn, "?") {
			dsn += "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(0)"
		}
		gdb, err = gorm.Open(sqlite.Open(dsn), gormCfg)
	case "mysql":
		gdb, err = gorm.Open(mysql.Open(dsn), gormCfg)
	case "postgres", "postgresql":
		driver = "postgres"
		gdb, err = gorm.Open(postgres.Open(dsn), gormCfg)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}
	if err != nil {
		return nil, err
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, err
	}
	if driver == "sqlite" {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	s := &Store{db: gdb, driver: driver, qcache: newQueryCache()}
	log.Print("graphedge db: opening migrations")
	migrateModels := []any{
		&model.GraphEdge{},
		&model.APIKey{},
	}
	if err := ensureSchemaVersionTable(gdb); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if _, err := adoptGORMSchemaVersionIfReady(gdb, version.Display()); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if gormAutoMigrateRequired(gdb) {
		if err := runGORMSchemaMigrate(gdb, migrateModels, version.Display()); err != nil {
			_ = sqlDB.Close()
			return nil, err
		}
	} else {
		log.Printf("graphedge db: gorm AutoMigrate skipped (schema version %d unchanged)", gormSchemaVersion)
	}
	if err := ensureGraphEdgesIndexes(gdb); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	log.Print("graphedge db: ready")
	return s, nil
}

func (s *Store) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}