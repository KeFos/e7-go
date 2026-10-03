package models

type Hero struct {
	Timestamp
	Id string `json:"id"`
	Name string `json:"name"`
	BaseStatId int64 `json:"base_stat_id"`
	Zodiac string `json:"zodiac"`
	BaseGrade int64 `json:"base_grade"`
	Role string `json:"role"`
	Element string `json:"element"`
	Gender string `json:"gender"`
	ImprintRelease string `json:"imprint_release"`
	ReleaseValue []string `json:"release_value"`
	AreaOfImprint []bool `json:"area_of_imprint"`
	ImprintConcentration string `json:"imprint_concentration"`
	ConcentrationValue []string `json:"concentration_value"`
}

type HeroBaseStatQueryParam struct {
	Id string `form:"id" binding:"required"`
}

type HeroBaseStat struct {
	Timestamp
	Id int64 `json:"id"`
	Attack int64 `json:"attack"`
	Health int64 `json:"health"`
	Defense int64 `json:"defense"`
	Speed int64 `json:"speed"`
	CriticalChance int64 `json:"critical_chance"`
	CriticalDamage int64 `json:"critical_damage"`
	Effectiveness int64 `json:"effectiveness"`
	EffectResistance int64 `json:"effect_resistance"`
	DualAttack int64 `json:"dual_attack"`
}
