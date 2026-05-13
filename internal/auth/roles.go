package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func HasRole(c *gin.Context, role string) bool {

	raw, exists := c.Get("claims")

	if !exists {
		return false
	}

	claims := raw.(*Claims)

	for _, r := range claims.Roles {
		if r == role {
			return true
		}
	}

	return false
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {

		raw, exists := c.Get("claims")

		if !exists {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "missing claims",
				},
			)
			return
		}

		claims := raw.(*Claims)

		for _, allowed := range roles {
			for _, role := range claims.Roles {

				if role == allowed {
					c.Next()
					return
				}
			}
		}

		c.AbortWithStatusJSON(
			http.StatusForbidden,
			gin.H{
				"error": "forbidden",
			},
		)
	}
}
