package handler

import (
	"go-tutorial/internal/model"
	"go-tutorial/internal/service"

	"github.com/gofiber/fiber/v2"
)

type AdminHandler struct {
	service service.AdminService
}

func NewAdminHandler(service service.AdminService) *AdminHandler {
	return &AdminHandler{service: service}
}

func (h *AdminHandler) GetAllAdmin(c *fiber.Ctx) error {
	admin, err := h.service.GetAllAdmin()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(admin)
}

func (h *AdminHandler) GetProfile(c *fiber.Ctx) error {
	var req model.Admin

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "รูปแบบข้อมูลไม่ถูกต้อง"})
	}

	admin, err := h.service.GetProfile(int(req.ID))
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "ชื่อผู้ใช้หรือรหัสผ่านไม่ถูกต้อง"})
	}
	return c.JSON(admin)
}

func (h *AdminHandler) CreateAdmin(c *fiber.Ctx) error {
	var req model.Admin

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "รูปแบบข้อมูลไม่ถูกต้อง"})
	}

	err := h.service.CreateAdmin(&req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "สร้างผู้ดูแลระบบเรียบร้อยแล้ว"})
}

func (h *AdminHandler) UpdateAdmin(c *fiber.Ctx) error {
	var req model.Admin

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "รูปแบบข้อมูลไม่ถูกต้อง"})
	}

	err := h.service.UpdateAdmin(&req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "อัปเดตผู้ดูแลระบบเรียบร้อยแล้ว"})
}

func (h *AdminHandler) DeleteAdmin(c *fiber.Ctx) error {
	var req model.Admin

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "รูปแบบข้อมูลไม่ถูกต้อง"})
	}

	err := h.service.DeleteAdmin(int(req.ID))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "ลบผู้ดูแลระบบเรียบร้อยแล้ว"})
}
