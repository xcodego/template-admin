package adminService

import (
	"app/gconst"
	"template-admin/errcode"
	"template-admin/svc"

	"github.com/bytedance/sonic"
	"github.com/xcodego/shark/sharkauth"
	"github.com/xcodego/shark/sharkjson"
)

func containsInt(ids []int, id int) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

// validateAdminUserScope 同商户仅下级角色账号；总后台可操作其他商户账号。action 为「添加/修改/删除」用于提示文案。
func validateAdminUserScope(token *svc.Token, children []int, merchantId, roleId int, action string) error {
	if merchantId == token.MerchantId {
		if !containsInt(children, roleId) {
			return errcode.IllegalOperation.WithData("只能" + action + "下级角色的账号")
		}
		return nil
	}
	if token.MerchantId != gconst.AdminMerchantId {
		return errcode.IllegalOperation.WithData("只能" + action + "本商户的账号")
	}
	return nil
}

// validateRoleManageScope 同商户仅下级角色；总后台可操作其他商户角色。action 为「修改/删除」用于提示文案。
func validateRoleManageScope(token *svc.Token, children []int, merchantId, roleId int, action string) error {
	if merchantId == token.MerchantId {
		if !containsInt(children, roleId) {
			return errcode.IllegalOperation.WithData("只能" + action + "下级角色")
		}
		return nil
	}
	if token.MerchantId != gconst.AdminMerchantId {
		return errcode.IllegalOperation.WithData("只能" + action + "本商户角色")
	}
	return nil
}

// validateRoleParentScope 创建时父角色必须是自己，禁止挂到孙子或旁系角色下。
func validateRoleParentScope(token *svc.Token, parentId int) error {
	if parentId != token.RoleId {
		return errcode.IllegalOperation.WithData("只能给自己的角色添加子角色")
	}
	return nil
}

// pruneRoleDataJSON 以父权限为上限裁剪子权限，并去掉未勾选空节点后再入库。
func pruneRoleDataJSON(parentJSON, childJSON string) (string, error) {
	var parentTree []*sharkauth.AuthNode
	if parentJSON != "" {
		if err := sonic.Unmarshal([]byte(parentJSON), &parentTree); err != nil {
			return "", errcode.InvalidParams.WithData("父角色权限数据无效")
		}
	}
	var childTree []*sharkauth.AuthNode
	if childJSON != "" {
		if err := sonic.Unmarshal([]byte(childJSON), &childTree); err != nil {
			return "", errcode.InvalidParams.WithData("角色权限数据无效")
		}
	}
	childTree = sharkauth.PruneUnauthorizedAuthTree(parentTree, childTree)
	childTree = sharkauth.PruneAuth(childTree)
	return sharkjson.ToJsonString(childTree), nil
}
