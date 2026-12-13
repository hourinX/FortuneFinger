package repository

import (
	"context"
	"errors"

	"fortunefinger/backend/internal/model"
	"fortunefinger/backend/internal/pkg/errorx"
	"fortunefinger/backend/internal/pkg/snowflake"

	"gorm.io/gorm"
)

type CheckinFingerprintRepository interface {
	Create(ctx context.Context, fingerprint *model.FortuneCheckinFingerprint) (uint64, error)
	FindLatestCheckinByActivityAndBrowserInstance(ctx context.Context, activityID uint64, instanceHash string) (*model.FortuneCheckinFingerprint, error)
}

type checkinFingerprintRepository struct {
	db        *gorm.DB
	snowflake *snowflake.Generator
}

func NewCheckinFingerprintRepository(db *gorm.DB, generator *snowflake.Generator) CheckinFingerprintRepository {
	return &checkinFingerprintRepository{db: db, snowflake: generator}
}

func (r *checkinFingerprintRepository) Create(ctx context.Context, fingerprint *model.FortuneCheckinFingerprint) (uint64, error) {
	id, err := r.snowflake.Next()
	if err != nil {
		return 0, errorx.Wrap(errorx.InternalServer, "生成指纹记录ID失败", err)
	}
	fingerprint.ID = id
	if err := r.db.WithContext(ctx).Create(fingerprint).Error; err != nil {
		return 0, errorx.Wrap(errorx.DatabaseError, "新增签到指纹记录失败", err)
	}
	return id, nil
}

func (r *checkinFingerprintRepository) FindLatestCheckinByActivityAndBrowserInstance(ctx context.Context, activityID uint64, instanceHash string) (*model.FortuneCheckinFingerprint, error) {
	if instanceHash == "" {
		return nil, nil
	}
	var fingerprint model.FortuneCheckinFingerprint
	err := r.db.WithContext(ctx).
		Where("activity_id = ? AND browser_instance_hash = ? AND checkin_id <> 0 AND deleted_at = ?", activityID, instanceHash, 0).
		Order("id DESC").
		First(&fingerprint).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, errorx.Wrap(errorx.DatabaseError, "查询签到指纹记录失败", err)
	}
	return &fingerprint, nil
}
