package middleware

import (
	"jwt-auth/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc{
    return func(c *gin.Context) {
        
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusBadGateway, gin.H{
                "Error":"Authorization Header Missing",
            })
            c.Abort()
            return 
        }
        
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        token, err := utils.ValidateToken(tokenString)
        if err != nil{
            c.JSON(http.StatusUnauthorized, gin.H{
                "Error":"Invalid or expired token",
            })
            c.Abort()
            return
        }
        
        claims := token.Claims.(jwt.MapClaims)
        c.Set("user_id", claims["user_id"])
        
        c.Next()
    }
}