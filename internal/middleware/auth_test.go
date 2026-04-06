package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"pulse/internal/middleware"
)

func init() {
	gin.SetMode(gin.TestMode)
}

const testSecret = "test-secret"

func makeToken(secret string, expiry time.Time) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(expiry),
	})
	signed, _ := token.SignedString([]byte(secret))
	return signed
}

func callAuth(authHeader string) int {
	router := gin.New()
	router.GET("/protected", middleware.Auth(testSecret), func(ctx *gin.Context) {
		ctx.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w.Code
}

func TestAuth_ValidToken(t *testing.T) {
	token := makeToken(testSecret, time.Now().Add(time.Hour))
	if code := callAuth("Bearer " + token); code != http.StatusOK {
		t.Errorf("expected 200, got %d", code)
	}
}

func TestAuth_MissingHeader(t *testing.T) {
	if code := callAuth(""); code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", code)
	}
}

func TestAuth_MissingBearerPrefix(t *testing.T) {
	token := makeToken(testSecret, time.Now().Add(time.Hour))
	if code := callAuth(token); code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", code)
	}
}

func TestAuth_WrongSecret(t *testing.T) {
	token := makeToken("wrong-secret", time.Now().Add(time.Hour))
	if code := callAuth("Bearer " + token); code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", code)
	}
}

func TestAuth_ExpiredToken(t *testing.T) {
	token := makeToken(testSecret, time.Now().Add(-time.Hour))
	if code := callAuth("Bearer " + token); code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", code)
	}
}

func TestAuth_MalformedToken(t *testing.T) {
	if code := callAuth("Bearer not.a.jwt"); code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", code)
	}
}
