package handler

import (
	"epic7/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetMaxBaseStats(c *gin.Context) {
	var rowResult = &models.HeroBaseStat{}

	query := `
		SELECT
			MAX(attack) as attack,
			MAX(health) as health,
			MAX(defense) as defense,
			MAX(speed) as speed,
			MAX(critical_chance) as critical_chance,
			MAX(critical_damage) as critical_damage,
			MAX(effectiveness) as effectiveness,
			MAX(effect_resistance) as effect_resistance,
			MAX(dual_attack) as dual_attack
		FROM hero_base_stats
	`

	rows, err := h.Db.Query(query)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch hero base stats",
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(
			&rowResult.Attack,
			&rowResult.Health,
			&rowResult.Defense,
			&rowResult.Speed,
			&rowResult.CriticalChance,
			&rowResult.CriticalDamage,
			&rowResult.Effectiveness,
			&rowResult.EffectResistance,
			&rowResult.DualAttack,
		); err != nil {
			panic(err)
		}
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch iterate row",
		})
		return
	}

	c.JSON(http.StatusOK, *rowResult)
}
