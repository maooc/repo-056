package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"config-center/middleware"
	"config-center/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CreateApplicationRequest struct {
	Name string `json:"name" binding:"required"`
}

func CreateApplicationHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateApplicationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		userID := middleware.GetCurrentUserID(c)

		app := models.Application{
			Name:    req.Name,
			AppKey:  generateAppKey(),
			OwnerID: userID,
		}

		if err := db.Create(&app).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create application"})
			return
		}

		createAuditLog(db, userID, "create_application", "application", app.ID, map[string]interface{}{
			"name": app.Name,
		})

		c.JSON(http.StatusCreated, app)
	}
}

func ListApplicationsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var apps []models.Application

		query := db.Preload("Owner")

		userRole := middleware.GetCurrentUserRole(c)
		if userRole != "admin" {
			userID := middleware.GetCurrentUserID(c)
			query = query.Where("owner_id = ?", userID)
		}

		if err := query.Order("created_at DESC").Find(&apps).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list applications"})
			return
		}

		c.JSON(http.StatusOK, apps)
	}
}

func generateAppKey() string {
	return "app-" + uuid.New().String()
}

func createAuditLog(db *gorm.DB, userID uint, action string, resourceType string, resourceID uint, details map[string]interface{}) {
	detailsJSON, _ := json.Marshal(details)
	detailsStr := string(detailsJSON)
	log := models.AuditLog{
		UserID:       userID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Details:      &detailsStr,
		CreatedAt:    time.Now(),
	}
	db.Create(&log)
}
