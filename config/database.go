package config

// Database 数据库连接（JSON 配置文件中的 database 段）。
// driver: sqlite | mysql | postgres
//
// dsn 示例：
//   sqlite:   data/graphedge.db
//   mysql:    user:pass@tcp(127.0.0.1:3306)/graphedge?charset=utf8mb4&parseTime=True&loc=Local
//   postgres: host=127.0.0.1 user=graphedge password=pass dbname=graphedge port=5432 sslmode=disable
type Database struct {
	Driver string `json:"driver"`
	DSN    string `json:"dsn"`
}
