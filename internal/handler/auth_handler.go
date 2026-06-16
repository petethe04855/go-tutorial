package handler

import (
	"go-tutorial/internal/model"
	"go-tutorial/internal/service"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	service service.AuthService
}

func NewAuthHandler(service service.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) GetAllUser(c *fiber.Ctx) error {
	users, err := h.service.GetAllUser()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(users)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req model.LoginRequest

	// แปลง JSON ขาเข้า
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "รูปแบบข้อมูลไม่ถูกต้อง"})
	}

	// โยนงานให้ Service ไปทำต่อ
	token, err := h.service.Login(req.Username, req.Password)

	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "ชื่อผู้ใช้หรือรหัสผ่านไม่ถูกต้อง"})
	}

	// ส่งผลลัพธ์กลับ
	return c.JSON(fiber.Map{
		"status": "success",
		"token":  token,
	})
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest

	// 1. แกะกล่อง JSON
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "รูปแบบข้อมูลไม่ถูกต้อง"})
	}

	// 2. โยนให้ Service จัดการสมัครสมาชิก
	err := h.service.Register(req.Username, req.Email, req.Password, req.ConfirmPassword)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// 3. ตอบกลับเมื่อสำเร็จ
	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "สมัครสมาชิกสำเร็จ สามารถเข้าสู่ระบบได้ทันที",
	})
}
