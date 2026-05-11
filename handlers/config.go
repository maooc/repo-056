package handlers

import (
	"encoding/json"
	"net/http"

	"config-center/middleware"
	"config-center/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreateConfigDraftRequest struct {
	Key         string      `json:"key" binding:"required"`
	ValueType   string      `json:"value_type" binding:"required"`
	Value       string      `json:"value"`
	Description string      `json:"description"`
	GrayRule    interface{} `json:"gray_rule"`
}

type UpdateConfigDraftRequest struct {
	Value       string      `json:"value"`
	Description string      `json:"description"`
	GrayRule    interface{} `json:"gray_rule"`
}

func CreateConfigDraftHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		appID := c.Param("application_id")
		userID := middleware.GetCurrentUserID(c)

		var app models.Application
		if err := db.First(&app, appID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "Application not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		var req CreateConfigDraftRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		if req.ValueType != "boolean" && req.ValueType != "string" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "value_type must be 'boolean' or 'string'"})
			return
		}

		var existingConfig models.ConfigItem
		if err := db.Where("application_id = ? AND key = ?", app.ID, req.Key).First(&existingConfig).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Config key already exists"})
			return
		}

		var grayRule *string
		if req.GrayRule != nil {
			grayRuleJSON, _ := json.Marshal(req.GrayRule)
			grayRuleStr := string(grayRuleJSON)
			grayRule = &grayRuleStr
		}

		config := models.ConfigItem{
			ApplicationID: app.ID,
			Key:           req.Key,
			ValueType:     req.ValueType,
			Value:         req.Value,
			Status:        "draft",
			Description:   req.Description,
			GrayRule:      grayRule,
			CreatedBy:     userID,
			UpdatedBy:     userID,
		}

		if err := db.Create(&config).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create config draft"})
			return
		}

		createAuditLog(db, userID, "create_config_draft", "config_item", config.ID, map[string]interface{}{
			"key":   config.Key,
			"value": config.Value,
		})

		c.JSON(http.StatusCreated, config)
	}
}

func UpdateConfigDraftHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		configID := c.Param("config_id")
		userID := middleware.GetCurrentUserID(c)

		var config models.ConfigItem
		if err := db.First(&config, configID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "Config item not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		if config.Status != "draft" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Only draft configs can be updated"})
			return
		}

		var req UpdateConfigDraftRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		updates := map[string]interface{}{
			"updated_by": userID,
		}

		if req.Value != "" {
			updates["value"] = req.Value
		}
		if req.Description != "" {
			updates["description"] = req.Description
		}
		if req.GrayRule != nil {
			grayRuleJSON, _ := json.Marshal(req.GrayRule)
			grayRuleStr := string(grayRuleJSON)
			updates["gray_rule"] = &grayRuleStr
		}

		if err := db.Model(&config).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update config draft"})
			return
		}

		db.First(&config, configID)

		createAuditLog(db, userID, "update_config_draft", "config_item", config.ID, map[string]interface{}{
			"key":   config.Key,
			"value": config.Value,
		})

		c.JSON(http.StatusOK, config)
	}
}

func ListConfigsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		appID := c.Param("application_id")
		status := c.Query("status")

		var configs []models.ConfigItem
		query := db.Where("application_id = ?", appID)

		if status != "" {
			query = query.Where("status = ?", status)
		}

		if err := query.Order("created_at DESC").Find(&configs).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list configs"})
			return
		}

		c.JSON(http.StatusOK, configs)
	}
}
