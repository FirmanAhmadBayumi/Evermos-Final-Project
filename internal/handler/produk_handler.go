package handler

import (
	"mini_project/internal/entity"
	"mini_project/internal/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type ProdukHandler struct {
	produkService service.ProdukService
}

func NewProdukHandler(produkService service.ProdukService) *ProdukHandler {
	return &ProdukHandler{produkService}
}

func getUserClaimsProduk(c *fiber.Ctx) uint {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	return uint(claims["user_id"].(float64))
}

// Create Produk
func (h *ProdukHandler) CreateProduk(c *fiber.Ctx) error {
	userID := getUserClaimsProduk(c)

	var input entity.Produk
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	produk, err := h.produkService.CreateProduk(userID, input)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(produk)
}

// Get All Produk
func (h *ProdukHandler) GetAllProduk(c *fiber.Ctx) error {
	produks, err := h.produkService.GetAllProduk()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(produks)
}

// Get Produk by ID
func (h *ProdukHandler) GetProdukByID(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	produk, err := h.produkService.GetByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "produk not found"})
	}
	return c.JSON(produk)
}

// Update Produk
func (h *ProdukHandler) UpdateProduk(c *fiber.Ctx) error {
	userID := getUserClaimsProduk(c)
	id, _ := strconv.Atoi(c.Params("id"))

	var input entity.Produk
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	produk, err := h.produkService.UpdateProduk(userID, uint(id), input)
	if err != nil {
		return c.Status(403).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(produk)
}

// Delete Produk
func (h *ProdukHandler) DeleteProduk(c *fiber.Ctx) error {
	userID := getUserClaimsProduk(c)
	id, _ := strconv.Atoi(c.Params("id"))

	err := h.produkService.DeleteProduk(userID, uint(id))
	if err != nil {
		return c.Status(403).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "produk deleted"})
}
