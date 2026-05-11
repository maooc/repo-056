package main

import (
	"log"
	"os"

	"config-center/database"
	"config-center/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	db := database.InitDB()

	if os.Getenv("RUN_MIGRATIONS") == "true" {
		log.Println("Running database migrations...")
		err := database.RunMigrations(db)
		if err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		log.Println("Migrations completed")
	}

	if os.Getenv("RUN_SEED") == "true" {
		log.Println("Running seed data...")
		err := database.RunSeed(db)
		if err != nil {
			log.Fatalf("Seed failed: %v", err)
		}
		log.Println("Seed completed")
	}

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	routes.SetupRoutes(r, db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
