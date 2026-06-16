package main

import (
	"database/sql"
	"go-tutorial/internal/database"
	"go-tutorial/internal/handler"
	"go-tutorial/internal/repository"
	"go-tutorial/internal/service"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {

	// 1. โหลดไฟล์ .env
	// 1. โหลดการตั้งค่าจากไฟล์ .env
	godotenv.Load()
	dbDsn := os.Getenv("DB_DSN")
	jwtSecret := os.Getenv("JWT_SECRET")

	// 2. เชื่อมต่อ PostgreSQL
	db, err := sql.Open("postgres", dbDsn)
	if err != nil {
		log.Fatal("DB Error:", err)
	}
	defer db.Close()

	// รันการสร้างตาราง (Migration) อัตโนมัติ
	database.Migrate(db)

	// 3. จ่ายงานให้แต่ละเลเยอร์ (Dependency Injection)
	userRepo := repository.NewPostgresUserRepository(db)
	authService := service.NewAuthService(userRepo, jwtSecret)
	authHandler := handler.NewAuthHandler(authService)

	app := fiber.New()

	api := app.Group("/api")

	api.Post("/login", authHandler.Login)
	api.Post("/register", authHandler.Register)
	api.Get("/get-all", authHandler.GetAllUser)

	// 3. ใช้ค่า Port จาก .env มาตั้งค่าเซิร์ฟเวอร์
	log.Println("🚀 เซิร์ฟเวอร์รันที่ http://localhost:" + os.Getenv("PORT"))
	app.Listen(":" + os.Getenv("PORT"))
}
