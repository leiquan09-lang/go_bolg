package middleware

import (
	"github.com/leiquan09-lang/go_bolg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func JWTMiddleware(parseToken func(string) (interface{}, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := c.GetHeader("Authorization")
		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			return
		}

		claims, err := parseToken(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		if cClaims, ok := claims.(*utils.Claims); ok {
			c.Set("userID", cClaims.UserID)
			c.Next()
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
		}
	}
}
