package models

import (
	"time"

	"gorm.io/gorm"
)

type Host struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	Hostname     string         `gorm:"type:varchar(200);not null" json:"hostname"`                      // 主机名
	IP           string         `gorm:"type:varchar(50);not null;uniqueIndex" json:"ip"`                 // IP地址
	CPUCores     int            `gorm:"not null;default:1" json:"cpu_cores"`                             // CPU核数
	MemoryGB     float64        `gorm:"not null;default:1.0" json:"memory_gb"`                           // 内存（GB）
	Status       int            `gorm:"not null;default:2" json:"status"`                                // 状态：0=UP, 1=DOWN, 2=未知
	CPUUsage     float64        `gorm:"default:0" json:"cpu_usage"`                                      // CPU使用率 (%)
	MemoryUsage  float64        `gorm:"default:0" json:"memory_usage"`                                   // 内存使用率 (%)
	DiskUsage    float64        `gorm:"default:0" json:"disk_usage"`                                     // 根分区使用率 (%)
}

