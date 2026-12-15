package appService

type OptionItem struct {
	Key   any    `json:"key"`
	Value string `json:"value"`
}

type OptionsReq struct {
}

type OptionsResp struct {
	VerifyApis         []string     `json:"verify_apis"`          // 需要谷歌验证码的接口路径
	Merchants          []OptionItem `json:"merchants"`            // 商户列表
	StateDisableEnable []OptionItem `json:"state_disableenable"`  // 启用/禁用
	// MerchantFullAuth 商户侧权限上限，编辑商户根角色时用，避免套用总后台树（含商户管理）。
	MerchantFullAuth string `json:"merchant_full_auth"`
}
