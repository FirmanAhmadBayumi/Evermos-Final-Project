package handler

import (
	"github.com/gofiber/fiber/v2"
	"mini_project/internal/entity"
	"mini_project/internal/service"
	"strconv"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService}
}

func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	user, err := h.userService.GetProfile(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(user)
}

func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var input entity.User
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	updated, err := h.userService.UpdateProfile(uint(id), input)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(updated)
}

func (h *UserHandler) DeleteAccount(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	err := h.userService.DeleteAccount(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "account deleted"})
}