package middlewares

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// RoleMiddleware returns a middleware that allows only specific roles
func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenString string

		// 1️⃣ Get token from header
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		}

		// 2️⃣ If not found, get from cookie
		if tokenString == "" {
			cookie, err := c.Cookie("auth_token")
			if err == nil {
				tokenString = cookie
			}
		}

		// 3️⃣ Reject if missing
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: missing token"})
			c.Abort()
			return
		}

		// 4️⃣ Parse and validate JWT
		// fmt.Println("this is os get env",os.Getenv("JWT_SECRET"))
		// fmt.Println("GoLang JWT_SECRET raw length", len(os.Getenv("JWT_SECRET")));
		// secret := []byte(os.Getenv("JWT_SECRET"))
		secretStr := strings.TrimSpace(os.Getenv("JWT_SECRET"))
secret := []byte(secretStr)
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, jwt.ErrSignatureInvalid
			}
			return secret, nil
		}, jwt.WithValidMethods([]string{"HS256"}))
		// fmt.Println("This is error", err);
		// fmt.Println("this is token status", token);
		// fmt.Println("This is token valid status:", token.Valid);

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// 5️⃣ Extract claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		role, ok := claims["role"].(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Role missing in token"})
			c.Abort()
			return
		}

		// 6️⃣ Check if role is allowed
		allowed := false
		for _, r := range allowedRoles {
			if role == r {
				allowed = true
				break
			}
		}
		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: insufficient role"})
			c.Abort()
			return
		}

		// 7️⃣ Store user info in context
		c.Set("id", claims["id"])
		c.Set("role", role)

		c.Next()
	}
}
