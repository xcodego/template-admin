package adminHandler

import (
	"app/gconst"
	"context"
	"net/http"
	"template-admin/errcode"
	"template-admin/repo"
	adminService "template-admin/service/admin"
	"template-admin/svc"

	"github.com/gin-gonic/gin"
	"github.com/xcodego/shark/sharkutils"
)

type AdminHandler struct {
	svc     *svc.Context
	service *adminService.AdminService
}

func NewAdminHandler(svc *svc.Context, repo *repo.Repo) *AdminHandler {
	return &AdminHandler{
		svc:     svc,
		service: adminService.NewAdminService(svc, repo),
	}
}

func (h *AdminHandler) Start() {
	h.svc.Router.POST("/v1/AdminUserLogin", h.adminUserLogin)
	h.svc.Router.POST("/v1/AdminUserLogout", h.adminUserLogout)
	h.svc.Router.POST("/v1/AdminUserAuth", h.adminUserAuth)
	h.svc.Router.POST("/v1/AdminRoleOptions", h.adminRoleOptions)
	h.svc.Router.POST("/v1/AdminRoleList", h.adminRoleList)
	h.svc.Router.POST("/v1/AdminRoleCreate", h.adminRoleCreate)
	h.svc.Router.POST("/v1/AdminRoleUpdate", h.adminRoleUpdate)
	h.svc.Router.POST("/v1/AdminRoleDelete", h.adminRoleDelete)
	h.svc.Router.POST("/v1/AdminUserList", h.adminUserList)
	h.svc.Router.POST("/v1/AdminUserCreate", h.adminUserCreate)
	h.svc.Router.POST("/v1/AdminUserUpdate", h.adminUserUpdate)
	h.svc.Router.POST("/v1/AdminUserDelete", h.adminUserDelete)
	h.svc.Router.POST("/v1/AdminUserChangeVerifySecretEx", h.adminUserChangeVerifySecretEx)
}

