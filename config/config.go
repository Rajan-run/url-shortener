package config

import (
	"log"
	"github.com/go-redis/redis/v8"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"context"
)

var DB *gorm.DB
var RedisClient *redis.Client 

func ConnectPosgres() {
	dsn := "host=localhost user=postgress password=yourpassword dbname=urlshortener port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect PostgresSQL database:", err)
	}

	DB = db
	log.Println("Connected to PostgresSQL database successfully!")
}


func ConnectRedis() {
	rdb := redis.NewClient(&redis.Options{
		Addr:        "localhost:6379",
		Password:    "",
		DB:          0,
	})

	ctx := context.Background()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatal ("Failed to connect to Redis", err)
	}

	RedisClient = rdb
	log.Println("Connected to Redis successfully!")
}



















