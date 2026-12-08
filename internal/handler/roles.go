package handler

import (
	"epic7/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetRoles(c *gin.Context) {
	var row_result = &models.Role{}

	results := []models.Role{}

	query := `SELECT * FROM roles`

	rows, err := h.Db.Query(query)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch roles",
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(&row_result.Id, &row_result.Name, &row_result.CreatedAt, &row_result.UpdatedAt); err != nil {
			panic(err)
		}
		results = append(results, *row_result)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to iterate rows",
		})
		return
	}

	c.JSON(http.StatusOK, results)
}
