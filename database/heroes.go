package database

import (
	"database/sql"
	"epic7/models"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

func GetHeroes(c *gin.Context) {
	var rowResult = &models.Hero{}
	var results []models.Hero 
	var query strings.Builder
	var param string

	query.WriteString("SELECT * FROM heroes")

	queryParams := c.Request.URL.Query()

	count := 0
	for key, value := range queryParams {
		if count == 0 {
			query.WriteString(" WHERE ")
		}

		param = key + " = '" + value[0] + "'"
		query.WriteString(param)

		if count != len(queryParams) - 1 {
			query.WriteString(" AND ")
		}
		count++
	}

	query.WriteString(" ORDER BY name ASC")
	rows, err := Db.Query(query.String())

	if err != nil {
		log.Fatal(err)
	}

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
		log.Fatal(err)
	}

	c.JSON(http.StatusOK, results)
}

func GetHeroDetail(c *gin.Context) {
	var heroResult = &models.Hero{}
	var query strings.Builder
	var rows *sql.Rows
	var err error

	query.WriteString("SELECT * FROM heroes WHERE id = '" + c.Param("id") + "'")

	rows, err = Db.Query(query.String())

	if err != nil {
		log.Fatal(err)
	}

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
		log.Fatal(err)
	}

	// GET HERO SKILLS

	query.Reset()
	query.WriteString("SELECT * FROM skills WHERE hero_id = '" + heroResult.Id + "'")

	var skillsResult = &models.Skill{}
	var skills []models.Skill

	rows, err = Db.Query(query.String())

	if err != nil {
		log.Fatal(err)
	}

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

	// GET HERO BASE STAT

	var baseStatResult = &models.HeroBaseStat{}

	query.Reset()
	fmt.Fprintf(
		&query,
		`SELECT * FROM hero_base_stats WHERE id = %d`,
		heroResult.BaseStatId,
	)

	rows, err = Db.Query(query.String())

	if err != nil {
		log.Fatal(err)
	}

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
		log.Fatal(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"hero": *heroResult,
		"skills": skills,
		"base_stat": baseStatResult,
	})
}
