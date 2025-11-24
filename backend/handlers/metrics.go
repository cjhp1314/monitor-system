package handlers

import (
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"monitor-system/services"
)

type MetricsHandler struct {
	vmService *services.VictoriaMetricsService
}

func NewMetricsHandler(vmService *services.VictoriaMetricsService) *MetricsHandler {
	return &MetricsHandler{vmService: vmService}
}

// ReceiveTelegrafData 接收Telegraf上报的数据
func (h *MetricsHandler) ReceiveTelegrafData(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	if err := h.vmService.WriteMetrics(body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Metrics received successfully"})
}

// QueryMetrics 查询监控数据
func (h *MetricsHandler) QueryMetrics(c *gin.Context) {
	query := c.Query("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter is required"})
		return
	}

	startStr := c.DefaultQuery("start", time.Now().Add(-1*time.Hour).Format(time.RFC3339))
	endStr := c.DefaultQuery("end", time.Now().Format(time.RFC3339))

	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start time format"})
		return
	}

	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end time format"})
		return
	}

	result, err := h.vmService.QueryMetrics(query, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ListMetrics 列出可用的指标
func (h *MetricsHandler) ListMetrics(c *gin.Context) {
	// 这个接口需要调用VictoriaMetrics的label values API
	// 简化实现，返回常用指标列表
	metrics := []string{
		"cpu_usage",
		"memory_usage",
		"disk_usage",
		"network_bytes",
		"system_load",
	}

	c.JSON(http.StatusOK, gin.H{"metrics": metrics})
}

