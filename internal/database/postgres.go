package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq" // โหลด Driver ของ PostgreSQL
	"golang.org/x/crypto/bcrypt"
)

// ฟังก์ชันสำหรับเชื่อมต่อฐานข้อมูล
func Connect(dsn string) *sql.DB {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("ล้มเหลวในการเตรียมการเชื่อมต่อฐานข้อมูล: ", err)
	}

	// Ping เพื่อเช็กว่ารหัสผ่านและ Server ถูกต้องจริงๆ
	if err := db.Ping(); err != nil {
		log.Fatal("ไม่สามารถเชื่อมต่อฐานข้อมูลได้ (Ping Failed): ", err)
	}

	log.Println("✅ เชื่อมต่อฐานข้อมูล PostgreSQL สำเร็จ!")
	return db
}

// ฟังก์ชันสำหรับสร้างตารางอัตโนมัติ (Migration)
func Migrate(db *sql.DB) {
	// คำสั่ง SQL สร้างตาราง users
	queryAdmin := `
	CREATE TABLE IF NOT EXISTS admin (
			id SERIAL PRIMARY KEY,
			first_name VARCHAR(50) NOT NULL,
			last_name VARCHAR(50) NOT NULL,
			email VARCHAR(100) UNIQUE NOT NULL,
			password VARCHAR(255),
			role VARCHAR(100) NOT NULL,
			active BOOLEAN DEFAULT TRUE,
			last_login TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`
	_, err := db.Exec(queryAdmin)
	if err != nil {
		log.Fatal("ล้มเหลวในการสร้างตาราง admin: ", err)
	}

	// queryAdmin := `
	// 	DROP TABLE IF EXISTS admins;
	// 	CREATE TABLE IF NOT EXISTS admin (
	// 		id SERIAL PRIMARY KEY,
	// 		first_name VARCHAR(50) NOT NULL,
	// 		last_name VARCHAR(50) NOT NULL,
	// 		email VARCHAR(100) UNIQUE NOT NULL,
	// 		password VARCHAR(255),
	// 		role VARCHAR(100) NOT NULL,
	// 		active BOOLEAN DEFAULT TRUE,
	// 		last_login TIMESTAMP,
	// 		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	// 		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	// 	);
	// `

	// _, err = db.Exec(queryAdmin)
	// if err != nil {
	// 	log.Fatal("ล้มเหลวในการสร้างตาราง admin: ", err)
	// }

	// สร้างรหัสผ่านจำลองที่แฮชแล้วด้วย Bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("ล้มเหลวในการเข้ารหัสผ่านจำลอง: ", err)
	}

	// 1. เพิ่มหรืออัปเดตรหัสผ่านจำลองของ Users
	// insertUserQuery := `
	// INSERT INTO users (username, password, email)
	// VALUES ($1, $2, $3)
	// ON CONFLICT (username) DO UPDATE SET password = $2, email = $3, updated_at = CURRENT_TIMESTAMP;
	// `
	// _, err = db.Exec(insertUserQuery, "admin", string(hashedPassword), "admin@test.com")
	// if err != nil {
	// 	log.Fatal("ล้มเหลวในการเพิ่ม/อัปเดตผู้ใช้จำลองในตาราง users: ", err)
	// }

	// 2. เพิ่มหรืออัปเดตรหัสผ่านจำลองของ Admin
	insertAdminQuery := `
	INSERT INTO admin (first_name, last_name, email, password, role) 
	VALUES ($1, $2, $3, $4, $5) 
	ON CONFLICT (email) DO UPDATE SET first_name = $1, last_name = $2, password = $4, role = $5, updated_at = CURRENT_TIMESTAMP;
	`
	_, err = db.Exec(insertAdminQuery, "admin", "admin", "admin@test.com", string(hashedPassword), "admin")
	if err != nil {
		log.Fatal("ล้มเหลวในการเพิ่ม/อัปเดตผู้ใช้จำลองในตาราง admin: ", err)
	}

	log.Println("✅ ตรวจสอบและสร้างตารางฐานข้อมูลเรียบร้อยแล้ว")
}
