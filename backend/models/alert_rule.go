package models

import (
	"time"

	"gorm.io/gorm"
)

type AlertRule struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Name        string         `gorm:"type:varchar(200);not null" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	Metric      string         `gorm:"type:varchar(100);not null" json:"metric"`        // 指标名称，如 cpu_usage
	Condition   string         `gorm:"type:varchar(10);not null" json:"condition"`      // 条件：>, <, >=, <=, ==
	Threshold   float64        `gorm:"not null" json:"threshold"`                       // 阈值
	Duration    int            `gorm:"not null" json:"duration"`                        // 持续时间（秒）
	Enabled     bool           `gorm:"default:true" json:"enabled"`                     // 是否启用
	UserID      uint           `gorm:"not null" json:"user_id"`                         // 创建者ID
}

