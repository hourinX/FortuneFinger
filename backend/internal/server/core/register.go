package core

import (
	"context"
	"net/http"
	"time"

	permissioncheck "fortunefinger/backend/internal/biz/sys-check-permission"
	"fortunefinger/backend/internal/pkg/errorx"
	"fortunefinger/backend/internal/pkg/ws"
	"fortunefinger/backend/internal/server/core/handler"
	"fortunefinger/backend/internal/server/core/logic"
	coreRouter "fortunefinger/backend/internal/server/core/router"
	"fortunefinger/backend/internal/svc"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, svcCtx *svc.ServiceContext) {
	permissionChecker := permissioncheck.NewService(svcCtx)
	coreRouter.RegisterConfig(r, handler.NewConfigHandler(svcCtx), permissionChecker.CheckPermission)
	coreRouter.RegisterMenu(r, handler.NewMenuHandler(svcCtx), permissionChecker.CheckPermission)
	coreRouter.RegisterMonitor(r, handler.NewMonitorHandler(svcCtx), permissionChecker.CheckPermission)
	coreRouter.RegisterOrg(r, handler.NewOrgHandler(svcCtx), permissionChecker.CheckPermission)
	coreRouter.RegisterRole(r, handler.NewRoleHandler(svcCtx), permissionChecker.CheckPermission)
	coreRouter.RegisterDict(r, handler.NewDictHandler(svcCtx), permissionChecker.CheckPermission)
}

func RegisterSocket(manager *ws.Manager, svcCtx *svc.ServiceContext) {
	monitorLogic := logic.NewMonitorLogic(svcCtx)
	permissionChecker := permissioncheck.NewService(svcCtx)
	manager.MustRegister(ws.Topic{
		Key:      "monitor.snapshot",
		Interval: time.Second,
		Mode:     ws.PushAlways,
		Authorize: func(ctx context.Context, r *http.Request) error {
			token, exists := ws.AccessToken(r)
			if !exists {
				return errorx.New(errorx.Unauthorized, "系统监控订阅需要登录")
			}
			userID, err := svcCtx.JWT.VerifyAccessToken(token)
			if err != nil {
				return errorx.New(errorx.Unauthorized, "系统监控订阅身份认证失败")
			}
			result, err := permissionChecker.CheckPermission(ctx, userID, "monitor:info")
			if err != nil {
				return err
			}
			if !result.Allowed {
				return errorx.New(errorx.Forbidden, "当前用户无权查看系统监控")
			}
			return nil
		},
		Load: func(ctx context.Context) (any, error) {
			return monitorLogic.GetMonitorSocketSnapshot(ctx)
		},
	})
}
