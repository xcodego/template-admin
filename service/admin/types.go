package adminService

import (
	"app/gdbmodel"
	"time"

	"github.com/xcodego/shark/sharkauth"
)

type AdminUserLoginReq struct {
	Account  string `json:"account"`            // 账号
	Password string `json:"password,omitempty"` // 密码
}

type AdminUserLoginResp struct {
	Token      string    `json:"token"`       // 登录token
	UserId     int       `json:"user_id"`     // 用户ID
	Account    string    `json:"account"`     // 账号
	MerchantId int       `json:"merchant_id"` // 商户ID
	RoleId     int       `json:"role_id"`     // 角色ID
	RoleName   string    `json:"role_name"`   // 角色名称
	LoginIp    string    `json:"login_ip"`    // 最后登录IP
	LoginTime  time.Time `json:"login_time"`  // 最后登录时间
	LoginCount int       `json:"login_count"` // 登录次数
}

type AdminUserLogoutReq struct {
}

type AdminUserLogoutResp struct {
}

type AdminUserAuthReq struct {
}

type AdminUserAuthResp struct {
	RoleData []*sharkauth.AuthNode `json:"role_data"` // 角色权限数据
}

type AdminRoleOptionsReq struct {
	MerchantId *int `json:"merchant_id" sql:"merchant_id = ?"`
}

type RoleOptionItem struct {
	ParentId int    `json:"parent_id"` // 上级角色ID
	Parent   string `json:"parent"`    // 上级角色名称
	RoleId   int    `json:"role_id"`   // 角色ID
	RoleName string `json:"role_name"` // 角色名称
	State    int    `json:"state"`     // 状态,1启用,2封禁
}

type AdminRoleOptionsResp struct {
	Data []RoleOptionItem `json:"data"`
}

type AdminRoleListReq struct {
	MerchantIds []int `json:"merchant_ids" sql:"merchant_id in ?"`
	RoleId      *int  `json:"role_id" sql:"id = ?"` // 以该角色为根返回子树（含自身）
}

type AdminRoleListResp struct {
	Data []gdbmodel.XAdminRole `json:"data"`
}

type AdminRoleCreateReq struct {
	MerchantId int    `json:"merchant_id"` // 商户ID，须与父角色一致
	ParentId   int    `json:"parent_id"`   // 上级角色ID
	Parent     string `json:"parent"`      // 上级角色名称（冗余）
	RoleName   string `json:"role_name"`   // 角色名称
	RoleData   string `json:"role_data"`   // 权限树 JSON
	Memo       string `json:"memo"`        // 备注
	State      int    `json:"state"`       // 状态,1启用,2封禁
}

type AdminRoleCreateResp struct {
}

type AdminRoleUpdateReq struct {
	Id         int     `json:"id"`                    // 角色业务ID
	MerchantId *int    `json:"merchant_id,omitempty"` // 不传则保持原值；不可跨商户改挂
	RoleName   *string `json:"role_name,omitempty"`
	RoleData   *string `json:"role_data,omitempty"`
	Memo       *string `json:"memo,omitempty"`
	State      *int    `json:"state,omitempty"`
}

type AdminRoleUpdateResp struct {
}

type AdminRoleDeleteReq struct {
	Id int `json:"id"` // 角色业务ID
}

type AdminRoleDeleteResp struct {
}

type AdminUserListReq struct {
	MerchantIds    []int   `json:"merchant_ids" sql:"merchant_id in ?"`
	Account        *string `json:"account" sql:"account = ?"`              // 账号
	RoleId         *int    `json:"role_id" sql:"role_id = ?"`              // 角色ID
	LoginStartTime *string `json:"login_start_time" sql:"login_time >= ?"` // 开始时间
	LoginEndTime   *string `json:"login_end_time" sql:"login_time < ?"`    // 结束时间
}

type AdminUserListResp struct {
	Data []gdbmodel.XAdminUser `json:"data"` // 数据列表
}

type AdminUserCreateReq struct {
	MerchantId int    `json:"merchant_id"`        // 商户ID
	Account    string `json:"account"`            // 账号
	Password   string `json:"password,omitempty"` // 密码
	RoleId     int    `json:"role_id"`            // 角色ID
	RoleName   string `json:"role_name"`          // 角色名称
	State      int    `json:"state"`              // 状态,1启用,2禁用
	Memo       string `json:"memo,omitempty"`     // 备注
}

type AdminUserCreateResp struct {
	QRCode string `json:"qr_code"` // 验证器二维码链接
	Secret string `json:"secret"`  // 验证器密钥
}

type AdminUserUpdateReq struct {
	MerchantId *int    `json:"merchant_id,omitempty"` // 所属商户ID，不传则保持原值
	RoleId     *int    `json:"role_id,omitempty"`     // 角色ID，不传则保持原值
	RoleName   *string `json:"role_name,omitempty"`   // 角色名称，以所选角色的实际名称为准
	Id         int     `json:"id"`                    // 用户Id
	Password   *string `json:"password,omitempty"`    // 密码
	Memo       *string `json:"memo,omitempty"`        // 备注
	State      *int    `json:"state,omitempty"`       // 状态,1启用,2禁用
}

type AdminUserUpdateResp struct {
}

type AdminUserDeleteReq struct {
	Id int `json:"id"` // 用户Id
}

type AdminUserDeleteResp struct {
}

type AdminUserChangeVerifySecretExReq struct {
	Id int `json:"id"` // 用户Id
}

type AdminUserChangeVerifySecretExResp struct {
	QRCode string `json:"qr_code"` // 验证器二维码链接
	Secret string `json:"secret"`  // 验证器密钥
}
