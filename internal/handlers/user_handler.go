package handlers

import (
	"Backend-Formal-App/models"
	"net/http"

	"github.com/Sharmarke1994/Backend-Formal-App/internal/models"
	"github.com/gin-gonic/gin"
)

	var users []models.User

// temporary struct until I add a database

type User struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
}

// fake in memory slice so the endpoints actually work

var users = []User{
	{ID: 1, Name: "Sharmarke", Email: "sharmarke@test.com"},
	{ID: 2, Name: "Warsame", Email: "warsame@test.com"},

}

	func GetUsers(c *gin.Context ) {
		users = append(users, users.(id: 1, Name: "Sharmarke" ))
	}