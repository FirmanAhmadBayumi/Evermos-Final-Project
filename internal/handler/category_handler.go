package handler

import (
	"mini_project/internal/entity"
	"mini_project/internal/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type KategoriHandler struct {
	kategoriService service.KategoriService
}

func NewKategoriHandler(kategoriService service.KategoriService) *KategoriHandler {
	return &KategoriHandler{kategoriService}
}

func getUserClaims(c *fiber.Ctx) (uint, bool) {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	userID := uint(claims["user_id"].(float64))
	isAdmin := claims["is_admin"].(bool)
	return userID, isAdmin
}

func (h *KategoriHandler) CreateKategori(c *fiber.Ctx) error {
	_, isAdmin := getUserClaims(c)

	var input entity.Category
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	kategori, err := h.kategoriService.CreateKategori(isAdmin, input)
	if err != nil {
		return c.Status(403).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(kategori)
}

func (h *KategoriHandler) GetAllKategori(c *fiber.Ctx) error {
	kategoris, err := h.kategoriService.GetAllKategori()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(kategoris)
}

func (h *KategoriHandler) UpdateKategori(c *fiber.Ctx) error {
	_, isAdmin := getUserClaims(c)
	id, _ := strconv.Atoi(c.Params("id"))

	var input entity.Category
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	kategori, err := h.kategoriService.UpdateKategori(isAdmin, uint(id), input)
	if err != nil {
		return c.Status(403).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(kategori)
}

func (h *KategoriHandler) DeleteKategori(c *fiber.Ctx) error {
	_, isAdmin := getUserClaims(c)
	id, _ := strconv.Atoi(c.Params("id"))

	err := h.kategoriService.DeleteKategori(isAdmin, uint(id))
	if err != nil {
		return c.Status(403).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "kategori deleted"})
}
