package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"hunitara-backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB() *gorm.DB {
	// Build DSN from environment variables
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSLMODE"),
	)

	// Configure logger
	gormLogger := logger.Default.LogMode(logger.Info)
	if os.Getenv("GIN_MODE") == "release" {
		gormLogger = logger.Default.LogMode(logger.Error)
	}

	// Open database connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Connection pool settings
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to get database instance:", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Auto migrate models
	if err := db.AutoMigrate(&models.Unit{}, &models.Resident{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database connected successfully")

	// Seed data if needed
	seedData(db)

	return db
}

func seedData(db *gorm.DB) {
	// Check if units already exist
	var count int64
	db.Model(&models.Unit{}).Count(&count)
	
	if count > 0 {
		log.Println("Database already seeded, skipping seed data")
		return
	}

	log.Println("Seeding database with initial data...")

	areas := []string{"ASN 1", "ASN 2", "ASN 3"}
	towers := []string{"Tower 1", "Tower 2", "Tower 3"}
	
	units := []models.Unit{}

	// Generate 60 units (10 floors x 6 units per floor) for each area-tower combination
	for _, area := range areas {
		for _, tower := range towers {
			for floor := 1; floor <= 10; floor++ {
				for unit := 1; unit <= 6; unit++ {
					unitNumber := fmt.Sprintf("%d%02d", floor, unit)
					unitID := fmt.Sprintf("%s-%s-%s", area, tower, unitNumber)
					
					units = append(units, models.Unit{
						ID:         unitID,
						UnitNumber: unitNumber,
						Area:       area,
						Tower:      tower,
						Status:     "available",
					})
				}
			}
		}
	}

	// Bulk insert
	if err := db.CreateInBatches(units, 100).Error; err != nil {
		log.Printf("Warning: Failed to seed data: %v", err)
	} else {
		log.Printf("Successfully seeded %d units", len(units))
	}
}