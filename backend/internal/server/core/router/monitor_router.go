package router

import (
	"fortunefinger/backend/internal/mw"
	"fortunefinger/backend/internal/server/core/handler"

	"github.com/gin-gonic/gin"
)

func RegisterMonitor(r *gin.Engine, h *handler.MonitorHandler, check mw.Checker) {
	monitor := r.Group("/api/monitor")
	{
		monitor.GET("/snapshot", mw.CheckPermission("monitor:info", check), h.GetMonitorSnapshotHandler)
	}
}
