package main

import (
	handler "epic7/internal/handler"
	"fmt"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	db, err := handler.ConnectDB()

	if err != nil {
		log.Fatalf("connect to Database: %v", err)
	}
	defer db.Close()

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET"},
		AllowHeaders: []string{"Origin", "Content-type"},
	}))

	h := &handler.Handler{ Db: db }

	router.GET("/get-zodiacs", h.GetZodiacs)
	router.GET("/get-roles", h.GetRoles)
	router.GET("/get-heroes", h.GetHeroes)
	router.GET("/get-max-base-stats", h.GetMaxBaseStats)
	router.GET("/get-heroes/:id", h.GetHeroDetail)

	router.Run(":8000")

	defer func() {
		if err := db.Close(); err != nil {
			fmt.Println("Error closing database: ", err)
		}
	}()
}
