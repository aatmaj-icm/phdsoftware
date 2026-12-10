package audit

import (
	"encoding/json"
	"time"

	"phdsoftware/internal/models"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func Write(tx *gorm.DB, actor uint, action, entity string, entityID uint, before, after any) error {
	rec := models.AuditLog{
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		CreatedAt: time.Now().UTC(),
	}
	if actor > 0 {
		rec.ActorID = &actor
	}
	if before != nil {
		raw, err := json.Marshal(before)
		if err != nil {
			return err
		}
		rec.Before = datatypes.JSON(raw)
	}
	if after != nil {
		raw, err := json.Marshal(after)
		if err != nil {
			return err
		}
		rec.After = datatypes.JSON(raw)
	}
	return tx.Create(&rec).Error
}
