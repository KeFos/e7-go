package models

type Skill struct {
	BaseData
	Timestamp
	HeroId string `json:"hero_id"`
	Multiplier string `json:"multiplier"`
	IncreasingStat []string `json:"increasing_stat"`
	IncreasingValue []float64 `json:"increasing_value"`
	Cooldown int64 `json:"cooldown"`
	IsActive bool `json:"is_active"`
	SoulGain int64 `json:"soul_gain"`
	Description string `json:"description"`
	CanSoulburn bool `json:"can_soulburn"`
	SoulDescription string `json:"soul_description"`
	SoulCost int64 `json:"soul_cost"`
}
