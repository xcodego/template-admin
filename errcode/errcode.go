package errcode

import "github.com/xcodego/shark/sharkerror"

var (
	// 0–4 与前端约定：3 触发重新登录，4 仅提示权限不足不踢会话。
	Success          = &sharkerror.Error{Code: 0, Msg: "成功"}
	UnKnownError     = &sharkerror.Error{Code: 1, Msg: "未知错误"}
	InvalidParams    = &sharkerror.Error{Code: 2, Msg: "参数错误"}
	UnAuthorized     = &sharkerror.Error{Code: 3, Msg: "权限检查失败"}
	PermissionDenied = &sharkerror.Error{Code: 4, Msg: "权限不足"}

	// 业务错误从 10001 起，避免与通用码冲突。
	UserNotFound     = &sharkerror.Error{Code: 10001, Msg: "用户不存在"}
	PasswordError    = &sharkerror.Error{Code: 10002, Msg: "密码错误"}
	RoleNotFound     = &sharkerror.Error{Code: 10003, Msg: "角色不存在"}
	UserDisabled     = &sharkerror.Error{Code: 10004, Msg: "用户已被禁用"}
	VerifyCodeError  = &sharkerror.Error{Code: 10005, Msg: "验证码错误"}
	MerchantNotFound     = &sharkerror.Error{Code: 10006, Msg: "商户不存在"}
	MerchantDisabled     = &sharkerror.Error{Code: 10007, Msg: "商户已被禁用"}
	IllegalOperation     = &sharkerror.Error{Code: 10008, Msg: "非法操作"}
	AccountAlreadyExists = &sharkerror.Error{Code: 10010, Msg: "账号已存在"}
	RoleDisabled         = &sharkerror.Error{Code: 10012, Msg: "角色已被禁用"}
	RoleAlreadyExists    = &sharkerror.Error{Code: 10013, Msg: "角色已存在"}
	RoleHasChildren      = &sharkerror.Error{Code: 10014, Msg: "角色下仍有子角色"}
	RoleInUse            = &sharkerror.Error{Code: 10015, Msg: "角色下仍有账号"}
	MerchantAlreadyExists = &sharkerror.Error{Code: 10016, Msg: "商户已存在"}
)
