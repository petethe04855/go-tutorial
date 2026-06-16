package model

import "time"

// โครงสร้างที่ตรงกับตารางใน Database
type User struct {
	ID          int       `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	Password    string    `json:"-"` // ห้ามพ่นรหัสผ่านกลับไปใน JSON เด็ดขาด
	LineID      string    `json:"line_id,omitempty"`
	AvatarURL   string    `json:"avatar_url,omitempty"`
	DisplayName string    `json:"display_name,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// โครงสร้างสำหรับรับ JSON ตอนผู้ใช้ยิง Login เข้ามา
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Username        string `json:"username"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}
