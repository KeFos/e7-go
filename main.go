package main

import (
	"fmt"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"epic7/database"
)

func main() {
	fmt.Println("Hello Epic Seven DB!")

	database.ConnectDB()

	router := gin.Default()
	router.Use(cors.Default())
	router.GET("/ping", func (c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	router.GET("/get-zodiacs", database.GetZodiacs)
	router.GET("/get-roles", database.GetRoles)
	router.GET("/get-heroes", database.GetHeroes)
	router.GET("/get-heroes/:id", database.GetHeroDetail)

	router.Run("localhost:8000")

	defer func() {
		if err := database.Db.Close(); err != nil {
			fmt.Println("Error closing database: ", err)
		}
	}()
}
