package main

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var db *sql.DB

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment")
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping: %v", err)
	}

	fmt.Println("🌱 Seeding Refundly database...")

	seedUsers()
	seedPurchases()
	seedReturnRequests()

	fmt.Println("✅ Done! Database seeded successfully.")
	fmt.Println("")
	fmt.Println("Test these users:")
	fmt.Println("  ID 1 — Normal customer (low fraud risk)")
	fmt.Println("  ID 2 — Frequent returner (medium fraud risk)")
	fmt.Println("  ID 3 — Fraudster (high fraud risk)")
	fmt.Println("  ID 4 — New account abuser (high fraud risk)")
	fmt.Println("  ID 5 — Occasional returner (low fraud risk)")
}

func seedUsers() {
	users := []struct {
		email      string
		accountAge int
	}{
		{"normal.customer@example.com", 365},   // ID 1 — normal
		{"frequent.returner@example.com", 200}, // ID 2 — medium risk
		{"fraud.suspect@example.com", 180},     // ID 3 — high risk
		{"new.abuser@example.com", 14},         // ID 4 — new account
		{"occasional@example.com", 500},        // ID 5 — occasional
	}

	for _, u := range users {
		_, err := db.Exec(`
			INSERT INTO users (email, account_age)
			VALUES ($1, $2)
			ON CONFLICT (email) DO NOTHING
		`, u.email, u.accountAge)
		if err != nil {
			log.Printf("Error seeding user %s: %v", u.email, err)
		}
	}
	fmt.Println("  ✓ Users seeded")
}

func seedPurchases() {
	items := []string{
		"Nike Air Max", "Apple AirPods", "Samsung TV", "Levi Jeans",
		"Sony Headphones", "iPad Pro", "North Face Jacket", "Canon Camera",
		"Gaming Chair", "Standing Desk",
	}

	// User 1 — normal customer, 10 purchases, 1 return
	seedPurchasesForUser(1, 10, items, 50, 300)

	// User 2 — frequent returner, 8 purchases
	seedPurchasesForUser(2, 8, items, 100, 400)

	// User 3 — fraudster, 6 purchases, all expensive
	seedPurchasesForUser(3, 6, items, 400, 800)

	// User 4 — new account abuser, 3 purchases
	seedPurchasesForUser(4, 3, items, 200, 600)

	// User 5 — occasional, 12 purchases
	seedPurchasesForUser(5, 12, items, 30, 200)

	fmt.Println("  ✓ Purchases seeded")
}

func seedPurchasesForUser(userID, count int, items []string, minAmount, maxAmount float64) {
	for i := 0; i < count; i++ {
		item := items[rand.Intn(len(items))]
		amount := minAmount + rand.Float64()*(maxAmount-minAmount)
		daysAgo := rand.Intn(60) + 1
		purchasedAt := time.Now().AddDate(0, 0, -daysAgo)

		_, err := db.Exec(`
			INSERT INTO purchases (user_id, item_name, amount, purchased_at)
			VALUES ($1, $2, $3, $4)
		`, userID, item, fmt.Sprintf("%.2f", amount), purchasedAt)
		if err != nil {
			log.Printf("Error seeding purchase: %v", err)
		}
	}
}

func seedReturnRequests() {
	reasons := []string{
		"Item arrived damaged",
		"Wrong size",
		"Not as described",
		"Changed my mind",
		"Found better price elsewhere",
		"Item stopped working",
	}

	// User 1 — 1 legitimate return, low score expected
	insertReturn(1, 1, reasons[0], 12, "approved")

	// User 2 — 5 returns in last 30 days, medium/high score
	for i := 2; i <= 5; i++ {
		insertReturn(2, i, reasons[rand.Intn(len(reasons))], rand.Intn(30)+45, "flagged")
	}
	insertReturn(2, 6, reasons[4], 38, "flagged")

	// User 3 — 5 returns, all flagged/rejected, prior history
	for i := 7; i <= 11; i++ {
		insertReturn(3, i, reasons[rand.Intn(len(reasons))], rand.Intn(20)+75, "rejected")
	}

	// User 4 — new account with 2 quick returns
	insertReturn(4, 12, reasons[3], 65, "flagged")
	insertReturn(4, 13, reasons[2], 72, "flagged")

	// User 5 — 2 normal returns
	insertReturn(5, 14, reasons[0], 15, "approved")
	insertReturn(5, 15, reasons[5], 20, "approved")

	fmt.Println("  ✓ Return requests seeded")
}

func insertReturn(userID, purchaseID int, reason string, fraudScore int, decision string) {
	daysAgo := rand.Intn(25) + 1
	requestedAt := time.Now().AddDate(0, 0, -daysAgo)

	_, err := db.Exec(`
		INSERT INTO return_requests (user_id, purchase_id, reason, fraud_score, decision, requested_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, userID, purchaseID, reason, fraudScore, decision, requestedAt)
	if err != nil {
		log.Printf("Error seeding return request: %v", err)
	}
}
