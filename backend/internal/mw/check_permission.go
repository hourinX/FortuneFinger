package mw

import (
	"context"
	"net/http"

	"fortunefinger/backend/internal/biz/operator"
	"fortunefinger/backend/internal/pkg/errorx"
	"fortunefinger/backend/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
)

type CheckResult struct {
	Allowed  bool
	RoleCode string
}

type Checker func(ctx context.Context, userID uint64, code string) (CheckResult, error)

func CheckPermission(code string, check Checker) gin.HandlerFunc {
	return func(c *gin.Context) {
		if check == nil {
			httpx.Error(c, errorx.New(errorx.ServiceUnavailable, "权限服务不可用"))
			c.Abort()
			return
		}

		userID, err := operator.UserID(c.Request.Context())
		if err != nil {
			httpx.Error(c, err)
			c.Abort()
			return
		}

		result, err := check(c.Request.Context(), userID, code)
		if err != nil {
			httpx.Error(c, err)
			c.Abort()
			return
		}
		if !result.Allowed {
			httpx.Error(c, errorx.New(errorx.Forbidden, "当前操作用户不具备该权限"))
			c.Abort()
			return
		}
		// visitor 是内置的只读体验角色：前端保留功能入口，后端统一阻止任何数据写入。
		if result.RoleCode == "visitor" && isWriteMethod(c.Request.Method) {
			httpx.Error(c, errorx.New(errorx.Forbidden, "当前身份为临时访客，仅支持浏览体验。"))
			c.Abort()
			return
		}

		c.Next()
	}
}

func isWriteMethod(method string) bool {
	return method == http.MethodPost ||
		method == http.MethodPut ||
		method == http.MethodPatch ||
		method == http.MethodDelete
}
