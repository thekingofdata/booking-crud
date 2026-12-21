package router

import (
	"github.com/gin-gonic/gin"
	"github.com/thekingofdata/internal/auth"
	"github.com/thekingofdata/internal/handler"
	"github.com/thekingofdata/internal/middleware"
)

func New(userHandler *handler.UserHandler, chairHandler *handler.ChairHandler, authHandler *handler.AuthHandler, tm *auth.TokenManager) *gin.Engine {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	r.POST("login", authHandler.Login)
	r.POST("register", userHandler.Create)

	users := r.Group("/users", middleware.Auth(tm))
	{
		users.GET("/:id", userHandler.GetByID)
		users.PUT("/:id", userHandler.Update)
		users.DELETE("/:id", userHandler.Delete)
	}

	chairs := r.Group("/book", middleware.Auth(tm))
	{
		chairs.POST("", chairHandler.FreeChairs)
		chairs.POST("/:id", chairHandler.Book)
	}

	return r
}
