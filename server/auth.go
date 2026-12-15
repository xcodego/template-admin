package server

import (
	"github.com/xcodego/shark/sharkauth"
)

// adminAuth / merchantAuth 是权限树源数据：
// - Name 路径用于前端菜单与 Redis 权限点；
// - Urls 映射到接口；写权限与查看权限分离，写节点不再附带列表 URL。
// 总后台与商户拆开，商户树刻意不含「预设角色」等总后台能力。
var adminAuth = []*sharkauth.AuthNode{
	{
		Name: "商户管理",
		Children: []*sharkauth.AuthNode{
			{
				Name: "商户列表",
				Children: []*sharkauth.AuthNode{
					{Name: "查看", Urls: []string{"/v1/MerchantList"}},
					{Name: "新增", Urls: []string{"/v1/MerchantCreate"}},
					{Name: "修改", Urls: []string{"/v1/MerchantUpdate"}},
					{Name: "删除", Urls: []string{"/v1/MerchantDelete"}},
				},
			},
		},
	},
	{
		Name: "系统管理",
		Children: []*sharkauth.AuthNode{
			{
				Name: "账号管理",
				Children: []*sharkauth.AuthNode{
					{Name: "查看", Urls: []string{"/v1/AdminUserList"}},
					{Name: "新增", Urls: []string{"/v1/AdminUserCreate"}},
					{Name: "修改", Urls: []string{"/v1/AdminUserUpdate"}},
					{Name: "删除", Urls: []string{"/v1/AdminUserDelete"}},
					{Name: "修改验证码", Urls: []string{"/v1/AdminUserChangeVerifySecretEx"}},
				},
			},
			{
				Name: "角色管理",
				Children: []*sharkauth.AuthNode{
					{Name: "查看", Urls: []string{"/v1/AdminRoleList"}},
					{Name: "新增", Urls: []string{"/v1/AdminRoleCreate"}},
					{Name: "修改", Urls: []string{"/v1/AdminRoleUpdate"}},
					{Name: "删除", Urls: []string{"/v1/AdminRoleDelete"}},
				},
			},
			{
				Name: "系统日志",
				Children: []*sharkauth.AuthNode{
					{Name: "查看", Urls: []string{"/v1/AdminLogList"}},
				},
			},
		},
	},
}

var merchantAuth = []*sharkauth.AuthNode{
	{
		Name: "系统管理",
		Children: []*sharkauth.AuthNode{
			{
				Name: "角色管理",
				Children: []*sharkauth.AuthNode{
					{Name: "查看", Urls: []string{"/v1/AdminRoleList"}},
					{Name: "新增", Urls: []string{"/v1/AdminRoleCreate"}},
					{Name: "修改", Urls: []string{"/v1/AdminRoleUpdate"}},
					{Name: "删除", Urls: []string{"/v1/AdminRoleDelete"}},
				},
			},
			{
				Name: "账号管理",
				Children: []*sharkauth.AuthNode{
					{Name: "查看", Urls: []string{"/v1/AdminUserList"}},
					{Name: "新增", Urls: []string{"/v1/AdminUserCreate"}},
					{Name: "修改", Urls: []string{"/v1/AdminUserUpdate"}},
					{Name: "删除", Urls: []string{"/v1/AdminUserDelete"}},
					{Name: "修改验证码", Urls: []string{"/v1/AdminUserChangeVerifySecretEx"}},
				},
			},
			{
				Name: "系统日志",
				Children: []*sharkauth.AuthNode{
					{Name: "查看", Urls: []string{"/v1/AdminLogList"}},
				},
			},
		},
	},
}
