package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var(
	DB *gorm.DB
	AppConfig *Config
)

type Config struct{
	AppPort string
	DBHost string
	DBPort string
	DBUser string
	DBPassword string
	DBName string
	JWTSecret string
	JWTRefreshToken string
	JWTExpire string
}

func LoadEnv(){
	err := godotenv.Load()
	if err!=nil{
		log.Println("File .env not found")
	}

	AppConfig = &Config{
		AppPort: GetEnv("PORT","3030"),
		DBHost: GetEnv("DB_HOST", "localhost"),
		DBPort: GetEnv("DB_PORT","5432"),
		DBUser: GetEnv("DB_USER", "postgres"),
		DBPassword: GetEnv("DB_PASSWORD", "password"),
		DBName: GetEnv("DB_NAME","project_management"),
		JWTSecret: GetEnv("JWT_SECRET", "supersecret"),
		JWTExpire: GetEnv("JWT_EXPIRE", "2h"),
		JWTRefreshToken: GetEnv("REFRESH_TOKEN_EXPIRED","24h"),
	}
}

func GetEnv(key string, fallback string)string{
	value, ok := os.LookupEnv(key)
	if ok{
		return value
	}
	return fallback
}

func ConnectDB(){
	cfg := AppConfig
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err!=nil{
		log.Fatal("Failed to connect to database", err)
	}
	sqlDB, err := db.DB()
	if err!=nil{
		log.Fatal("Failed to get database instance", err)
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = db
}