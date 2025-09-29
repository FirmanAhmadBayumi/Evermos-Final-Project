package handler

import (
	"mini_project/internal/entity"
	"mini_project/internal/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type TransaksiHandler struct {
	transaksiService service.TransaksiService
}

func NewTransaksiHandler(transaksiService service.TransaksiService) *TransaksiHandler {
	return &TransaksiHandler{transaksiService}
}

func getUserClaimsTransaksi(c *fiber.Ctx) uint {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	return uint(claims["user_id"].(float64))
}

// Create Transaksi
func (h *TransaksiHandler) CreateTransaksi(c *fiber.Ctx) error {
	userID := getUserClaimsTransaksi(c)

	var input struct {
		AlamatID    uint              `json:"alamat_id"`
		MethodBayar string            `json:"method_bayar"`
		Items       []entity.DetailTrx `json:"items"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	trx, err := h.transaksiService.CreateTransaksi(userID, input.AlamatID, input.MethodBayar, input.Items)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(trx)
}

// Get All Transaksi by User
func (h *TransaksiHandler) GetTransaksiByUser(c *fiber.Ctx) error {
	userID := getUserClaimsTransaksi(c)
	trxs, err := h.transaksiService.GetTransaksiByUser(userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(trxs)
}

// Get Detail Transaksi
func (h *TransaksiHandler) GetDetailTransaksi(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	trx, err := h.transaksiService.GetDetailTransaksi(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "transaksi not found"})
	}
	return c.JSON(trx)
}
