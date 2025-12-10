package main

import (
	"github.com/gin-gonic/gin"
	"github.com/Sharmarke1994/Backend-Formal-App/internal/handlers"
)

func main() {
     r := gin.default()

	 // User routes
	 r.GET("/users", handlers.GetUsers)
     r.POST("/users", handlers.CreateUser)

	 r.Run(":8080")
}