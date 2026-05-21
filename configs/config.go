package configs

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	FromEmail    string
	FromName     string

	MinIOEndpoint          string
	MinIOAccessKey         string
	MinIOSecretKey         string
	MinIOUseSSL            bool
	MinIOBucketAttachments string
	MinIOBucketTemplates   string

	HTTPPort string
}

var AppConfig *Config

func LoadConfig() error {
	if err := godotenv.Load(); err != nil {
		log.Print("env не найден")
	}

	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	useSSL, _ := strconv.ParseBool(getEnv("MINIO_USE_SSL", "false"))
	AppConfig = &Config{
		SMTPHost:     getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:     smtpPort,
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		FromEmail:    getEnv("FROM_EMAIL", ""),
		FromName:     getEnv("FROM_NAME", "Email Service"),

		MinIOEndpoint:          getEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinIOAccessKey:         getEnv("MINIO_ACCESS_KEY", "minioadmin"),
		MinIOSecretKey:         getEnv("MINIO_SECRET_KEY", "minioadmin"),
		MinIOUseSSL:            useSSL,
		MinIOBucketAttachments: getEnv("MINIO_BUCKET_ATTACHMENTS", "email-attachments"),
		MinIOBucketTemplates:   getEnv("MINIO_BUCKET_TEMPLATES", "email-templates"),

		HTTPPort: getEnv("HTTP_PORT", "8080"),
	}
	return validateConfig()

}
func validateConfig() error {
	if AppConfig.SMTPUser == "" {
		log.Fatal("no user")
	}
	if AppConfig.SMTPPassword == "" {
		log.Fatal("no password was found")
	}
	return nil

}
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue

}
