package adminService

import (
	"app/gconst"
	"app/gdbmodel"
	"template-admin/errcode"
	"template-admin/svc"

	"github.com/bytedance/sonic"
	"github.com/xcodego/shark/sharkauth"
	"github.com/xcodego/shark/sharkjson"
	"github.com/xcodego/shark/sharksql"
)

// 角色 / 账号管理规则：
//  1. 只能查看自己及自己下级的所有角色（及这些角色下的账号），不能查看平级和上级。
//  2. 可以给查到的任何角色添加下级角色；账号只能挂到下级角色。
//  3. 添加的下级角色权限不能超过其上级，最多与上级权限相同（创建/更新时按父 role_data 裁剪）。
//  4. 平台超级管理员可查看所有角色与商户账号；商户超管（商户根角色 parent_id=0）与超级管理员并列，
//     但不是超级管理员的下级。除超级管理员外，总后台其他账号即使权限相同也不能查看商户角色/账号。
//  5. 账号列表只展示账号，按所属角色层级挂树（同角色为兄弟，下级角色账号挂在上级角色账号下）。

// platformSuperAdminRoleName 总后台唯一超管角色名；仅此角色可查看/操作全部商户角色。
const platformSuperAdminRoleName = "超级管理员"

// merchantSuperAdminRoleName 商户根角色名（parent_id=0），与总后台「超级管理员」区分。
const merchantSuperAdminRoleName = "商户超级管理员"

func containsInt(ids []int, id int) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

// isPlatformSuperAdmin 判断是否为总后台「超级管理员」。
// 商户侧同名角色不算超管；总后台非超管即便权限树相同也不能看商户角色。
func (s *AdminService) isPlatformSuperAdmin(token *svc.Token) bool {
	if token == nil || token.MerchantId != gconst.AdminMerchantId || token.RoleId <= 0 {
		return false
	}
	var role gdbmodel.XAdminRole
	err := s.svc.Db.Table(gconst.XAdminRole).
		Where(sharksql.Eq(gconst.Id, token.RoleId)).
		Take(&role).Error
	if err != nil {
		return false
	}
	return int(role.MerchantID) == gconst.AdminMerchantId && role.RoleName == platformSuperAdminRoleName
}

// validateAdminUserScope 同商户仅下级角色账号；仅平台超管可操作其他商户账号。action 为「添加/修改/删除」用于提示文案。
func validateAdminUserScope(token *svc.Token, children []int, merchantId, roleId int, action string, isSuperAdmin bool) error {
	if merchantId == token.MerchantId {
		if !containsInt(children, roleId) {
			return errcode.IllegalOperation.WithData("只能" + action + "下级角色的账号")
		}
		return nil
	}
	if isSuperAdmin {
		return nil
	}
	return errcode.IllegalOperation.WithData("只能" + action + "本商户的账号")
}

// validateRoleManageScope 同商户仅下级角色（不含自己与上级）；仅平台超管可操作其他商户角色。
// action 为「修改/删除」用于提示文案。
func validateRoleManageScope(token *svc.Token, children []int, merchantId, roleId int, action string, isSuperAdmin bool) error {
	if roleId == token.RoleId {
		return errcode.IllegalOperation.WithData("不能" + action + "自己的角色")
	}
	if merchantId == token.MerchantId {
		if !containsInt(children, roleId) {
			return errcode.IllegalOperation.WithData("只能" + action + "下级角色")
		}
		return nil
	}
	if isSuperAdmin {
		return nil
	}
	return errcode.IllegalOperation.WithData("只能" + action + "本商户角色")
}

// validateRoleParentScope 创建时父角色必须对当前用户可见：自己或下级；平台超管还可挂到商户角色下。
func validateRoleParentScope(token *svc.Token, children []int, parentMerchantId, parentId int, isSuperAdmin bool) error {
	if parentMerchantId == token.MerchantId {
		if parentId == token.RoleId || containsInt(children, parentId) {
			return nil
		}
		return errcode.IllegalOperation.WithData("只能给可见角色添加子角色")
	}
	if isSuperAdmin {
		return nil
	}
	return errcode.IllegalOperation.WithData("只能给可见角色添加子角色")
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
