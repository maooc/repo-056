package handlers

import (
	"encoding/json"
	"net/http"

	"config-center/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ClientPullConfigHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		appID, exists := c.Get("application_id")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Application not found in context"})
			return
		}

		var version models.ConfigVersion
		if err := db.Where("application_id = ? AND is_current = ?", appID, true).
			First(&version).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "No published config found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		userID := c.Query("user_id")

		var snapshot map[string]interface{}
		if err := json.Unmarshal([]byte(version.ConfigSnapshot), &snapshot); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse config snapshot"})
			return
		}

		configs := snapshot["configs"].([]interface{})
		effectiveConfigs := make([]map[string]interface{}, 0)

		for _, cfg := range configs {
			configMap := cfg.(map[string]interface{})

			grayRuleStr, hasGrayRule := configMap["gray_rule"].(string)
			if hasGrayRule && grayRuleStr != "" && grayRuleStr != "null" {
				var grayRule map[string]interface{}
				if err := json.Unmarshal([]byte(grayRuleStr), &grayRule); err == nil {
					if userID != "" {
						whiteList, ok := grayRule["user_id_whitelist"].([]interface{})
						if ok {
							isInWhitelist := false
							for _, id := range whiteList {
								if idStr, ok := id.(string); ok && idStr == userID {
									isInWhitelist = true
									break
								}
								if floatID, ok := id.(float64); ok && int(floatID) == int(parseUserID(userID)) {
									isInWhitelist = true
									break
								}
							}

							if !isInWhitelist {
								continue
							}
						}
					} else {
						continue
					}
				}
			}

			effectiveConfigs = append(effectiveConfigs, map[string]interface{}{
				"key":        configMap["key"],
				"value_type": configMap["value_type"],
				"value":      configMap["value"],
			})
		}

		c.JSON(http.StatusOK, gin.H{
			"version":    version.Version,
			"configs":    effectiveConfigs,
			"created_at": version.CreatedAt,
		})
	}
}

func GrayHitTestHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		configID := c.Param("config_id")
		userID := c.Query("user_id")

		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id query parameter is required"})
			return
		}

		var config models.ConfigItem
		if err := db.First(&config, configID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "Config item not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		if config.GrayRule == nil || *config.GrayRule == "null" {
			c.JSON(http.StatusOK, gin.H{
				"hit":       true,
				"message":   "No gray rule configured, config is effective for all users",
				"gray_rule": nil,
				"user_id":   userID,
			})
			return
		}

		var grayRule map[string]interface{}
		if err := json.Unmarshal([]byte(*config.GrayRule), &grayRule); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse gray rule"})
			return
		}

		whiteList, hasWhiteList := grayRule["user_id_whitelist"].([]interface{})
		if !hasWhiteList {
			c.JSON(http.StatusOK, gin.H{
				"hit":       true,
				"message":   "No user_id_whitelist in gray rule, config is effective",
				"gray_rule": grayRule,
				"user_id":   userID,
			})
			return
		}

		isInWhitelist := false
		for _, id := range whiteList {
			if idStr, ok := id.(string); ok && idStr == userID {
				isInWhitelist = true
				break
			}
			if floatID, ok := id.(float64); ok && int(floatID) == int(parseUserID(userID)) {
				isInWhitelist = true
				break
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"hit": isInWhitelist,
			"message": func() string {
				if isInWhitelist {
					return "User is in whitelist, config is effective"
				}
				return "User is not in whitelist, config is not effective"
			}(),
			"gray_rule": grayRule,
			"user_id":   userID,
		})
	}
}

func parseUserID(userID string) int64 {
	var id int64
	for _, c := range userID {
		if c >= '0' && c <= '9' {
			id = id*10 + int64(c-'0')
		}
	}
	return id
}
