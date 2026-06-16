package service

import (
	"database/sql"
	"errors"
	"go-tutorial/internal/model"
	"go-tutorial/internal/repository"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Login(username, password string) (string, error)
	Register(username, email, password, confirmPassword string) error
	GetAllUser() ([]model.User, error)
}

type authService struct {
	repo      repository.UserRepository
	secretKey string
}

func NewAuthService(repo repository.UserRepository, secret string) AuthService {
	return &authService{repo: repo, secretKey: secret}
}

func (s *authService) GetAllUser() ([]model.User, error) {
	return s.repo.GetAllUser()
}

func (s *authService) Login(username, password string) (string, error) {
	// 1. สั่งให้ Repo ไปค้นหาผู้ใช้จาก DB
	user, err := s.repo.FindByUsername(username)
	if err != nil {
		return "", errors.New("ชื่อผู้ใช้หรือรหัสผ่านไม่ถูกต้อง")
	}

	// 2. ใช้ Bcrypt เทียบรหัสผ่านดิบ กับค่า Hash ในตาราง
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("ชื่อผู้ใช้หรือรหัสผ่านไม่ถูกต้อง")
	}

	// 3. รหัสผ่านถูก! สร้างบัตรผ่าน JWT (หมดอายุใน 24 ชั่วโมง)
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 4. เซ็นประทับตราบัตรรูปแบบ String
	return token.SignedString([]byte(s.secretKey))
}

func (s *authService) Register(username, email, password, confirmPassword string) error {

	// 1. ตรวจสอบว่ามีอีเมลนี้อยู่ในระบบหรือยัง (หลีกเลี่ยงการประกาศทับตัวแปร email ที่ส่งเข้ามา)
	_, err := s.repo.FindByEmail(email)
	if err == nil {
		// ถ้าไม่พบ Error (err == nil) แสดงว่าเจอผู้ใช้ที่ใช้อีเมลนี้แล้ว
		return errors.New("อีเมลนี้มีในระบบแล้ว")
	}
	if err != sql.ErrNoRows {
		// หากเป็น Error อื่นๆ จากฐานข้อมูล (เช่น db connection หลุด) ให้ส่งกลับ Error จริง
		return err
	}

	if len(password) < 6 {
		return errors.New("รหัสผ่านต้องมีความยาวอย่างน้อย 6 ตัวอักษร")
	}

	if password != confirmPassword {
		return errors.New("รหัสผ่านไม่ตรงกัน")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("เกิดข้อผิดพลาดในการเข้ารหัสผ่าน")
	}

	newUser := &model.User{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
	}

	log.Println(newUser)

	err = s.repo.CreateUser(newUser)
	if err != nil {
		// ถ้าระบบฐานข้อมูลฟ้อง Error มักจะเกิดจากตั้ง Username ซ้ำ (เพราะเราทำ UNIQUE ไว้ใน SQL)
		return errors.New("ชื่อผู้ใช้งานนี้มีในระบบแล้ว")
	}

	return nil
}
