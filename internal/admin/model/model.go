package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// User 用户模型
type User struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Username     string    `json:"username" gorm:"uniqueIndex;size:64;not null"`
	Email        string    `json:"email" gorm:"uniqueIndex;size:128;not null"`
	PasswordHash string    `json:"-" gorm:"size:256;not null"`
	Role         string    `json:"role" gorm:"size:32;not null;default:user"`
	Status       string    `json:"status" gorm:"size:32;not null;default:active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName 表名
func (User) TableName() string {
	return "users"
}

// ToolConfig 工具配置模型
type ToolConfig struct {
	ID          int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string          `json:"name" gorm:"uniqueIndex;size:128;not null"`
	DisplayName string          `json:"display_name" gorm:"size:256;not null"`
	Description string          `json:"description" gorm:"type:text"`
	Category    string          `json:"category" gorm:"size:64;not null;default:custom"`
	Config      *ToolConfigJSON `json:"config" gorm:"type:jsonb;default:'{}'"`
	Enabled     bool            `json:"enabled" gorm:"not null;default:true"`
	CreatedBy   *int64          `json:"created_by"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// TableName 表名
func (ToolConfig) TableName() string {
	return "tools"
}

// ToolConfigJSON 工具配置JSON
type ToolConfigJSON struct {
	Type       string            `json:"type"`
	Endpoint   string            `json:"endpoint,omitempty"`
	Method     string            `json:"method,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	Timeout    int               `json:"timeout,omitempty"`
	Parameters []ParamDef        `json:"parameters,omitempty"`
}

// Scan 实现 sql.Scanner 接口（从数据库读取 JSONB）
func (t *ToolConfigJSON) Scan(value any) error {
	if value == nil {
		return nil
	}
	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return nil
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, t)
}

// Value 实现 driver.Valuer 接口（写入数据库 JSONB）
func (t ToolConfigJSON) Value() (driver.Value, error) {
	if t.Type == "" {
		return []byte("{}"), nil
	}
	return json.Marshal(t)
}

// ParamDef 参数定义
type ParamDef struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Default     string `json:"default,omitempty"`
}

// CallLog 调用日志模型
type CallLog struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	ToolName   string    `json:"tool_name" gorm:"size:128;not null;index"`
	UserID     *int64    `json:"user_id" gorm:"index"`
	Params     string    `json:"params" gorm:"type:jsonb"`
	Result     string    `json:"result" gorm:"type:text"`
	IsError    bool      `json:"is_error" gorm:"not null;default:false"`
	DurationMs int       `json:"duration_ms" gorm:"not null;default:0"`
	CreatedAt  time.Time `json:"created_at" gorm:"index"`
}

// TableName 表名
func (CallLog) TableName() string {
	return "call_logs"
}
