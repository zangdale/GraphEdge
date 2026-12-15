package db

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/model"
)

func generateAPIKeyToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "sk-" + hex.EncodeToString(b), nil
}

func (s *Store) ListAPIKeys(q model.APIKeyQuery) (model.APIKeyListResult, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 200 {
		q.PageSize = 50
	}
	tx := s.db.Model(&model.APIKey{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		sql, args := likeIgnoreCaseSQL([]string{"name", "description", "key"}, kw)
		tx = tx.Where(sql, args...)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return model.APIKeyListResult{}, err
	}
	var items []model.APIKey
	err := tx.Order("id DESC").Limit(q.PageSize).Offset((q.Page - 1) * q.PageSize).Find(&items).Error
	if err != nil {
		return model.APIKeyListResult{}, err
	}
	if items == nil {
		items = []model.APIKey{}
	}
	return model.APIKeyListResult{Items: items, Total: int(total), Page: q.Page, PageSize: q.PageSize}, nil
}

func (s *Store) CreateAPIKey(name, description string) (model.APIKey, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.APIKey{}, fmt.Errorf("name required")
	}
	if len(name) > 128 {
		return model.APIKey{}, fmt.Errorf("name too long")
	}
	description = strings.TrimSpace(description)
	if len(description) > 512 {
		return model.APIKey{}, fmt.Errorf("description too long")
	}
	token, err := generateAPIKeyToken()
	if err != nil {
		return model.APIKey{}, err
	}
	now := model.NowUTC()
	row := model.APIKey{
		Name:        name,
		Key:         token,
		Description: description,
		Enabled:     true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.db.Create(&row).Error; err != nil {
		return model.APIKey{}, err
	}
	return row, nil
}

func (s *Store) UpdateAPIKey(id int64, name *string, description *string, enabled *bool, rotate bool) (model.APIKey, error) {
	if id <= 0 {
		return model.APIKey{}, fmt.Errorf("invalid id")
	}
	var row model.APIKey
	if err := s.db.First(&row, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.APIKey{}, fmt.Errorf("not found")
		}
		return model.APIKey{}, err
	}
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" {
			return model.APIKey{}, fmt.Errorf("name required")
		}
		if len(n) > 128 {
			return model.APIKey{}, fmt.Errorf("name too long")
		}
		row.Name = n
	}
	if description != nil {
		d := strings.TrimSpace(*description)
		if len(d) > 512 {
			return model.APIKey{}, fmt.Errorf("description too long")
		}
		row.Description = d
	}
	if enabled != nil {
		row.Enabled = *enabled
	}
	if rotate {
		token, err := generateAPIKeyToken()
		if err != nil {
			return model.APIKey{}, err
		}
		row.Key = token
	}
	row.UpdatedAt = model.NowUTC()
	if err := s.db.Save(&row).Error; err != nil {
		return model.APIKey{}, err
	}
	return row, nil
}

func (s *Store) DeleteAPIKey(id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid id")
	}
	res := s.db.Delete(&model.APIKey{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

func (s *Store) ValidAPIKey(token string) (bool, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return false, nil
	}
	var n int64
	err := s.db.Model(&model.APIKey{}).Where(&model.APIKey{Key: token, Enabled: true}).Count(&n).Error
	return n > 0, err
}

func (s *Store) CountEnabledAPIKeys() (int64, error) {
	var n int64
	err := s.db.Model(&model.APIKey{}).Where("enabled = ?", true).Count(&n).Error
	return n, err
}
