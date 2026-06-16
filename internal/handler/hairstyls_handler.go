package handler

import (
	"go-tutorial/internal/service"

	"github.com/gofiber/fiber/v2"
)

type HairstylsHandler struct {
	service service.HairstylsService
}

func NewHairstylsHandler(service service.HairstylsService) *HairstylsHandler {
	return &HairstylsHandler{service: service}
}

func (h *HairstylsHandler) GetAllHairStyls(c *fiber.Ctx) error {
	hairstyls, err := h.service.GetAllHairStyls()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(hairstyls)
}
