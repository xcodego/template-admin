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
	MerchantIds []int   `json:"merchant_ids" sql:"merchant_id in ?"`
	Account     *string `json:"account" sql:"account = ?"` // 账号
	RoleId      *int    `json:"role_id" sql:"role_id = ?"` // 角色ID
}

// AdminUserListItem 账号列表项；附带角色上级 id，供前端按角色树展示。
type AdminUserListItem struct {
	gdbmodel.XAdminUser
	RoleParentID int32 `json:"role_parent_id"` // 所属角色的 parent_id，根角色为 0
}

type AdminUserListResp struct {
	Data []AdminUserListItem `json:"data"` // 数据列表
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

type AdminUserProfileReq struct {
}

type AdminUserProfileResp struct {
	UserId     int       `json:"user_id"`
	Account    string    `json:"account"`
	MerchantId int       `json:"merchant_id"`
	RoleId     int       `json:"role_id"`
	RoleName   string    `json:"role_name"`
	State      int       `json:"state"`
	Memo       string    `json:"memo"`
	LoginIp    string    `json:"login_ip"`
	LoginTime  time.Time `json:"login_time"`
	LoginCount int       `json:"login_count"`
	CreateTime time.Time `json:"create_time"`
}

type AdminUserChangePasswordReq struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type AdminUserChangePasswordResp struct {
}

type AdminUserChangeVerifySecretReq struct {
}

type AdminUserChangeVerifySecretResp struct {
	QRCode string `json:"qr_code"`
	Secret string `json:"secret"`
}

type AdminLogListReq struct {
	MerchantId *int    `json:"merchant_id" sql:"merchant_id = ?"`
	Account    *string `json:"account" sql:"account = ?"`         // 管理员账号
	ReqPath    *string `json:"req_path" sql:"req_path LIKE ?"`    // 请求路径，模糊匹配
	StartTime  *string `json:"start_time" sql:"create_time >= ?"` // 开始时间（含）
	EndTime    *string `json:"end_time" sql:"create_time < ?"`    // 结束时间（不含）
	Page       int     `json:"page"`                              // 页码，从 1 起
	PageSize   int     `json:"page_size"`                         // 每页条数
}

type AdminLogListResp struct {
	Data  []gdbmodel.XAdminLog `json:"data"`  // 数据列表
	Total int64                `json:"total"` // 总条数
}

type MerchantListReq struct {
	MerchantName *string `json:"merchant_name" sql:"merchant_name LIKE ?"` // 商户名称，模糊匹配
	State        *int    `json:"state" sql:"state = ?"`                   // 状态,1启用,2禁用
}

type MerchantListResp struct {
	Data []gdbmodel.XMerchant `json:"data"` // 商户列表
}

type MerchantCreateReq struct {
	MerchantName string `json:"merchant_name"`        // 商户名称
	State        int    `json:"state"`                // 状态,1启用,2禁用
	Memo         string `json:"memo,omitempty"`       // 备注
	Account      string `json:"account"`              // 商户超管账号
	Password     string `json:"password,omitempty"`   // 商户超管密码
}

type MerchantCreateResp struct {
	MerchantId int    `json:"merchant_id"` // 商户ID
	QRCode     string `json:"qr_code"`     // 超管验证器二维码链接
	Secret     string `json:"secret"`      // 超管验证器密钥
}

type MerchantUpdateReq struct {
	MerchantId   int     `json:"merchant_id"`             // 商户ID
	MerchantName *string `json:"merchant_name,omitempty"` // 商户名称
	State        *int    `json:"state,omitempty"`         // 状态,1启用,2禁用
	Memo         *string `json:"memo,omitempty"`          // 备注
}

type MerchantUpdateResp struct {
}

type MerchantDeleteReq struct {
	MerchantId int `json:"merchant_id"` // 商户ID
}

type MerchantDeleteResp struct {
}
