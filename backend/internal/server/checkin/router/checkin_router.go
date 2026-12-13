package router

import (
	"fortunefinger/backend/internal/server/checkin/handler"

	"github.com/gin-gonic/gin"
)

func RegisterCheckin(r *gin.Engine, h *handler.CheckinHandler) {
	checkin := r.Group("/api/checkin")
	{
		checkin.GET("/template", h.GetCheckinTemplateHandler)
		checkin.GET("/state", h.GetCheckinStateHandler)
		checkin.GET("/qrcode", h.GetCheckinQRCodeHandler)
		checkin.POST("/session", h.CreateCheckinSessionHandler)
		checkin.POST("/submit", h.SubmitCheckinHandler)
		checkin.POST("/precheck", h.PrecheckCheckinHandler)
	}
}
