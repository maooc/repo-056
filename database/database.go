package database

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"config-center/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	return db
}

func RunMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.User{},
		&models.Application{},
		&models.ConfigItem{},
		&models.ConfigVersion{},
		&models.PublishRequest{},
		&models.AuditLog{},
	)
	if err != nil {
		return err
	}

	err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_config_items_application_id ON config_items(application_id);
		CREATE INDEX IF NOT EXISTS idx_config_versions_application_id ON config_versions(application_id);
		CREATE INDEX IF NOT EXISTS idx_publish_requests_application_id ON publish_requests(application_id);
		CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs(user_id);
		CREATE INDEX IF NOT EXISTS idx_config_versions_is_current ON config_versions(is_current);
	`).Error
	if err != nil {
		log.Printf("Warning: Failed to create indexes: %v", err)
	}

	return nil
}

func RunSeed(db *gorm.DB) error {
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		log.Println("Seed data already exists, skipping...")
		return nil
	}

	adminPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	devPassword, _ := bcrypt.GenerateFromPassword([]byte("dev123"), bcrypt.DefaultCost)

	users := []models.User{
		{Username: "admin", Password: string(adminPassword), Role: "admin"},
		{Username: "developer", Password: string(devPassword), Role: "developer"},
	}
	if err := db.Create(&users).Error; err != nil {
		return fmt.Errorf("failed to create users: %v", err)
	}

	app := models.Application{
		Name:    "电商营销系统",
		AppKey:  "ecommerce-marketing-app-key-123456",
		OwnerID: users[0].ID,
	}
	if err := db.Create(&app).Error; err != nil {
		return fmt.Errorf("failed to create application: %v", err)
	}

	configs := []models.ConfigItem{
		{
			ApplicationID: app.ID,
			Key:           "feature.new_user_coupon",
			ValueType:     "boolean",
			Value:         "true",
			Status:        "published",
			Description:   "新用户优惠券开关",
			CreatedBy:     users[0].ID,
			UpdatedBy:     users[0].ID,
		},
		{
			ApplicationID: app.ID,
			Key:           "feature.618_promotion",
			ValueType:     "string",
			Value:         "active",
			Status:        "published",
			Description:   "618大促活动状态",
			CreatedBy:     users[0].ID,
			UpdatedBy:     users[0].ID,
		},
	}
	if err := db.Create(&configs).Error; err != nil {
		return fmt.Errorf("failed to create config items: %v", err)
	}

	snapshot := map[string]interface{}{
		"configs": []map[string]interface{}{
			{
				"key":         configs[0].Key,
				"value_type":  configs[0].ValueType,
				"value":       configs[0].Value,
				"status":      configs[0].Status,
				"description": configs[0].Description,
			},
			{
				"key":         configs[1].Key,
				"value_type":  configs[1].ValueType,
				"value":       configs[1].Value,
				"status":      configs[1].Status,
				"description": configs[1].Description,
			},
		},
	}
	snapshotJSON, _ := json.Marshal(snapshot)

	version := models.ConfigVersion{
		ApplicationID:  app.ID,
		Version:        1,
		ConfigSnapshot: string(snapshotJSON),
		IsCurrent:      true,
		PublishedBy:    users[0].ID,
	}
	if err := db.Create(&version).Error; err != nil {
		return fmt.Errorf("failed to create config version: %v", err)
	}

	details1 := `{"name":"电商营销系统"}`
	details2 := `{"version":1}`
	auditLogs := []models.AuditLog{
		{
			UserID:       users[0].ID,
			Action:       "create_application",
			ResourceType: "application",
			ResourceID:   app.ID,
			Details:      &details1,
			CreatedAt:    time.Now(),
		},
		{
			UserID:       users[0].ID,
			Action:       "publish_config",
			ResourceType: "config_version",
			ResourceID:   version.ID,
			Details:      &details2,
			CreatedAt:    time.Now(),
		},
	}
	if err := db.Create(&auditLogs).Error; err != nil {
		log.Printf("Warning: Failed to create audit logs: %v", err)
	}

	log.Println("Seed data created successfully:")
	log.Println("  - Admin user: admin / admin123")
	log.Println("  - Developer user: developer / dev123")
	log.Println("  - Application: 电商营销系统 (app_key: ecommerce-marketing-app-key-123456")
	log.Println("  - 2 config items published with version 1")

	return nil
}
