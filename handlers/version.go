package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"config-center/middleware"
	"config-center/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ListVersionsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		appID := c.Param("application_id")

		var versions []models.ConfigVersion
		if err := db.Where("application_id = ?", appID).
			Order("version DESC").
			Find(&versions).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list versions"})
			return
		}

		c.JSON(http.StatusOK, versions)
	}
}

func RollbackVersionHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		versionID := c.Param("version_id")
		userID := middleware.GetCurrentUserID(c)

		var targetVersion models.ConfigVersion
		if err := db.First(&targetVersion, versionID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "Version not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		if targetVersion.IsCurrent {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot rollback to current version"})
			return
		}

		var maxVersion int
		db.Model(&models.ConfigVersion{}).Where("application_id = ?", targetVersion.ApplicationID).
			Select("COALESCE(MAX(version), 0)").Scan(&maxVersion)

		if err := db.Model(&models.ConfigVersion{}).
			Where("application_id = ? AND is_current = ?", targetVersion.ApplicationID, true).
			Update("is_current", false).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update current version"})
			return
		}

		newVersion := models.ConfigVersion{
			ApplicationID:  targetVersion.ApplicationID,
			Version:        maxVersion + 1,
			ConfigSnapshot: targetVersion.ConfigSnapshot,
			IsCurrent:      true,
			PublishedBy:    userID,
		}

		if err := db.Create(&newVersion).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rollback version"})
			return
		}

		var snapshot map[string]interface{}
		if err := json.Unmarshal([]byte(targetVersion.ConfigSnapshot), &snapshot); err == nil {
			configs := snapshot["configs"].([]interface{})
			for _, cfg := range configs {
				configMap := cfg.(map[string]interface{})
				key := configMap["key"].(string)

				var existingConfig models.ConfigItem
				if err := db.Where("application_id = ? AND key = ?", targetVersion.ApplicationID, key).First(&existingConfig).Error; err == nil {
					updates := map[string]interface{}{
						"value":      configMap["value"],
						"status":     "published",
						"updated_by": userID,
					}
					if gr, ok := configMap["gray_rule"].(string); ok && gr != "" && gr != "null" {
						grPtr := gr
						updates["gray_rule"] = &grPtr
					}
					db.Model(&existingConfig).Updates(updates)
				}
			}
		}

		createAuditLog(db, userID, "rollback_version", "config_version", newVersion.ID, map[string]interface{}{
			"from_version": targetVersion.Version,
			"new_version":  newVersion.Version,
		})

		c.JSON(http.StatusOK, gin.H{
			"message":       "Rollback successful",
			"rollback_from": targetVersion.Version,
			"new_version":   newVersion.Version,
			"version":       newVersion,
		})
	}
}

func GetAuditLogsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		action := c.Query("action")
		resourceType := c.Query("resource_type")
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

		if page < 1 {
			page = 1
		}
		if pageSize < 1 || pageSize > 100 {
			pageSize = 20
		}

		query := db.Model(&models.AuditLog{})

		if userID != "" {
			query = query.Where("user_id = ?", userID)
		}
		if action != "" {
			query = query.Where("action = ?", action)
		}
		if resourceType != "" {
			query = query.Where("resource_type = ?", resourceType)
		}

		var total int64
		query.Count(&total)

		var logs []models.AuditLog
		offset := (page - 1) * pageSize
		if err := query.Order("created_at DESC").
			Offset(offset).
			Limit(pageSize).
			Find(&logs).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get audit logs"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"total":       total,
			"page":        page,
			"page_size":   pageSize,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
			"data":        logs,
		})
	}
}
