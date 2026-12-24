package config

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Config struct {
	Port             string
	MongoURI         string
	MongoDBName      string
	JWTSecret        string
	RedisHost        string
	RedisPort        int
	RedisPassword    string
	RedisDisabled    bool
	CORSOrigins      []string
	CloudinaryName   string
	CloudinaryKey    string
	CloudinarySecret string
}

var AppConfig *Config
var MongoDB *mongo.Database
var RedisClient *redis.Client
var redisAvailable bool

func Load() *Config {
	_ = godotenv.Load()
	port := getEnv("PORT", "5050")
	redisPort, _ := strconv.Atoi(getEnv("REDIS_PORT", "6379"))
	AppConfig = &Config{
		Port:             port,
		MongoURI:         getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDBName:      getEnv("MONGO_DB", "skillforge_lms"),
		JWTSecret:        getEnv("JWT_SECRET", "local_dev_secret"),
		RedisHost:        getEnv("REDIS_HOST", "localhost"),
		RedisPort:        redisPort,
		RedisPassword:    os.Getenv("REDIS_PASSWORD"),
		RedisDisabled:    getEnv("REDIS_DISABLED", "false") == "true",
		CORSOrigins:      strings.Split(getEnv("CORS_ORIGINS", "http://localhost:3000,http://localhost:3001,http://localhost:5173"), ","),
		CloudinaryName:   os.Getenv("CLOUDINARY_CLOUD_NAME"),
		CloudinaryKey:    os.Getenv("CLOUDINARY_API_KEY"),
		CloudinarySecret: os.Getenv("CLOUDINARY_API_SECRET"),
	}
	return AppConfig
}

func ConnectDB() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(AppConfig.MongoURI))
	if err != nil {
		return err
	}
	if err := client.Ping(ctx, nil); err != nil {
		return err
	}
	MongoDB = client.Database(AppConfig.MongoDBName)
	log.Println("[DB] MongoDB connected")
	return nil
}

func ConnectRedis() error {
	if AppConfig.RedisDisabled {
		log.Println("[Redis] Disabled via env")
		return nil
	}
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     AppConfig.RedisHost + ":" + strconv.Itoa(AppConfig.RedisPort),
		Password: AppConfig.RedisPassword,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := RedisClient.Ping(ctx).Err(); err != nil {
		log.Printf("[Redis] Unavailable: %v", err)
		RedisClient = nil
		return nil
	}
	redisAvailable = true
	log.Println("[Redis] Connected")
	return nil
}

func IsRedisAvailable() bool {
	return redisAvailable && RedisClient != nil
}

func GetCollection(name string) *mongo.Collection {
	return MongoDB.Collection(name)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
