package appService

import (
	"app/gconst"
	"app/gdbmodel"
	"context"
	"template-admin/errcode"
	"template-admin/repo"
	"template-admin/server"
	"template-admin/svc"
)

// VerifyApis 需要请求头 Verify-Code 的接口路径，由 api.yaml 的 @验证码 生成。
var VerifyApis = []string{
	"/v1/AdminUserChangePassword",
	"/v1/AdminUserChangeVerifySecret",
	"/v1/AdminUserChangeVerifySecretEx",
}

type AppService struct {
	svc  *svc.Context
	repo *repo.Repo
}

func NewAppService(svc *svc.Context, repo *repo.Repo) *AppService {
	return &AppService{svc: svc, repo: repo}
}

// codegen:deletable
func (s *AppService) Options(ctx context.Context, req *OptionsReq) (*OptionsResp, error) {
	merchants := make([]OptionItem, 0)
	var rows []gdbmodel.XMerchant
	if err := s.svc.Db.Table(gconst.XMerchant).Find(&rows).Error; err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	for _, row := range rows {
		merchants = append(merchants, OptionItem{
			Key:   row.ID,
			Value: row.Name,
		})
	}
	return &OptionsResp{
		VerifyApis: append([]string(nil), VerifyApis...),
		Merchants:  merchants,
		StateDisableEnable: []OptionItem{
			{Key: gconst.StateEnable, Value: "启用"},
			{Key: gconst.StateDisable, Value: "禁用"},
		},
		MerchantFullAuth: server.MerchantFullAuth,
	}, nil
}
