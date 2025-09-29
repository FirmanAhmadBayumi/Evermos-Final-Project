package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type WilayahHandler struct{}

func NewWilayahHandler() *WilayahHandler {
	return &WilayahHandler{}
}

// helper untuk fetch API EMSIFA
func fetchJSON(url string) ([]map[string]interface{}, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API EMSIFA error, status: %d", resp.StatusCode)
	}

	var data []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	return data, nil
}

// Get Provinsi
func (h *WilayahHandler) GetProvinsi(c *fiber.Ctx) error {
	url := "https://www.emsifa.com/api-wilayah-indonesia/api/provinces.json"
	data, err := fetchJSON(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(data)
}

// Get Kota by ProvinsiID
func (h *WilayahHandler) GetKota(c *fiber.Ctx) error {
	provID := c.Params("id")
	url := fmt.Sprintf("https://www.emsifa.com/api-wilayah-indonesia/api/regencies/%s.json", provID)

	data, err := fetchJSON(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(data)
}

// Get Kecamatan by KotaID
func (h *WilayahHandler) GetKecamatan(c *fiber.Ctx) error {
	kotaID := c.Params("id")
	url := fmt.Sprintf("https://www.emsifa.com/api-wilayah-indonesia/api/districts/%s.json", kotaID)

	data, err := fetchJSON(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(data)
}

// Get Kelurahan by KecamatanID
func (h *WilayahHandler) GetKelurahan(c *fiber.Ctx) error {
	kecID := c.Params("id")
	url := fmt.Sprintf("https://www.emsifa.com/api-wilayah-indonesia/api/villages/%s.json", kecID)

	data, err := fetchJSON(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(data)
}
