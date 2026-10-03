package database

import (
	"epic7/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetZodiacs(c *gin.Context) {
	var row_result = &models.Zodiac{}

	results := []models.Zodiac{}

	query := `SELECT * FROM zodiacs`

	rows, err := Db.Query(query)

	if err != nil {
		log.Fatal(err)
	}

	for rows.Next() {
		if err := rows.Scan(&row_result.Id, &row_result.Name, &row_result.CreatedAt, &row_result.UpdatedAt); err != nil {
			panic(err)
		}

		results = append(results, *row_result)
	}

	if err = rows.Err(); err != nil {
		log.Fatal(err)
	}

	c.JSON(http.StatusOK, results)
}
