package repository

import (
	"database/sql"
	"go-tutorial/internal/model"
)

// สัญญากลาง (บอกว่าระบบเราต้องค้นหาผู้ใช้ได้)
type UserRepository interface {
	GetAllUser() ([]model.User, error)
	FindByUsername(username string) (*model.User, error)
	FindByEmail(email string) (*model.User, error)
	FindByLineID(lineID string) (*model.User, error)
	CreateUser(user *model.User) error
}

// ตัวทำงานจริงของ PostgreSQL
type postgresUserRepo struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &postgresUserRepo{db: db}
}

// ดึงข้อมูลทั้งหมด
func (r *postgresUserRepo) GetAllUser() ([]model.User, error) {
	query := `SELECT id, username, email, COALESCE(password, ''), COALESCE(line_id, ''), COALESCE(avatar_url, ''), COALESCE(display_name, ''), created_at, updated_at FROM users`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var user model.User
		err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Email,
			&user.Password,
			&user.LineID,
			&user.AvatarURL,
			&user.DisplayName,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	// เช็ก error หลังวนลูป rows เสร็จสิ้น
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// โค้ด SQL ค้นหาผู้ใช้จาก Username
func (r *postgresUserRepo) FindByUsername(username string) (*model.User, error) {
	var user model.User
	query := `SELECT id, username, email, COALESCE(password, ''), COALESCE(line_id, ''), COALESCE(avatar_url, ''), COALESCE(display_name, ''), created_at, updated_at FROM users WHERE username = $1`

	err := r.db.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.LineID,
		&user.AvatarURL,
		&user.DisplayName,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepo) FindByEmail(email string) (*model.User, error) {
	var user model.User
	query := `SELECT email FROM users WHERE email = $1`

	err := r.db.QueryRow(query, email).Scan(&user.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepo) FindByLineID(lineID string) (*model.User, error) {
	var user model.User
	query := `SELECT id, username, email, COALESCE(password, ''), COALESCE(line_id, ''), COALESCE(avatar_url, ''), COALESCE(display_name, ''), created_at, updated_at FROM users WHERE line_id = $1`

	err := r.db.QueryRow(query, lineID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.LineID,
		&user.AvatarURL,
		&user.DisplayName,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepo) CreateUser(user *model.User) error {
	// ใช้ NULLIF เพื่อเปลี่ยนค่าว่าง "" ให้เป็น NULL ในฐานข้อมูล ป้องกันปัญหา Unique Key ของ line_id ชนกันสำหรับคนไม่มี LINE
	query := `INSERT INTO users (username, email, password, line_id, avatar_url, display_name) 
	          VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, '')) 
	          RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(query, user.Username, user.Email, user.Password, user.LineID, user.AvatarURL, user.DisplayName).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}
