package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/your-org/go-boilerplate/internal/config"
)

const secret = "test-secret"

func signed(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func adminEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{Security: config.SecurityConfig{JWTSecret: secret}}
	r := gin.New()
	r.GET("/admin", NewAuthMiddleware(cfg).Handle(), RequireType("system_admin"), func(c *gin.Context) {
		c.String(http.StatusOK, c.GetString("user_id"))
	})
	return r
}

func call(r http.Handler, tok string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRequireType(t *testing.T) {
	r := adminEngine()
	exp := jwt.NewNumericDate(time.Now().Add(time.Hour))

	admin := signed(t, jwt.MapClaims{"user_id": "u1", "user_type": "system_admin", "exp": exp})
	if w := call(r, admin); w.Code != http.StatusOK || w.Body.String() != "u1" {
		t.Fatalf("system admin: %d %s", w.Code, w.Body.String())
	}

	user := signed(t, jwt.MapClaims{"user_id": "u2", "user_type": "user", "exp": exp})
	if w := call(r, user); w.Code != http.StatusForbidden {
		t.Fatalf("plain user: %d", w.Code)
	}

	// tokens issued before user_type existed carry no type: refused
	old := signed(t, jwt.MapClaims{"user_id": "u3", "exp": exp})
	if w := call(r, old); w.Code != http.StatusForbidden {
		t.Fatalf("token without type: %d", w.Code)
	}

	if w := call(r, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("no token: %d", w.Code)
	}

	forged, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": "u4", "user_type": "system_admin", "exp": exp}).SignedString([]byte("other-secret"))
	if w := call(r, forged); w.Code != http.StatusUnauthorized {
		t.Fatalf("forged token: %d", w.Code)
	}
}
