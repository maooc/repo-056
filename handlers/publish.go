package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"config-center/middleware"
	"config-center/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreatePublishRequestRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

type ApprovePublishRequest struct {
	Approved bool `json:"approved" binding:"required"`
}

func CreatePublishRequestHandler(db *gorm.DB) gin.HandlerFunc {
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

		var req CreatePublishRequestRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		var pendingRequests []models.PublishRequest
		if err := db.Where("application_id = ? AND status = ?", app.ID, "pending").Find(&pendingRequests).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		if len(pendingRequests) > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "There is already a pending publish request for this application"})
			return
		}

		var draftConfigs []models.ConfigItem
		if err := db.Where("application_id = ? AND status = ?", app.ID, "draft").Find(&draftConfigs).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		if len(draftConfigs) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No draft configs to publish"})
			return
		}

		publishRequest := models.PublishRequest{
			ApplicationID: app.ID,
			Status:        "pending",
			Title:         req.Title,
			Description:   req.Description,
			CreatedBy:     userID,
		}

		if err := db.Create(&publishRequest).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create publish request"})
			return
		}

		createAuditLog(db, userID, "create_publish_request", "publish_request", publishRequest.ID, map[string]interface{}{
			"title": publishRequest.Title,
		})

		c.JSON(http.StatusCreated, publishRequest)
	}
}

func ApprovePublishHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.Param("request_id")
		userID := middleware.GetCurrentUserID(c)
		userRole := middleware.GetCurrentUserRole(c)

		var publishRequest models.PublishRequest
		if err := db.First(&publishRequest, requestID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "Publish request not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		if publishRequest.Status != "pending" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Publish request is not in pending status"})
			return
		}

		var req ApprovePublishRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		if req.Approved {
			if userRole != "admin" {
				c.JSON(http.StatusForbidden, gin.H{"error": "Only admin can approve publish requests"})
				return
			}

			now := time.Now()
			publishRequest.Status = "approved"
			publishRequest.ApprovedBy = &userID
			publishRequest.ApprovedAt = &now

			if err := db.Save(&publishRequest).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to approve publish request"})
				return
			}

			var currentConfigs []models.ConfigItem
			if err := db.Where("application_id = ? AND status = ?", publishRequest.ApplicationID, "published").Find(&currentConfigs).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
				return
			}

			if err := db.Model(&models.ConfigItem{}).
				Where("application_id = ? AND status = ?", publishRequest.ApplicationID, "draft").
				Updates(map[string]interface{}{"status": "published", "updated_by": userID}).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to publish drafts"})
				return
			}

			var allConfigs []models.ConfigItem
			if err := db.Where("application_id = ? AND status = ?", publishRequest.ApplicationID, "published").Find(&allConfigs).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
				return
			}

			configsSnapshot := make([]map[string]interface{}, len(allConfigs))
			for i, cfg := range allConfigs {
				configsSnapshot[i] = map[string]interface{}{
					"key":         cfg.Key,
					"value_type":  cfg.ValueType,
					"value":       cfg.Value,
					"status":      cfg.Status,
					"gray_rule":   cfg.GrayRule,
					"description": cfg.Description,
				}
			}

			snapshot := map[string]interface{}{
				"configs": configsSnapshot,
			}
			snapshotJSON, _ := json.Marshal(snapshot)

			var maxVersion int
			db.Model(&models.ConfigVersion{}).Where("application_id = ?", publishRequest.ApplicationID).
				Select("COALESCE(MAX(version), 0)").Scan(&maxVersion)

			if err := db.Model(&models.ConfigVersion{}).
				Where("application_id = ? AND is_current = ?", publishRequest.ApplicationID, true).
				Update("is_current", false).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update previous version"})
				return
			}

			newVersion := models.ConfigVersion{
				ApplicationID:    publishRequest.ApplicationID,
				Version:          maxVersion + 1,
				ConfigSnapshot:   string(snapshotJSON),
				IsCurrent:        true,
				PublishedBy:      userID,
				PublishRequestID: &publishRequest.ID,
			}

			if err := db.Create(&newVersion).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create new version"})
				return
			}

			createAuditLog(db, userID, "approve_publish", "publish_request", publishRequest.ID, map[string]interface{}{
				"version": newVersion.Version,
			})

			c.JSON(http.StatusOK, gin.H{
				"message":         "Publish request approved and new version created",
				"version":         newVersion.Version,
				"publish_request": publishRequest,
			})
		} else {
			publishRequest.Status = "rejected"
			publishRequest.ApprovedBy = &userID

			if err := db.Save(&publishRequest).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reject publish request"})
				return
			}

			createAuditLog(db, userID, "reject_publish", "publish_request", publishRequest.ID, map[string]interface{}{
				"title": publishRequest.Title,
			})

			c.JSON(http.StatusOK, gin.H{
				"message":         "Publish request rejected",
				"publish_request": publishRequest,
			})
		}
	}
}
