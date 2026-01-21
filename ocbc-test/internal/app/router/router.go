package router

import (
	"ocbc/internal/app/container"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(c *container.DataContainer) *gin.Engine {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"POST", "PATCH", "PUT", "GET", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	security := r.Group("/secure")
	{
		security.POST("/encrypt", c.DataHandler.Encrypt)
		security.POST("/decrypt", c.DataHandler.Decrypt)
	}
	auth := r.Group("/auth")
	{
		auth.POST("/login", c.UserHandler.Login)
		auth.POST("/register", c.UserHandler.Register)
	}
	return r
}
