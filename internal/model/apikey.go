package model

// APIKey 访问密钥，表 api_keys。
// 可用于 MCP 与 /api 的 Authorization Bearer 或 ?token=。
type APIKey struct {
	ID          int64  `json:"id" gorm:"primaryKey"`
	Name        string `json:"name" gorm:"size:128;not null"`
	Key         string `json:"key" gorm:"size:128;not null;uniqueIndex:uk_api_keys_key"`
	Description string `json:"description" gorm:"size:512"`
	Enabled     bool   `json:"enabled" gorm:"not null;default:true"`
	CreatedAt   string `json:"created_at" gorm:"size:64;not null"`
	UpdatedAt   string `json:"updated_at" gorm:"size:64;not null"`
}

func (APIKey) TableName() string { return "api_keys" }

type APIKeyQuery struct {
	Keyword  string
	Page     int
	PageSize int
}

type APIKeyListResult struct {
	Items    []APIKey `json:"items"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
}
