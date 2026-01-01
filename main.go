package main

import (
	"jwt-auth/handlers"
	"jwt-auth/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
    
    r.POST("/login", handlers.Login)
    r.POST("/refresh", handlers.Refresh)
    
    api := r.Group("/api")
    api.Use(middleware.AuthMiddleware())
    {
        api.GET("/users", func(c *gin.Context) {
            userId,_ :=c.Get("user_id")
            c.JSON(http.StatusOK, gin.H{
                "Message":"Access Granted",
                "user_id":userId,
            })
        })
    }
    r.Run(":8080")
}