package routes

import (
	"auth-gateway/internal/auth"
	"auth-gateway/internal/config"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, cfg *config.Config) {
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Welcome to Auth Gateway"})
	})
	r.POST("/login", auth.LoginHandler(cfg))
	r.GET("/callback", auth.CallbackHandler(cfg))
	r.POST("/logout", auth.LogoutHandler(cfg))

	api := r.Group("/api")
	api.Use(auth.AuthRequired())
	api.GET("/data", auth.ProtectedDataHandler)
}
