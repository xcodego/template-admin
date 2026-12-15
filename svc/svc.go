package svc

import (
	"app/gconst"

	"github.com/gin-gonic/gin"
	"github.com/xcodego/shark/sharkapp"
)

// Context 聚合 App 能力与本服务扩展；Router 由 Server.Start 挂上鉴权后再赋值给业务注册。
type Context struct {
	*sharkapp.App
	Key    *gconst.KeyGen
	Router *gin.RouterGroup
}

func NewContext(app *sharkapp.App) *Context {
	return &Context{
		App: app,
		// Key 必须与 Project/Name 绑定，保证多环境 Redis 权限/会话 key 不串。
		Key: gconst.NewKeyGen(app.Project, app.Name, app.Id),
	}
}

// TrimMerchantId 非总后台强制锁定自身商户；总后台原样返回请求值。
func (c *Context) TrimMerchantId(tokenMerchantId int, reqMerchantId *int) *int {
	if tokenMerchantId != gconst.AdminMerchantId {
		return &tokenMerchantId
	}
	return reqMerchantId
}

// TrimMerchantIds 批量版：非总后台只能查自己；总后台不裁剪。
func (c *Context) TrimMerchantIds(tokenMerchantId int, reqMerchantIds []int) []int {
	if tokenMerchantId != gconst.AdminMerchantId {
		return []int{tokenMerchantId}
	}
	return reqMerchantIds
}
