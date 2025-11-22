package main

import (
	"fmt"
	"log"

	"shopping-cart/internal/config"
	"shopping-cart/internal/models"
	"shopping-cart/pkg/utils"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file if present.
	_ = godotenv.Load()

	// Connect to database.
	db, err := config.InitDatabase()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Run schema migrations.
	if err := models.AutoMigrate(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	fmt.Println("Starting database seed...")

	// -----------------------------------------
	// Seed Users
	// -----------------------------------------
	usersToSeed := []struct {
		Username string
		Password string
	}{
		{"testuser", "password123"},
		{"admin", "admin123"},
		{"john", "secret"},
	}

	for _, u := range usersToSeed {
		hashed, err := utils.HashPassword(u.Password)
		if err != nil {
			log.Printf("error hashing password for %s: %v", u.Username, err)
			continue
		}

		user := models.User{
			Username: u.Username,
			Password: hashed,
		}

		result := db.FirstOrCreate(&user, models.User{Username: u.Username})
		if result.Error != nil {
			log.Printf("error creating user %s: %v", u.Username, result.Error)
			continue
		}

		fmt.Printf("User ready: %s (ID: %d)\n", u.Username, user.ID)
	}

	// -----------------------------------------
	// Seed Items
	// -----------------------------------------
	items := []models.Item{
		{Name: "Laptop", Description: "High-performance gaming laptop with RTX 4080", Price: 1299.99},
		{Name: "Wireless Mouse", Description: "Ergonomic wireless mouse with RGB lighting", Price: 49.99},
		{Name: "Mechanical Keyboard", Description: "Cherry MX Blue switches, full RGB", Price: 149.99},
		{Name: "Monitor", Description: "27-inch 4K IPS display, 144Hz refresh rate", Price: 499.99},
		{Name: "USB-C Hub", Description: "7-in-1 USB-C hub with HDMI and SD card reader", Price: 59.99},
		{Name: "Webcam", Description: "1080p webcam with built-in microphone", Price: 79.99},
		{Name: "Headphones", Description: "Noise-cancelling wireless headphones", Price: 299.99},
		{Name: "Mouse Pad", Description: "Extended gaming mouse pad with RGB border", Price: 29.99},
		{Name: "Laptop Stand", Description: "Adjustable aluminum laptop stand", Price: 45.99},
		{Name: "External SSD", Description: "1TB portable SSD, USB 3.2 Gen 2", Price: 129.99},
	}

	for _, item := range items {
		result := db.FirstOrCreate(&item, models.Item{Name: item.Name})
		if result.Error != nil {
			log.Printf("error creating item %s: %v", item.Name, result.Error)
			continue
		}

		fmt.Printf("Item ready: %s (ID: %d) — $%.2f\n", item.Name, item.ID, item.Price)
	}

	// -----------------------------------------
	// Completion Summary
	// -----------------------------------------
	fmt.Println("\nDatabase seeding completed successfully.")
	fmt.Println("You can now log in using any of the test accounts below:\n")
	fmt.Println("  Username: testuser   Password: password123")
	fmt.Println("  Username: admin      Password: admin123")
	fmt.Println("  Username: john       Password: secret")
}
