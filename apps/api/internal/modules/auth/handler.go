package auth

import (
    "context"
    "errors"
    "log"
    "mime"
    "time"

    "github.com/gofiber/fiber/v3"
)

const sessionCookieName = "cafe_staff_session"

type LoginService interface {
    Login(
        ctx context.Context,
        input LoginInput,
    ) (LoginResult, error)
}

type Handler struct {
    service      LoginService
    secureCookie bool
}

func NewHandler(
    service LoginService,
    secureCookie bool,
) *Handler {
    return &Handler{
        service:      service,
        secureCookie: secureCookie,
    }
}

func (h *Handler) Login(c fiber.Ctx) error {
    c.Set("Cache-Control", "no-store")

    mediaType, _, err := mime.ParseMediaType(
        c.Get("Content-Type"),
    )

    if err != nil || mediaType != "application/json" {
        return c.Status(
            fiber.StatusUnsupportedMediaType,
        ).JSON(fiber.Map{
            "message": "Content-Type must be application/json",
        })
    }

    if len(c.Body()) > 8192 {
        return c.Status(
            fiber.StatusRequestEntityTooLarge,
        ).JSON(fiber.Map{
            "message": "Request body is too large",
        })
    }

    var request LoginRequest

    if err := c.Bind().JSON(&request); err != nil {
        return c.Status(
            fiber.StatusBadRequest,
        ).JSON(fiber.Map{
            "message": "Invalid request body",
        })
    }

    ctx, cancel := context.WithTimeout(
        c.Context(),
        5*time.Second,
    )

    defer cancel()

    result, err := h.service.Login(
        ctx,
        LoginInput{
            Email:    request.Email,
            Password: request.Password,
        },
    )

    if errors.Is(err, ErrInvalidCredentials) {
        return c.Status(
            fiber.StatusUnauthorized,
        ).JSON(fiber.Map{
            "message": "Invalid email or password",
        })
    }

    if err != nil {
        log.Printf("authentication service failed: %v", err)

        return c.Status(
            fiber.StatusInternalServerError,
        ).JSON(fiber.Map{
            "message": "Internal server error",
        })
    }

    c.Cookie(&fiber.Cookie{
        Name:     sessionCookieName,
        Value:    result.Token,
        Path:     "/",
        Expires:  result.ExpiresAt,
        HTTPOnly: true,
        Secure:   h.secureCookie,
        SameSite: "Lax",
    })

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message":    "Login successful",
        "data":       result.Profile,
        "expires_at": result.ExpiresAt,
    })
}