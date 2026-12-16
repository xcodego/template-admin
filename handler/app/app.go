package appHandler

import (
	"net/http"
	"template-admin/errcode"
	"template-admin/repo"
	appService "template-admin/service/app"
	"template-admin/svc"

	"github.com/gin-gonic/gin"
)

type AppHandler struct {
	svc     *svc.Context
	service *appService.AppService
}

func NewAppHandler(svc *svc.Context, repo *repo.Repo) *AppHandler {
	return &AppHandler{
		svc:     svc,
		service: appService.NewAppService(svc, repo),
	}
}

func (h *AppHandler) Start() {
	h.svc.Router.POST("/v1/Options", h.options)
}

// codegen:deletable
// @Router /v1/Options [post]
// @Tags 系统
// @Summary 配置
// @Security ApiKeyAuth
// @Param body body appService.OptionsReq true "请求参数"
// @Success 200 {object} appService.OptionsResp "响应数据"
func (h *AppHandler) options(c *gin.Context) {
	var req appService.OptionsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))
		return
	}
	ctx := c.Request.Context()
	resp, err := h.service.Options(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, errcode.Success.WithData(resp))
}
