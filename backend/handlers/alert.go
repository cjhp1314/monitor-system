package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"monitor-system/database"
	"monitor-system/models"
)

type AlertHandler struct{}

func NewAlertHandler() *AlertHandler {
	return &AlertHandler{}
}

type CreateAlertRuleRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Metric      string  `json:"metric" binding:"required"`
	Condition   string  `json:"condition" binding:"required"`
	Threshold   float64 `json:"threshold" binding:"required"`
	Duration    int     `json:"duration" binding:"required"`
	Enabled     bool    `json:"enabled"`
}

type UpdateAlertRuleRequest struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Metric      *string  `json:"metric"`
	Condition   *string  `json:"condition"`
	Threshold   *float64 `json:"threshold"`
	Duration    *int     `json:"duration"`
	Enabled     *bool    `json:"enabled"`
}

func (h *AlertHandler) CreateAlertRule(c *gin.Context) {
	var req CreateAlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")

	rule := models.AlertRule{
		Name:        req.Name,
		Description: req.Description,
		Metric:      req.Metric,
		Condition:   req.Condition,
		Threshold:   req.Threshold,
		Duration:    req.Duration,
		Enabled:     req.Enabled,
		UserID:      userID.(uint),
	}

	if err := database.DB.Create(&rule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create alert rule"})
		return
	}

	c.JSON(http.StatusCreated, rule)
}

func (h *AlertHandler) ListAlertRules(c *gin.Context) {
	var rules []models.AlertRule
	if err := database.DB.Find(&rules).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch alert rules"})
		return
	}

	c.JSON(http.StatusOK, rules)
}

func (h *AlertHandler) GetAlertRule(c *gin.Context) {
	var rule models.AlertRule
	if err := database.DB.First(&rule, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Alert rule not found"})
		return
	}

	c.JSON(http.StatusOK, rule)
}

func (h *AlertHandler) UpdateAlertRule(c *gin.Context) {
	var rule models.AlertRule
	if err := database.DB.First(&rule, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Alert rule not found"})
		return
	}

	var req UpdateAlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name != nil {
		rule.Name = *req.Name
	}
	if req.Description != nil {
		rule.Description = *req.Description
	}
	if req.Metric != nil {
		rule.Metric = *req.Metric
	}
	if req.Condition != nil {
		rule.Condition = *req.Condition
	}
	if req.Threshold != nil {
		rule.Threshold = *req.Threshold
	}
	if req.Duration != nil {
		rule.Duration = *req.Duration
	}
	if req.Enabled != nil {
		rule.Enabled = *req.Enabled
	}

	if err := database.DB.Save(&rule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update alert rule"})
		return
	}

	c.JSON(http.StatusOK, rule)
}

func (h *AlertHandler) DeleteAlertRule(c *gin.Context) {
	if err := database.DB.Delete(&models.AlertRule{}, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete alert rule"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Alert rule deleted successfully"})
}

