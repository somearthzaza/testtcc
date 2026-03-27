package handlers

import (
	"backend/models"
	"backend/services"
	"errors"

	"github.com/gofiber/fiber/v3"
)

type AuthHandler interface {
	Login(c fiber.Ctx) error
	Register(c fiber.Ctx) error
	Me(c fiber.Ctx) error
}

type authHandler struct {
	service services.AuthServices
}

func NewAuthHandler(service services.AuthServices) AuthHandler {
	return &authHandler{service: service}
}

func (h *authHandler) Login(c fiber.Ctx) error {
	var loginReq models.LoginRequest
	if err := c.Bind().Body(&loginReq); err != nil {
		return err
	}
	if loginReq.UserName == "" || loginReq.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"code":  400,
			"error": "Username and password are required",
		})
	}
	loginRes, err := h.service.Login(loginReq)
	if err != nil {
		if errors.Is(err, services.ErrorNotFound) {
			return c.Status(404).JSON(fiber.Map{
				"code":  404,
				"error": "User not found",
			})
		}
		if errors.Is(err, services.ErrorInvalidCredential) {
			return c.Status(401).JSON(fiber.Map{
				"code":  401,
				"error": "Invalid credentials",
			})
		}
		return c.Status(500).JSON(fiber.Map{
			"code":  500,
			"error": "Internal server error",
		})
	}
	cookie := fiber.Cookie{
		Name:     "jwt",
		Value:    loginRes.AccessToken,
		HTTPOnly: true,
		SameSite: "Strict",
		MaxAge:   60 * 60 * 24,
	}
	c.Cookie(&cookie)

	return c.Status(200).JSON(fiber.Map{
		"code": 200, "data": loginReq.UserName,
	})
}

func (h *authHandler) Register(c fiber.Ctx) error {
	var registerReq models.RegisterRequest
	if err := c.Bind().Body(&registerReq); err != nil {
		return err
	}
	if registerReq.UserName == "" || registerReq.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"code":  400,
			"error": "Username and password are required",
		})
	}

	err := h.service.Register(models.User{
		UserName: registerReq.UserName,
		Password: registerReq.Password,
	})
	if err != nil {
		if errors.Is(err, services.ErrorUserExists) {
			return c.Status(409).JSON(fiber.Map{
				"code": 409,
				"msg":  "user already exists",
			})
		}
		return c.Status(500).JSON(fiber.Map{
			"code": 500,
			"msg":  "Internal Server Error",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"code": 200,
		"msg":  "success",
	})
}

func (h *authHandler) Me(c fiber.Ctx) error {
	userID, ok := c.Locals("userId").(float64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	user, err := h.service.GetUserByID(int(userID))
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"code": 200, "data": user.UserName,
	})
}
