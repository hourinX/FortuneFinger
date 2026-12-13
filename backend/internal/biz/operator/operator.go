package operator

import (
	"context"
	"strconv"

	"fortunefinger/backend/internal/pkg/errorx"
	"fortunefinger/backend/internal/pkg/requestctx/userid"
)

func UserID(ctx context.Context) (uint64, error) {
	value := userid.Get(ctx)
	if value == "" {
		return 0, errorx.New(errorx.Unauthorized, "未获取到当前用户信息")
	}
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, errorx.Wrap(errorx.Unauthorized, "当前用户信息无效", err)
	}
	return id, nil
}

// OptionalUserID 返回当前操作人 ID，取不到时返回 0。
// 仅用于允许匿名参与者调用的场景，例如签到者上传头像。
func OptionalUserID(ctx context.Context) uint64 {
	value := userid.Get(ctx)
	if value == "" {
		return 0
	}
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0
	}
	return id
}
