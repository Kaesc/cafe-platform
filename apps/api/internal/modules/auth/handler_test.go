package auth

import (
    "context"
    "io"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "time"

    "github.com/gofiber/fiber/v3"
)

type fakeLoginService struct {
    result LoginResult
    err    error
}

func (f fakeLoginService) Login(
    ctx context.Context,
    input LoginInput,
) (LoginResult, error) {
    return f.result, f.err
}

func TestLoginHandler(t *testing.T) {
    service := fakeLoginService{
        result: LoginResult{
            Profile: StaffProfile{
                Email:       "admin@example.test",
                DisplayName: "Cafe Admin",
            },
            Token:     "fake-test-session-token",
            ExpiresAt: time.Now().Add(time.Hour),
        },
    }

    app := fiber.New()

    handler := NewHandler(service, true)

    RegisterRoutes(
        app.Group("/api/v1"),
        handler,
    )

    request := httptest.NewRequest(
        http.MethodPost,
        "/api/v1/auth/login",
        strings.NewReader(`{
            "email": "admin@example.test",
            "password": "example-test-password"
        }`),
    )

    request.Header.Set(
        "Content-Type",
        "application/json",
    )

    response, err := app.Test(request)
    if err != nil {
        t.Fatal(err)
    }

    defer response.Body.Close()

    if response.StatusCode != http.StatusOK {
        t.Fatalf(
            "expected status 200, got %d",
            response.StatusCode,
        )
    }

    cookies := response.Cookies()

    if len(cookies) != 1 {
        t.Fatal("expected one session cookie")
    }

    cookie := cookies[0]

    if cookie.Name != sessionCookieName {
        t.Fatal("unexpected cookie name")
    }

    if !cookie.HttpOnly || !cookie.Secure {
        t.Fatal("cookie security attributes missing")
    }

    body, err := io.ReadAll(response.Body)

    if err != nil {
        t.Fatal(err)
    }

    if strings.Contains(
        string(body),
        service.result.Token,
    ) {
        t.Fatal("session token exposed in JSON response")
    }
}