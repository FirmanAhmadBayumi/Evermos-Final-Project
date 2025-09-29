package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"mini_project/internal/entity"
	"mini_project/internal/service"
)

type TokoHandler struct {
	tokoService service.TokoService
}

func NewTokoHandler(tokoService service.TokoService) *TokoHandler {
	return &TokoHandler{tokoService}
}

func (h *TokoHandler) CreateToko(c *fiber.Ctx) error {
	var input entity.Toko
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	toko, err := h.tokoService.CreateToko(input)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(toko)
}

func (h *TokoHandler) GetAllTokos(c *fiber.Ctx) error {
	tokos, err := h.tokoService.GetAllTokos()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(tokos)
}

func (h *TokoHandler) GetToko(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	toko, err := h.tokoService.GetTokoByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(toko)
}

func (h *TokoHandler) UpdateToko(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var input entity.Toko
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	toko, err := h.tokoService.UpdateToko(uint(id), input)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(toko)
}

func (h *TokoHandler) DeleteToko(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	if err := h.tokoService.DeleteToko(uint(id)); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "toko deleted"})
}