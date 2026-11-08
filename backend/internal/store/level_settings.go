package store

import (
	"context"
	"encoding/json"
)

const levelSettingsKey = "level_settings"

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

func (s *Store) LevelSettings(ctx context.Context) (LevelSettings, error) {
	raw, err := s.Setting(ctx, levelSettingsKey, `{"costs":[100,150,200,260,320,390],"growthPercent":20}`)
	if err != nil {
		return LevelSettings{}, err
	}
	var settings LevelSettings
	err = json.Unmarshal([]byte(raw), &settings)
	return settings, err
}

func (s *Store) SaveLevelSettings(ctx context.Context, settings LevelSettings) error {
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return s.SetSetting(ctx, levelSettingsKey, string(raw))
}

func (settings LevelSettings) level(xp float64) int {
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
