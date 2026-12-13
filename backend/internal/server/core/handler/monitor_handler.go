package handler

import (
	"fortunefinger/backend/internal/pkg/errorx"
	"fortunefinger/backend/internal/pkg/httpx"
	"fortunefinger/backend/internal/server/core/logic"
	"fortunefinger/backend/internal/server/core/types"
	"fortunefinger/backend/internal/svc"

	"github.com/gin-gonic/gin"
)

type MonitorHandler struct {
	logic logic.MonitorLogic
}

func NewMonitorHandler(svcCtx *svc.ServiceContext) *MonitorHandler {
	return &MonitorHandler{logic: logic.NewMonitorLogic(svcCtx)}
}

func (h *MonitorHandler) GetMonitorSnapshotHandler(c *gin.Context) {
	var req types.GetMonitorSnapshotReq
	if err := c.ShouldBindQuery(&req); err != nil {
		httpx.Error(c, errorx.Wrap(errorx.InvalidParameter, "系统监控参数错误", err))
		return
	}

	resp, err := h.logic.GetMonitorSnapshot(c.Request.Context())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Ok(c, httpx.QuerySuccess, resp)
}
