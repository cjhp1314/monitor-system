package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"monitor-system/database"
	"monitor-system/models"
)

type HostHandler struct{}

func NewHostHandler() *HostHandler {
	return &HostHandler{}
}

type CreateHostRequest struct {
	Hostname    string  `json:"hostname" binding:"required"`
	IP          string  `json:"ip" binding:"required"`
	CPUCores    int     `json:"cpu_cores" binding:"required,min=1"`
	MemoryGB    float64 `json:"memory_gb" binding:"required,min=0.1"`
	Status      *int    `json:"status"`       // 状态：0=UP, 1=DOWN, 2=未知
	CPUUsage    *float64 `json:"cpu_usage"`    // CPU使用率
	MemoryUsage *float64 `json:"memory_usage"` // 内存使用率
	DiskUsage   *float64 `json:"disk_usage"`   // 根分区使用率
}

type UpdateHostRequest struct {
	Hostname    *string  `json:"hostname"`
	IP          *string  `json:"ip"`
	CPUCores    *int     `json:"cpu_cores"`
	MemoryGB    *float64 `json:"memory_gb"`
	Status      *int     `json:"status"`
	CPUUsage    *float64 `json:"cpu_usage"`
	MemoryUsage *float64 `json:"memory_usage"`
	DiskUsage   *float64 `json:"disk_usage"`
}

func (h *HostHandler) CreateHost(c *gin.Context) {
	var req CreateHostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查IP是否已存在
	var existingHost models.Host
	if err := database.DB.Where("ip = ?", req.IP).First(&existingHost).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "IP地址已存在"})
		return
	}

	status := 2 // 默认未知
	if req.Status != nil {
		status = *req.Status
	}

	cpuUsage := 0.0
	if req.CPUUsage != nil {
		cpuUsage = *req.CPUUsage
	}

	memoryUsage := 0.0
	if req.MemoryUsage != nil {
		memoryUsage = *req.MemoryUsage
	}

	diskUsage := 0.0
	if req.DiskUsage != nil {
		diskUsage = *req.DiskUsage
	}

	host := models.Host{
		Hostname:    req.Hostname,
		IP:          req.IP,
		CPUCores:    req.CPUCores,
		MemoryGB:    req.MemoryGB,
		Status:      status,
		CPUUsage:    cpuUsage,
		MemoryUsage: memoryUsage,
		DiskUsage:   diskUsage,
	}

	if err := database.DB.Create(&host).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建主机失败"})
		return
	}

	c.JSON(http.StatusCreated, host)
}

func (h *HostHandler) ListHosts(c *gin.Context) {
	var hosts []models.Host
	if err := database.DB.Order("created_at DESC").Find(&hosts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取主机列表失败"})
		return
	}

	c.JSON(http.StatusOK, hosts)
}

func (h *HostHandler) GetHost(c *gin.Context) {
	var host models.Host
	if err := database.DB.First(&host, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	c.JSON(http.StatusOK, host)
}

func (h *HostHandler) UpdateHost(c *gin.Context) {
	var host models.Host
	if err := database.DB.First(&host, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	var req UpdateHostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 如果更新IP，检查新IP是否已被其他主机使用
	if req.IP != nil && *req.IP != host.IP {
		var existingHost models.Host
		if err := database.DB.Where("ip = ? AND id != ?", *req.IP, host.ID).First(&existingHost).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "IP地址已被其他主机使用"})
			return
		}
		host.IP = *req.IP
	}

	if req.Hostname != nil {
		host.Hostname = *req.Hostname
	}
	if req.CPUCores != nil {
		host.CPUCores = *req.CPUCores
	}
	if req.MemoryGB != nil {
		host.MemoryGB = *req.MemoryGB
	}
	if req.Status != nil {
		host.Status = *req.Status
	}
	if req.CPUUsage != nil {
		host.CPUUsage = *req.CPUUsage
	}
	if req.MemoryUsage != nil {
		host.MemoryUsage = *req.MemoryUsage
	}
	if req.DiskUsage != nil {
		host.DiskUsage = *req.DiskUsage
	}

	if err := database.DB.Save(&host).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新主机失败"})
		return
	}

	c.JSON(http.StatusOK, host)
}

func (h *HostHandler) DeleteHost(c *gin.Context) {
	if err := database.DB.Delete(&models.Host{}, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除主机失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "主机删除成功"})
}

