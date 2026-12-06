package core

import (
	"fmt"
	"os"
	"strconv"
	_ "strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUrl              string
	RedisUrl           string
	EmailUser          string
	EmailPassword      string
	EmailHost          string
	EmailPort          string
	GoogleClientId     string
	GoogleClientSecret string
	SecretKey          string
}

const secretKey = "629c7d363ffa1562c4fbe09742653d9ccf149621cb662bf69746a6e6476eff63"

type TokenTime struct {
	AccessTokenTime  int
	RefreshTokenTime int
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
func LoadConfig() *Config {
	_ = godotenv.Load()
	var dbPath string = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "password"),
		getEnv("DB_NAME", "deribit_db"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_SSL", "disable"),
		getEnv("DB_TIMEZONE", "Asia/Tashkent"),
	)
	config := &Config{
		DBUrl:              dbPath,
		RedisUrl:           getEnv("REDIS_URL", "localhost:6379"),
		EmailUser:          getEnv("EMAIL_USER", ""),
		EmailPassword:      getEnv("EMAIL_PASSWORD", ""),
		EmailHost:          getEnv("SMTP_HOST", "smtp.gmail.com"),
		EmailPort:          getEnv("SMTP_PORT", "587"),
		GoogleClientId:     getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		SecretKey:          getEnv("SECRET_KEY", secretKey),
	}
	return config
}

func LoadTokenTime() *TokenTime {
	accessTime, err := strconv.Atoi(getEnv("ACCESS_TOKEN_TIME", "5"))
	if err != nil {
		accessTime = 5
	}

	refreshTime, err := strconv.Atoi(getEnv("REFRESH_TOKEN_TIME", "7"))
	if err != nil {
		refreshTime = 7
	}

	cfg := TokenTime{
		AccessTokenTime:  accessTime,
		RefreshTokenTime: refreshTime,
	}
	return &cfg

}
