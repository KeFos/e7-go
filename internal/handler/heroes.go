package handler

import (
	"database/sql"
	"epic7/internal/models"
	"strconv"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

func (h *Handler) GetHeroes(c *gin.Context) {
	filterMap := map[string]string{
		"name": "name",
		"zodiac": "zodiac",
		"role": "role",
		"element": "element",
		"base_grade": "base_grade",
	}

	var rowResult  = &models.Hero{}
	var results []models.Hero

	var conditions []string
	var args []any

	param := 1
	for key, col := range filterMap{
		values := c.QueryArray(key)
		for _, v := range values {
			conditions = append(conditions, col + " = $" + strconv.Itoa(param))
			args = append(args, v)
			param += 1
		}
	}

	query := "SELECT * FROM heroes"
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY name ASC"
	rows, err := h.Db.Query(query, args...)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch heroes",
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(
			&rowResult.Id,
			&rowResult.BaseStatId,
			&rowResult.Name,
			&rowResult.Zodiac,
			&rowResult.BaseGrade,
			&rowResult.Role,
			&rowResult.Element,
			&rowResult.Gender,
			&rowResult.ImprintRelease,
			pq.Array(&rowResult.ReleaseValue),
			pq.Array(&rowResult.AreaOfImprint),
			&rowResult.ImprintConcentration,
			pq.Array(&rowResult.ConcentrationValue),
			&rowResult.CreatedAt,
			&rowResult.UpdatedAt,
		); err != nil {
			panic(err)
		}

		results = append(results, *rowResult)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to iterate rows",
		})
		return
	}

	c.JSON(http.StatusOK, results)
}

func (h *Handler) GetHeroDetail(c *gin.Context) {
	var heroResult = &models.Hero{}
	var rows *sql.Rows
	var err error
	var query string

	query = "SELECT * FROM heroes WHERE id = $1"

	rows, err = h.Db.Query(query, c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch hero",
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(
			&heroResult.Id,
			&heroResult.BaseStatId,
			&heroResult.Name,
			&heroResult.Zodiac,
			&heroResult.BaseGrade,
			&heroResult.Role,
			&heroResult.Element,
			&heroResult.Gender,
			&heroResult.ImprintRelease,
			pq.Array(&heroResult.ReleaseValue),
			pq.Array(&heroResult.AreaOfImprint),
			&heroResult.ImprintConcentration,
			pq.Array(&heroResult.ConcentrationValue),
			&heroResult.CreatedAt,
			&heroResult.UpdatedAt,
		); err != nil {
			panic(err)
		}
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to iterate hero row",
		})
		return
	}

	// GET HERO SKILLS
	query = "SELECT * FROM skills WHERE hero_id = $1"

	var skillsResult = &models.Skill{}
	var skills []models.Skill

	rows, err = h.Db.Query(query, heroResult.Id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch skills",
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(
			&skillsResult.Id,
			&skillsResult.HeroId,
			&skillsResult.Name,
			&skillsResult.Multiplier,
			pq.Array(&skillsResult.IncreasingStat),
			pq.Array(&skillsResult.IncreasingValue),
			&skillsResult.Cooldown,
			&skillsResult.IsActive,
			&skillsResult.SoulGain,
			&skillsResult.Description,
			&skillsResult.CanSoulburn,
			&skillsResult.SoulCost,
			&skillsResult.SoulDescription,
			&skillsResult.CreatedAt,
			&skillsResult.UpdatedAt,
		); err != nil {
			panic(err)
		}

		skills = append(skills, *skillsResult)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to iterate skill rows",
		})
		return
	}

	// GET HERO BASE STAT
	var baseStatResult = &models.HeroBaseStat{}

	query = "SELECT * FROM hero_base_stats WHERE id = $1"

	rows, err = h.Db.Query(query, heroResult.BaseStatId)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch hero base stat",
		})
		return
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(
			&baseStatResult.Id,
			&baseStatResult.Attack,
			&baseStatResult.Health,
			&baseStatResult.Defense,
			&baseStatResult.Speed,
			&baseStatResult.CriticalChance,
			&baseStatResult.CriticalDamage,
			&baseStatResult.Effectiveness,
			&baseStatResult.EffectResistance,
			&baseStatResult.DualAttack,
			&baseStatResult.CreatedAt,
			&baseStatResult.UpdatedAt,
		); err != nil {
			panic(err)
		}
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to iterate hero base stat row",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"hero": *heroResult,
		"skills": skills,
		"base_stat": baseStatResult,
	})
}
