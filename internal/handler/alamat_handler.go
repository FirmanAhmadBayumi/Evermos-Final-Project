package handler

import (
	"mini_project/internal/entity"
	"mini_project/internal/service"
	"strconv"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

type AlamatHandler struct {
	alamatService service.AlamatService
}

func NewAlamatHandler(alamatService service.AlamatService) *AlamatHandler {
	return &AlamatHandler{alamatService}
}

// Create
func (h *AlamatHandler) Create(c *fiber.Ctx) error {
	var input entity.Alamat
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	// sementara ambil user_id dari body, nanti diganti dari JWT
	userID, _ := strconv.Atoi(c.Query("user_id"))
	fmt.Printf("DEBUG: UserID dari request = %d\n", input.UserID)

	alamat, err := h.alamatService.Create(uint(userID), input)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(alamat)
}

// List alamat user
func (h *AlamatHandler) List(c *fiber.Ctx) error {
	userID, _ := strconv.Atoi(c.Query("user_id"))

	page, _ := strconv.Atoi(c.Query("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	if pageSize < 1 {
		pageSize = 10
	}

	data, total, err := h.alamatService.GetByUser(uint(userID), page, pageSize)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":  data,
		"total": total,
		"page":  page,
	})
}

// Update
func (h *AlamatHandler) Update(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	userID, _ := strconv.Atoi(c.Query("user_id"))

	var input entity.Alamat
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	alamat, err := h.alamatService.Update(uint(userID), uint(id), input)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(alamat)
}

// Delete
func (h *AlamatHandler) Delete(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	userID, _ := strconv.Atoi(c.Query("user_id"))

	err := h.alamatService.Delete(uint(userID), uint(id))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "alamat deleted"})
}
	