package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port      string
	JWTSecret string
	DB_DSN    string
}

func LoadConfig() *Config {
	// สั่งให้อ่านไฟล์ .env
	err := godotenv.Load()
	if err != nil {
		log.Println("แจ้งเตือน: ไม่พบไฟล์ .env (ระบบอาจจะใช้ค่าจาก Server แทน)")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "my-super-secret-key"
	}

	dbDSN := os.Getenv("DB_DSN")

	return &Config{
		Port:      port,
		JWTSecret: jwtSecret,
		DB_DSN:    dbDSN,
	}
}
