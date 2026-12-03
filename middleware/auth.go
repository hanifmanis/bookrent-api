package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequiredAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"message": "konfigurasi server tidak valid",
			})
			return
		}

		// Header "Authorization" boleh berisi "Bearer <token>" maupun token langsung.
		tokenString := strings.TrimSpace(c.GetHeader("Authorization"))
		if len(tokenString) > 7 && strings.EqualFold(tokenString[:7], "Bearer ") {
			tokenString = strings.TrimSpace(tokenString[7:])
		}
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "akses ditolak, token tidak ditemukan",
			})
			return
		}

		token, err := jwt.Parse(
			tokenString,
			func(t *jwt.Token) (interface{}, error) { return []byte(secret), nil },
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithExpirationRequired(),
		)
		if err != nil || token == nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "token tidak valid atau sudah kedaluwarsa",
			})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "token tidak valid",
			})
			return
		}

		//ambil informasi user
		user_id, ok := claims["user_id"].(float64)
		if !ok || user_id <= 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "token tidak valid",
			})
			return
		}

		// 2. Ambil customer_id (float64 karena standar JSON number di Go)
		customerID, _ := claims["customer_id"].(float64)

		// 3. Ambil role
		role, ok := claims["role"].(string)
		if !ok || role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "token tidak valid",
			})
			return
		}

		c.Set("user_id", int(user_id))
		c.Set("customer_id", int(customerID))
		c.Set("role", role)
		c.Next()
	}
}

func CurrentUserID(c *gin.Context) (uint, bool) {
	v, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	id, ok := v.(int)
	if !ok || id <= 0 {
		return 0, false
	}
	return uint(id), true
}

func CurrentCustomerID(c *gin.Context) (int, bool) {
	v, exists := c.Get("customer_id")
	if !exists {
		return 0, false
	}
	id, ok := v.(int)
	if !ok || id <= 0 {
		return 0, false
	}
	return int(id), true
}
