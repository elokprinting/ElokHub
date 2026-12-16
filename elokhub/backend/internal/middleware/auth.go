package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"elokhub/backend/internal/models"

	"github.com/gofiber/fiber/v2"
)

type jwtClaims struct {
	Role string `json:"role"`
	Exp  int64  `json:"exp"`
}

func VerifyPasscode(input, expected string) bool {
	if len(input) == 0 || len(expected) == 0 {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(input), []byte(expected)) == 1
}

func IssueAdminJWT(secret string, ttl time.Duration) (string, error) {
	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims := jwtClaims{
		Role: "committee_admin",
		Exp:  time.Now().Add(ttl).Unix(),
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	unsigned := hdr + "." + payload

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return unsigned + "." + sig, nil
}

func ValidateAdminJWT(tokenStr, secret string) bool {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return false
	}
	unsigned := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	expectedSig := mac.Sum(nil)

	gotSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	if subtle.ConstantTimeCompare(gotSig, expectedSig) != 1 {
		return false
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	var claims jwtClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return false
	}
	if claims.Role != "committee_admin" || time.Now().Unix() > claims.Exp {
		return false
	}
	return true
}

func ExtractAdminToken(c *fiber.Ctx) string {
	token := c.Cookies("elokhub_admin_jwt")
	if token == "" {
		auth := c.Get("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			token = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		}
	}
	return token
}

func RequireAdminAuth(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := ExtractAdminToken(c)
		if !ValidateAdminJWT(token, jwtSecret) {
			return c.Status(fiber.StatusUnauthorized).JSON(models.APIResponse{
				Success: false,
				Message: "Sesi Mode Panitia tidak valid atau sudah berakhir. Silakan masukkan kode panitia.",
			})
		}
		return c.Next()
	}
}

type rateEntry struct {
	count   int
	resetAt time.Time
}

func NewRateLimiter(maxRequests int, window time.Duration, message string) fiber.Handler {
	var mu sync.Mutex
	buckets := make(map[string]*rateEntry)

	return func(c *fiber.Ctx) error {
		ip := c.IP()
		now := time.Now()

		mu.Lock()
		ent, ok := buckets[ip]
		if !ok || now.After(ent.resetAt) {
			ent = &rateEntry{count: 0, resetAt: now.Add(window)}
			buckets[ip] = ent
		}
		ent.count++
		current := ent.count
		mu.Unlock()

		if current > maxRequests {
			return c.Status(fiber.StatusTooManyRequests).JSON(models.APIResponse{
				Success: false,
				Message: message,
			})
		}
		return c.Next()
	}
}
