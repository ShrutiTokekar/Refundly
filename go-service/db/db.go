package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

var DB *sql.DB
var Redis *redis.Client

func Init() error {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		return err
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(10)

	return DB.Ping()
}

func InitRedis() error {
	Redis = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT")),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	_, err := Redis.Ping(context.Background()).Result()
	return err
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}

func Migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id          SERIAL PRIMARY KEY,
		email       TEXT UNIQUE NOT NULL,
		account_age INT NOT NULL DEFAULT 0,
		created_at  TIMESTAMPTZ DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS purchases (
		id          SERIAL PRIMARY KEY,
		user_id     INT REFERENCES users(id),
		item_name   TEXT NOT NULL,
		amount      NUMERIC(10,2) NOT NULL,
		purchased_at TIMESTAMPTZ DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS return_requests (
		id          SERIAL PRIMARY KEY,
		user_id     INT REFERENCES users(id),
		purchase_id INT REFERENCES purchases(id),
		reason      TEXT,
		fraud_score INT DEFAULT 0,
		decision    TEXT DEFAULT 'pending',
		requested_at TIMESTAMPTZ DEFAULT NOW(),
		resolved_at TIMESTAMPTZ
	);

	CREATE INDEX IF NOT EXISTS idx_return_requests_user_id ON return_requests(user_id);
	CREATE INDEX IF NOT EXISTS idx_return_requests_decision ON return_requests(decision);
	CREATE INDEX IF NOT EXISTS idx_purchases_user_id ON purchases(user_id);
	`
	_, err := DB.Exec(schema)
	return err
}
