package handler

import (
	"go-tutorial/internal/model"
	"go-tutorial/internal/service"

	"github.com/gofiber/fiber/v2"
)

type CouponHandler struct {
	service service.CouponService
}

func NewCouponHandler(service service.CouponService) *CouponHandler {
	return &CouponHandler{service: service}
}

func (h *CouponHandler) GetAllCoupon(c *fiber.Ctx) error {
	coupon, err := h.service.GetAllCoupon()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(coupon)
}

func (h *CouponHandler) CreateCoupon(c *fiber.Ctx) error {
	var coupon model.Coupon
	if err := c.BodyParser(&coupon); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	err := h.service.CreateCoupon(&coupon)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(fiber.Map{
		"message": "คูปองถูกสร้างเรียบร้อยแล้ว",
	})
}

func (h *CouponHandler) GetCouponByID(c *fiber.Ctx) error {
	id := c.Params("id")
	coupon, err := h.service.GetCouponByID(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(coupon)
}

func (h *CouponHandler) UpdateCoupon(c *fiber.Ctx) error {
	var coupon model.Coupon
	if err := c.BodyParser(&coupon); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	err := h.service.UpdateCoupon(&coupon)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(fiber.Map{
		"message": "คูปองถูกอัปเดตเรียบร้อยแล้ว",
	})
}

func (h *CouponHandler) DeleteCoupon(c *fiber.Ctx) error {
	id := c.Params("id")
	err := h.service.DeleteCoupon(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(fiber.Map{
		"message": "คูปองถูกลบเรียบร้อยแล้ว",
	})
}