// @Router /v1/AdminUserLogin [post]
// @Tags 基础服务
// @Summary 用户登录
// @Security ApiKeyAuth
// @Param Verify-Code header string true "谷歌验证码"
// @Param body body adminService.AdminUserLoginReq true "请求参数"
// @Success 200 {object} adminService.AdminUserLoginResp "响应数据"
func (h *AdminHandler) adminUserLogin(c *gin.Context) {
	var req adminService.AdminUserLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	verifyCode := c.Request.Header.Get("Verify-Code")
	if len(verifyCode) == 0 {
		c.Error(errcode.VerifyCodeError.WithData("验证码不可为空"))
		return
	}
	ctx := context.WithValue(c.Request.Context(), gconst.VerifyCode, verifyCode)
	ctx = context.WithValue(ctx, gconst.Ip, sharkutils.GetClientIp(c.Request))
	resp, token, err := h.service.AdminUserLogin(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	req.Password = ""
	c.Set(gconst.Token, token)
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminUserLogout [post]
// @Tags 基础服务
// @Summary 用户登出
// @Security ApiKeyAuth
// @Param body body adminService.AdminUserLogoutReq true "请求参数"
// @Success 200 {object} adminService.AdminUserLogoutResp "响应数据"
func (h *AdminHandler) adminUserLogout(c *gin.Context) {
	var req adminService.AdminUserLogoutReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	tk, ok := c.Get(gconst.Token)
	if !ok {
		c.Error(errcode.UnAuthorized.WithData("未登录"))
		return
	}
	token, ok := tk.(*svc.Token)
	if !ok || token == nil {
		c.Error(errcode.UnAuthorized.WithData("未登录"))
		return
	}
	ctx := context.WithValue(c.Request.Context(), gconst.Token, token)
	resp, err := h.service.AdminUserLogout(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminUserAuth [post]
// @Tags 基础服务
// @Summary 获取管理员权限
// @Security ApiKeyAuth
// @Param body body adminService.AdminUserAuthReq true "请求参数"
// @Success 200 {object} adminService.AdminUserAuthResp "响应数据"
func (h *AdminHandler) adminUserAuth(c *gin.Context) {
	var req adminService.AdminUserAuthReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	tk, ok := c.Get(gconst.Token)
	if !ok {
		c.Error(errcode.UnAuthorized.WithData("未登录"))
		return
	}
	token, ok := tk.(*svc.Token)
	if !ok || token == nil {
		c.Error(errcode.UnAuthorized.WithData("未登录"))
		return
	}
	ctx := context.WithValue(c.Request.Context(), gconst.Token, token)
	resp, err := h.service.AdminUserAuth(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

func (h *AdminHandler) tokenContext(c *gin.Context) (context.Context, bool) {
	tk, ok := c.Get(gconst.Token)
	if !ok {
		c.Error(errcode.UnAuthorized.WithData("未登录"))
		return nil, false
	}
	token, ok := tk.(*svc.Token)
	if !ok || token == nil {
		c.Error(errcode.UnAuthorized.WithData("未登录"))
		return nil, false
	}
	return context.WithValue(c.Request.Context(), gconst.Token, token), true
}

// @Router /v1/AdminRoleOptions [post]
// @Tags 基础服务
// @Summary 管理员角色选项
// @Security ApiKeyAuth
// @Param body body adminService.AdminRoleOptionsReq true "请求参数"
// @Success 200 {object} adminService.AdminRoleOptionsResp "响应数据"
func (h *AdminHandler) adminRoleOptions(c *gin.Context) {
	var req adminService.AdminRoleOptionsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx, ok := h.tokenContext(c)
	if !ok {
		return
	}
	resp, err := h.service.AdminRoleOptions(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminRoleList [post]
// @Tags 系统管理
// @Summary 角色列表
// @Security ApiKeyAuth
// @Param body body adminService.AdminRoleListReq true "请求参数"
// @Success 200 {object} adminService.AdminRoleListResp "响应数据"
func (h *AdminHandler) adminRoleList(c *gin.Context) {
	var req adminService.AdminRoleListReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx, ok := h.tokenContext(c)
	if !ok {
		return
	}
	resp, err := h.service.AdminRoleList(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminRoleCreate [post]
// @Tags 系统管理
// @Summary 创建角色
// @Security ApiKeyAuth
// @Param body body adminService.AdminRoleCreateReq true "请求参数"
// @Success 200 {object} adminService.AdminRoleCreateResp "响应数据"
func (h *AdminHandler) adminRoleCreate(c *gin.Context) {
	var req adminService.AdminRoleCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx, ok := h.tokenContext(c)
	if !ok {
		return
	}
	resp, err := h.service.AdminRoleCreate(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminRoleUpdate [post]
// @Tags 系统管理
// @Summary 更新角色
// @Security ApiKeyAuth
// @Param body body adminService.AdminRoleUpdateReq true "请求参数"
// @Success 200 {object} adminService.AdminRoleUpdateResp "响应数据"
func (h *AdminHandler) adminRoleUpdate(c *gin.Context) {
	var req adminService.AdminRoleUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx, ok := h.tokenContext(c)
	if !ok {
		return
	}
	resp, err := h.service.AdminRoleUpdate(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminRoleDelete [post]
// @Tags 系统管理
// @Summary 删除角色
// @Security ApiKeyAuth
// @Param body body adminService.AdminRoleDeleteReq true "请求参数"
// @Success 200 {object} adminService.AdminRoleDeleteResp "响应数据"
func (h *AdminHandler) adminRoleDelete(c *gin.Context) {
	var req adminService.AdminRoleDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx, ok := h.tokenContext(c)
	if !ok {
		return
	}
	resp, err := h.service.AdminRoleDelete(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminUserList [post]
// @Tags 系统管理
// @Summary 管理员列表
// @Security ApiKeyAuth
// @Param body body adminService.AdminUserListReq true "请求参数"
// @Success 200 {object} adminService.AdminUserListResp "响应数据"
func (h *AdminHandler) adminUserList(c *gin.Context) {
	var req adminService.AdminUserListReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx, ok := h.tokenContext(c)
	if !ok {
		return
	}
	resp, err := h.service.AdminUserList(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminUserCreate [post]
// @Tags 系统管理
// @Summary 创建管理员
// @Security ApiKeyAuth
// @Param body body adminService.AdminUserCreateReq true "请求参数"
// @Success 200 {object} adminService.AdminUserCreateResp "响应数据"
func (h *AdminHandler) adminUserCreate(c *gin.Context) {
	var req adminService.AdminUserCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx, ok := h.tokenContext(c)
	if !ok {
		return
	}
	resp, err := h.service.AdminUserCreate(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminUserUpdate [post]
// @Tags 系统管理
// @Summary 更新管理员
// @Security ApiKeyAuth
// @Param body body adminService.AdminUserUpdateReq true "请求参数"
// @Success 200 {object} adminService.AdminUserUpdateResp "响应数据"
func (h *AdminHandler) adminUserUpdate(c *gin.Context) {
	var req adminService.AdminUserUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx, ok := h.tokenContext(c)
	if !ok {
		return
	}
	resp, err := h.service.AdminUserUpdate(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminUserDelete [post]
// @Tags 系统管理
// @Summary 删除管理员
// @Security ApiKeyAuth
// @Param body body adminService.AdminUserDeleteReq true "请求参数"
// @Success 200 {object} adminService.AdminUserDeleteResp "响应数据"
func (h *AdminHandler) adminUserDelete(c *gin.Context) {
	var req adminService.AdminUserDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx, ok := h.tokenContext(c)
	if !ok {
		return
	}
	resp, err := h.service.AdminUserDelete(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}

// @Router /v1/AdminUserChangeVerifySecretEx [post]
// @Tags 系统管理
// @Summary 修改验证码秘钥
// @Security ApiKeyAuth
// @Param body body adminService.AdminUserChangeVerifySecretExReq true "请求参数"
// @Success 200 {object} adminService.AdminUserChangeVerifySecretExResp "响应数据"
func (h *AdminHandler) adminUserChangeVerifySecretEx(c *gin.Context) {
	var req adminService.AdminUserChangeVerifySecretExReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx, ok := h.tokenContext(c)
	if !ok {
		return
	}
	resp, err := h.service.AdminUserChangeVerifySecretEx(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}
