package repository

import (
	"context"
	"errors"

	"fortunefinger/backend/internal/model"
	"fortunefinger/backend/internal/pkg/errorx"
	"fortunefinger/backend/internal/pkg/snowflake"

	"gorm.io/gorm"
)

type CheckinRepository interface {
	FindByID(ctx context.Context, id uint64) (*model.FortuneCheckin, error)
	FindByActivityAndIdentity(ctx context.Context, activityID uint64, identityHash string) (*model.FortuneCheckin, error)
	CountByActivity(ctx context.Context, activityID uint64) (int64, error)
	Create(ctx context.Context, checkin *model.FortuneCheckin) (uint64, error)
}

type checkinRepository struct {
	db        *gorm.DB
	snowflake *snowflake.Generator
}

func NewCheckinRepository(db *gorm.DB, generator *snowflake.Generator) CheckinRepository {
	return &checkinRepository{db: db, snowflake: generator}
}

func (r *checkinRepository) FindByID(ctx context.Context, id uint64) (*model.FortuneCheckin, error) {
	var checkin model.FortuneCheckin
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at = ?", id, 0).
		First(&checkin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, errorx.Wrap(errorx.DatabaseError, "查询签到记录失败", err)
	}
	return &checkin, nil
}

func (r *checkinRepository) FindByActivityAndIdentity(ctx context.Context, activityID uint64, identityHash string) (*model.FortuneCheckin, error) {
	var checkin model.FortuneCheckin
	err := r.db.WithContext(ctx).
		Where("activity_id = ? AND identity_hash = ? AND deleted_at = ?", activityID, identityHash, 0).
		First(&checkin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, errorx.Wrap(errorx.DatabaseError, "查询签到记录失败", err)
	}
	return &checkin, nil
}

func (r *checkinRepository) CountByActivity(ctx context.Context, activityID uint64) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).
		Model(&model.FortuneCheckin{}).
		Where("activity_id = ? AND deleted_at = ?", activityID, 0).
		Count(&total).Error; err != nil {
		return 0, errorx.Wrap(errorx.DatabaseError, "统计签到人数失败", err)
	}
	return total, nil
}

func (r *checkinRepository) Create(ctx context.Context, checkin *model.FortuneCheckin) (uint64, error) {
	id, err := r.snowflake.Next()
	if err != nil {
		return 0, errorx.Wrap(errorx.InternalServer, "生成签到ID失败", err)
	}
	checkin.ID = id
	if err := r.db.WithContext(ctx).Create(checkin).Error; err != nil {
		return 0, errorx.Wrap(errorx.DatabaseError, "新增签到记录失败", err)
	}
	return id, nil
}
