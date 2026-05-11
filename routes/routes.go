package routes

import (
	"config-center/handlers"
	"config-center/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	api := r.Group("/api/v1")
	{
		api.POST("/login", handlers.LoginHandler(db))

		auth := api.Group("")
		auth.Use(middleware.AuthMiddleware())
		{
			applications := auth.Group("/applications")
			{
				applications.POST("", handlers.CreateApplicationHandler(db))
				applications.GET("", handlers.ListApplicationsHandler(db))
			}

			configs := auth.Group("/applications/:application_id/configs")
			{
				configs.POST("", handlers.CreateConfigDraftHandler(db))
				configs.PUT("/:config_id", handlers.UpdateConfigDraftHandler(db))
				configs.GET("", handlers.ListConfigsHandler(db))
			}

			publish := auth.Group("/applications/:application_id/publish-requests")
			{
				publish.POST("", handlers.CreatePublishRequestHandler(db))
			}

			auth.POST("/publish-requests/:request_id/approve",
				middleware.RequireRole("admin"),
				handlers.ApprovePublishHandler(db))

			versions := auth.Group("/applications/:application_id/versions")
			{
				versions.GET("", handlers.ListVersionsHandler(db))
			}
			auth.POST("/versions/:version_id/rollback", handlers.RollbackVersionHandler(db))

			auth.GET("/configs/:config_id/gray-test", handlers.GrayHitTestHandler(db))

			audit := auth.Group("/audit-logs")
			{
				audit.GET("", middleware.RequireRole("admin"), handlers.GetAuditLogsHandler(db))
			}
		}

		client := api.Group("/client")
		client.Use(middleware.AppKeyAuthMiddleware(db))
		{
			client.GET("/config", handlers.ClientPullConfigHandler(db))
		}
	}
}
