package study

import (
	"context"
	"encoding/json"

	"github.com/app/interview-prep/internal/core/db"
	"github.com/app/interview-prep/internal/core/domain"
)

const levelSettingsKey = "level_settings"

func (s *repository) LevelSettings(ctx context.Context) (domain.LevelSettings, error) {
	raw, err := db.Setting(ctx, s.pool, levelSettingsKey, `{"costs":[100,150,200,260,320,390],"growthPercent":20}`)
	if err != nil {
		return domain.LevelSettings{}, err
	}
	var settings domain.LevelSettings
	err = json.Unmarshal([]byte(raw), &settings)
	return settings, err
}

func (s *repository) SaveLevelSettings(ctx context.Context, settings domain.LevelSettings) error {
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return db.SetSetting(ctx, s.pool, levelSettingsKey, string(raw))
}
