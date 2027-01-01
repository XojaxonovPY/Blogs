package core

import (
	"fmt"
	"os"
	"path/filepath"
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

type TokenTime struct {
	AccessTokenTime  int
	RefreshTokenTime int
}

type FilePaths struct {
	BlogImages string
}

const secretKey = "629c7d363ffa1562c4fbe09742653d9ccf149621cb662bf69746a6e6476eff63"

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
func LoadConfig() *Config {
	_ = godotenv.Load()
	var dbPath string = fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Localtimeout=%ss&readTimeout=%ss&writeTimeout=%ss",
		getEnv("DB_USER", "root"),
		getEnv("DB_PASSWORD", "password"),
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "3306"),
		getEnv("DB_NAME", "blog_db"),
		getEnv("DB_TIME", "5"),
		getEnv("DB_TIME", "5"),
		getEnv("DB_TIME", "5"),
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

	cfg := &TokenTime{
		AccessTokenTime:  accessTime,
		RefreshTokenTime: refreshTime,
	}
	return cfg

}

func LoadFilePaths() (*FilePaths, error) {
	blogUploadDir := filepath.Join("media", "blog")
	if err := os.MkdirAll(blogUploadDir, 0o755); err != nil {
		return nil, err
	}
	return &FilePaths{BlogImages: blogUploadDir}, nil
}
