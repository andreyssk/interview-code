package domain

type LevelSettings struct {
	Costs         []int `json:"costs"`
	GrowthPercent int   `json:"growthPercent"`
}

func (settings LevelSettings) Valid() bool {
	if len(settings.Costs) != 6 || settings.GrowthPercent < 1 || settings.GrowthPercent > 100 {
		return false
	}
	previous := 0
	for _, cost := range settings.Costs {
		if cost <= previous || cost > 1_000_000 {
			return false
		}
		previous = cost
	}
	return true
}

func (settings LevelSettings) Level(xp float64) int {
	level := 0
	cost := 0.0
	for {
		if level < len(settings.Costs) {
			cost = float64(settings.Costs[level])
		} else {
			cost = float64((int64(cost)*int64(100+settings.GrowthPercent) + 99) / 100)
		}
		if xp < cost {
			return level
		}
		xp -= cost
		level++
	}
}
