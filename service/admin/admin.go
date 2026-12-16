package adminService

import (
	"app/gconst"
	"app/gdbmodel"
	"context"
	"errors"
	"sort"
	"strings"
	"template-admin/errcode"
	"template-admin/repo"
	"template-admin/server"
	"template-admin/svc"
	"time"

	"github.com/bytedance/sonic"
	"github.com/xcodego/shark/sharkauth"
	"github.com/xcodego/shark/sharkdb"
	"github.com/xcodego/shark/sharkjson"
	"github.com/xcodego/shark/sharksql"
	"github.com/xcodego/shark/sharkutils"
	"github.com/xcodego/shark/sharkverify"
	"gorm.io/gorm"
)

type AdminService struct {
	svc  *svc.Context
	repo *repo.Repo
}

func NewAdminService(svc *svc.Context, repo *repo.Repo) *AdminService {
	return &AdminService{svc: svc, repo: repo}
}

// codegen:deletable
// AdminUserLogin 校验账号后签发会话；同时返回 Token 供 handler 写入上下文（如写操作日志）。
func (s *AdminService) AdminUserLogin(ctx context.Context, req *AdminUserLoginReq) (*AdminUserLoginResp, *svc.Token, error) {
	if req.Account == "" || req.Password == "" {
		return nil, nil, errcode.InvalidParams.WithData("账号或密码不能为空")
	}
	verifyCode, _ := ctx.Value(gconst.VerifyCode).(string)

	var user gdbmodel.XAdminUser
	err := s.svc.Db.Where(sharksql.Eq(gconst.Account, req.Account)).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, errcode.UserNotFound
	}
	if err != nil {
		return nil, nil, errcode.UnKnownError.WithData(err.Error())
	}
	if user.State != gconst.StateEnable {
		return nil, nil, errcode.UserDisabled
	}
	if !sharkutils.BcryptCheck(user.Password, req.Password) {
		return nil, nil, errcode.PasswordError
	}
	// 登录必须带 Verify-Code；非生产只校验是否填写，生产且已绑定秘钥时再验 TOTP。
	if verifyCode == "" {
		return nil, nil, errcode.VerifyCodeError.WithData("未填写验证码")
	}
	if user.VerifySecret != "" && s.svc.Env == gconst.Prod && !sharkverify.VerifyCode(user.VerifySecret, verifyCode) {
		return nil, nil, errcode.VerifyCodeError.WithData("验证码错误")
	}

	var role gdbmodel.XAdminRole
	err = s.svc.Db.Where(sharksql.Eq(gconst.MerchantId, user.MerchantID)).
		Where(sharksql.Eq(gconst.RoleName, user.RoleName)).
		Take(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, errcode.RoleNotFound
	}
	if err != nil {
		return nil, nil, errcode.UnKnownError.WithData(err.Error())
	}
	if role.State != int32(gconst.StateEnable) {
		return nil, nil, errcode.RoleDisabled
	}

	// 以角色表为准回填 role_id，避免鉴权 Redis key 使用到历史遗留的 0。
	roleID := int(role.ID)
	if int(user.RoleID) != roleID {
		_ = s.svc.Db.Table(gconst.XAdminUser).
			Where(sharksql.Eq(gconst.Id, user.ID)).
			Update(gconst.RoleId, roleID).Error
		user.RoleID = int32(roleID)
	}

	// 商户账号额外校验商户状态，避免禁用商户下账号仍可登录。
	if user.MerchantID != gconst.AdminMerchantId {
		var merchant gdbmodel.XMerchant
		err = s.svc.Db.Table(gconst.XMerchant).Where(sharksql.Eq(gconst.Id, user.MerchantID)).Take(&merchant).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errcode.MerchantNotFound
		}
		if err != nil {
			return nil, nil, errcode.UnKnownError.WithData(err.Error())
		}
		if merchant.State != gconst.StateEnable {
			return nil, nil, errcode.MerchantDisabled
		}
	}

	token := svc.NewToken(int(user.ID))
	token.Account = user.Account
	token.MerchantId = int(user.MerchantID)
	token.RoleId = roleID
	token.VerifySecret = user.VerifySecret
	if err := token.Save(s.svc); err != nil {
		return nil, nil, errcode.UnKnownError.WithData(err.Error())
	}

	ip, _ := ctx.Value(gconst.Ip).(string)
	loginTime := time.Now()
	err = s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, user.ID)).Updates(map[string]any{
		gconst.LoginIp:    ip,
		gconst.LoginTime:  loginTime,
		gconst.LoginCount: gorm.Expr(sharksql.Add(gconst.LoginCount, 1)),
	}).Error
	if err != nil {
		return nil, nil, errcode.UnKnownError.WithData(err.Error())
	}

	return &AdminUserLoginResp{
		Token:      token.Token,
		UserId:     token.UserId,
		Account:    token.Account,
		MerchantId: token.MerchantId,
		RoleId:     token.RoleId,
		RoleName:   user.RoleName,
		LoginTime:  loginTime,
		LoginIp:    ip,
		LoginCount: int(user.LoginCount) + 1,
	}, token, nil
}

// codegen:deletable
func (s *AdminService) AdminUserLogout(ctx context.Context, req *AdminUserLogoutReq) (*AdminUserLogoutResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	if err := token.Delete(s.svc); err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	return &AdminUserLogoutResp{}, nil
}

// codegen:deletable
// AdminUserProfile 返回当前登录账号资料，供首页展示。
func (s *AdminService) AdminUserProfile(ctx context.Context, req *AdminUserProfileReq) (*AdminUserProfileResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	var user gdbmodel.XAdminUser
	err := s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, token.UserId)).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.UserNotFound
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	return &AdminUserProfileResp{
		UserId:     int(user.ID),
		Account:    user.Account,
		MerchantId: int(user.MerchantID),
		RoleId:     int(user.RoleID),
		RoleName:   user.RoleName,
		State:      int(user.State),
		Memo:       user.Memo,
		LoginIp:    user.LoginIP,
		LoginTime:  user.LoginTime,
		LoginCount: int(user.LoginCount),
		CreateTime: user.CreateTime,
	}, nil
}

// codegen:deletable
// AdminUserChangePassword 修改当前登录账号密码，成功后清会话强制重登。
func (s *AdminService) AdminUserChangePassword(ctx context.Context, req *AdminUserChangePasswordReq) (*AdminUserChangePasswordResp, error) {
	if req.OldPassword == "" || req.NewPassword == "" {
		return nil, errcode.InvalidParams.WithData("旧密码和新密码不能为空")
	}
	if req.OldPassword == req.NewPassword {
		return nil, errcode.InvalidParams.WithData("新密码不能与旧密码相同")
	}
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	var user gdbmodel.XAdminUser
	err := s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, token.UserId)).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.UserNotFound
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	if !sharkutils.BcryptCheck(user.Password, req.OldPassword) {
		return nil, errcode.PasswordError.WithData("旧密码错误")
	}
	err = s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, token.UserId)).
		Update(gconst.Password, sharkutils.BcryptHash(req.NewPassword)).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	_ = token.Delete(s.svc)
	return &AdminUserChangePasswordResp{}, nil
}

// codegen:deletable
// AdminUserChangeVerifySecret 重置当前登录账号谷歌秘钥，成功后清会话。
func (s *AdminService) AdminUserChangeVerifySecret(ctx context.Context, req *AdminUserChangeVerifySecretReq) (*AdminUserChangeVerifySecretResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	var user gdbmodel.XAdminUser
	err := s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, token.UserId)).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.UserNotFound
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	secret, qrcode := sharkverify.NewSecret("验证码", user.Account)
	err = s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, token.UserId)).
		Update(gconst.VerifySecret, secret).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	_ = token.Delete(s.svc)
	return &AdminUserChangeVerifySecretResp{QRCode: qrcode, Secret: secret}, nil
}

// codegen:deletable
func (s *AdminService) AdminUserAuth(ctx context.Context, req *AdminUserAuthReq) (*AdminUserAuthResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	var value string
	err := s.svc.Db.Table(gconst.XAdminRole).
		Where(sharksql.Eq(gconst.MerchantId, token.MerchantId)).
		Where(sharksql.Eq(gconst.Id, token.RoleId)).
		Pluck(gconst.RoleData, &value).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	result := &AdminUserAuthResp{
		RoleData: make([]*sharkauth.AuthNode, 0),
	}
	if value == "" {
		return result, nil
	}
	if err = sonic.Unmarshal([]byte(value), &result.RoleData); err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	return result, nil
}

// getRoleChildren BFS 收集本商户下所有下级角色 id，用于限制只能管理下级账号。
func (s *AdminService) getRoleChildren(merchantId int, roleId int) []int {
	roleIds := []int{}
	parents := []int{roleId}
	for len(parents) > 0 {
		var children []gdbmodel.XAdminRole
		err := s.svc.Db.Table(gconst.XAdminRole).
			Where(sharksql.Eq(gconst.MerchantId, merchantId)).
			Where(sharksql.In(gconst.ParentId, parents)).
			Find(&children).Error
		if err != nil {
			return roleIds
		}
		parents = parents[:0]
		for _, child := range children {
			id := int(child.ID)
			roleIds = append(roleIds, id)
			parents = append(parents, id)
		}
	}
	return roleIds
}

// codegen:deletable
// AdminRoleOptions 下拉选项与列表可见范围一致：自己+下级；仅平台超管可读商户角色。
func (s *AdminService) AdminRoleOptions(ctx context.Context, req *AdminRoleOptionsReq) (*AdminRoleOptionsResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	req.MerchantId = s.svc.TrimMerchantId(token.MerchantId, req.MerchantId)

	var roles []gdbmodel.XAdminRole
	roleIds := s.getRoleChildren(token.MerchantId, token.RoleId)
	if len(roleIds) > 0 {
		db := sharkdb.NewTableWithReq(s.svc.Db.Table(gconst.XAdminRole), req).In(gconst.Id, roleIds)
		err := db.Gorm().Find(&roles).Error
		if err != nil {
			return nil, errcode.UnKnownError.WithData(err.Error())
		}
	}
	var self gdbmodel.XAdminRole
	err := s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.Id, token.RoleId)).Take(&self).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	roles = append(roles, self)

	merchantRoles := []gdbmodel.XAdminRole{}
	// 仅平台超管可读商户角色；总后台其他账号即便权限相同也不可见。
	// 商户根角色 parent_id=0，列表中与超管并列，不挂在超管下级。
	if s.isPlatformSuperAdmin(token) {
		db := sharkdb.NewTableWithReq(s.svc.Db.Table(gconst.XAdminRole), req).Ne(gconst.MerchantId, gconst.AdminMerchantId)
		err := db.Gorm().Find(&merchantRoles).Error
		if err != nil {
			return nil, errcode.UnKnownError.WithData(err.Error())
		}
	}

	resp := &AdminRoleOptionsResp{Data: make([]RoleOptionItem, 0)}
	appendRole := func(role gdbmodel.XAdminRole) {
		if role.State != int32(gconst.StateEnable) {
			return
		}
		if req.MerchantId != nil && *req.MerchantId != int(role.MerchantID) {
			return
		}
		resp.Data = append(resp.Data, RoleOptionItem{
			RoleId:   int(role.ID),
			ParentId: int(role.ParentID),
			Parent:   role.Parent,
			RoleName: role.RoleName,
			State:    int(role.State),
		})
	}
	for _, role := range roles {
		appendRole(role)
	}
	for _, role := range merchantRoles {
		appendRole(role)
	}
	return resp, nil
}

// getRoleSubtree 返回以 roleId 为根的子树 id（含自身），限定同商户。
func (s *AdminService) getRoleSubtree(merchantId int, roleId int) []int {
	return append([]int{roleId}, s.getRoleChildren(merchantId, roleId)...)
}

func (s *AdminService) kickUsersByRoleId(roleId int) {
	var users []gdbmodel.XAdminUser
	err := s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.RoleId, roleId)).Find(&users).Error
	if err != nil {
		return
	}
	for _, user := range users {
		_ = svc.DeleteToken(s.svc, int(user.ID))
	}
}

// codegen:deletable
// AdminRoleList 按角色管理规则返回可见角色：自己+下级；仅平台超管附加全部商户角色（商户根与超管并列）。
func (s *AdminService) AdminRoleList(ctx context.Context, req *AdminRoleListReq) (*AdminRoleListResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	req.MerchantIds = s.svc.TrimMerchantIds(token.MerchantId, req.MerchantIds)

	roles := []gdbmodel.XAdminRole{}
	if req.RoleId != nil && *req.RoleId > 0 {
		var root gdbmodel.XAdminRole
		err := s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.Id, *req.RoleId)).Take(&root).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.RoleNotFound
		}
		if err != nil {
			return nil, errcode.UnKnownError.WithData(err.Error())
		}
		children := s.getRoleChildren(token.MerchantId, token.RoleId)
		// 查自己或下级子树；仅平台超管可查其他商户角色子树。
		if int(root.MerchantID) == token.MerchantId {
			if int(root.ID) != token.RoleId && !containsInt(children, int(root.ID)) {
				return nil, errcode.IllegalOperation.WithData("只能查看自己或下级角色")
			}
		} else if !s.isPlatformSuperAdmin(token) {
			return nil, errcode.IllegalOperation.WithData("只能查看本商户角色")
		}
		subtreeIds := s.getRoleSubtree(int(root.MerchantID), int(root.ID))
		err = s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.In(gconst.Id, subtreeIds)).Find(&roles).Error
		if err != nil {
			return nil, errcode.UnKnownError.WithData(err.Error())
		}
	} else {
		roleIds := s.getRoleSubtree(token.MerchantId, token.RoleId)
		if len(roleIds) > 0 {
			var own []gdbmodel.XAdminRole
			err := s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.In(gconst.Id, roleIds)).Find(&own).Error
			if err != nil {
				return nil, errcode.UnKnownError.WithData(err.Error())
			}
			roles = append(roles, own...)
		}
		// 仅平台超管附加全部商户角色；商户超管因 parent_id=0 与超管并列展示，并非超管下级。
		if s.isPlatformSuperAdmin(token) {
			var merchantRoles []gdbmodel.XAdminRole
			err := s.svc.Db.Table(gconst.XAdminRole).
				Where(sharksql.Neq(gconst.MerchantId, gconst.AdminMerchantId)).
				Find(&merchantRoles).Error
			if err != nil {
				return nil, errcode.UnKnownError.WithData(err.Error())
			}
			roles = append(roles, merchantRoles...)
		}
	}

	unique := make(map[int64]gdbmodel.XAdminRole, len(roles))
	for _, role := range roles {
		unique[role.ID] = role
	}
	resp := &AdminRoleListResp{Data: make([]gdbmodel.XAdminRole, 0, len(unique))}
	for _, role := range unique {
		if len(req.MerchantIds) > 0 && !containsInt(req.MerchantIds, int(role.MerchantID)) {
			continue
		}
		resp.Data = append(resp.Data, role)
	}
	sort.Slice(resp.Data, func(i, j int) bool {
		return resp.Data[i].CreateTime.After(resp.Data[j].CreateTime)
	})
	return resp, nil
}

// codegen:deletable
func (s *AdminService) AdminRoleCreate(ctx context.Context, req *AdminRoleCreateReq) (*AdminRoleCreateResp, error) {
	if req.ParentId <= 0 {
		return nil, errcode.InvalidParams.WithData("上级角色不能为空")
	}
	if req.RoleName == "" {
		return nil, errcode.InvalidParams.WithData("角色名称不能为空")
	}
	if req.State != gconst.StateEnable && req.State != gconst.StateDisable {
		return nil, errcode.InvalidParams.WithData("状态无效")
	}

	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	if token.MerchantId != gconst.AdminMerchantId {
		req.MerchantId = token.MerchantId
	}
	if req.MerchantId <= 0 {
		return nil, errcode.InvalidParams.WithData("商户ID不能为空")
	}

	var parent gdbmodel.XAdminRole
	err := s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.Id, req.ParentId)).Take(&parent).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.RoleNotFound.WithData("上级角色不存在")
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	if parent.State != int32(gconst.StateEnable) {
		return nil, errcode.RoleDisabled.WithData("上级角色已禁用")
	}
	if int(parent.MerchantID) != req.MerchantId {
		return nil, errcode.IllegalOperation.WithData("上级角色不属于该商户")
	}

	children := s.getRoleChildren(token.MerchantId, token.RoleId)
	if err := validateRoleParentScope(token, children, int(parent.MerchantID), req.ParentId, s.isPlatformSuperAdmin(token)); err != nil {
		return nil, err
	}

	roleData, err := pruneRoleDataJSON(parent.RoleData, req.RoleData)
	if err != nil {
		return nil, err
	}
	// 商户角色再按商户全量树封顶，防止父角色误带总后台独有节点后向下扩散。
	if req.MerchantId != gconst.AdminMerchantId {
		roleData, err = pruneRoleDataJSON(server.MerchantFullAuth, roleData)
		if err != nil {
			return nil, err
		}
	}
	parentName := parent.RoleName
	if req.Parent != "" {
		parentName = req.Parent
	}

	roleID := sharkutils.RandNum(100000, 999999)
	err = s.svc.Db.Table(gconst.XAdminRole).Create(map[string]any{
		gconst.Id:         roleID,
		gconst.MerchantId: req.MerchantId,
		gconst.ParentId:   req.ParentId,
		gconst.Parent:     parentName,
		gconst.RoleName:   req.RoleName,
		gconst.RoleData:   roleData,
		gconst.Memo:       req.Memo,
		gconst.State:      req.State,
	}).Error
	if sharksql.IsDuplicateKeyError(err) {
		return nil, errcode.RoleAlreadyExists
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	if syncErr := svc.SyncRoleAuthToRedis(s.svc, req.MerchantId, roleID, roleData); syncErr != nil {
		return nil, errcode.UnKnownError.WithData("角色已创建，但权限同步失败，请重试").WithErr(syncErr)
	}
	return &AdminRoleCreateResp{}, nil
}

// codegen:deletable
func (s *AdminService) AdminRoleUpdate(ctx context.Context, req *AdminRoleUpdateReq) (*AdminRoleUpdateResp, error) {
	if req.Id <= 0 {
		return nil, errcode.InvalidParams.WithData("角色Id不能为空")
	}
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	if req.Id == token.RoleId {
		return nil, errcode.IllegalOperation.WithData("不能修改自己的角色")
	}

	var role gdbmodel.XAdminRole
	err := s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.Id, req.Id)).Take(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.RoleNotFound
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	// 平台超级管理员权限由启动时全量树覆盖，禁止任何编辑。
	if role.RoleName == platformSuperAdminRoleName && int(role.MerchantID) == gconst.AdminMerchantId {
		return nil, errcode.IllegalOperation.WithData("不能修改超级管理员")
	}

	children := s.getRoleChildren(token.MerchantId, token.RoleId)
	if err := validateRoleManageScope(token, children, int(role.MerchantID), int(role.ID), "修改", s.isPlatformSuperAdmin(token)); err != nil {
		return nil, err
	}
	if req.MerchantId != nil && *req.MerchantId != int(role.MerchantID) {
		return nil, errcode.IllegalOperation.WithData("不能修改角色所属商户")
	}
	if req.State != nil && *req.State != gconst.StateEnable && *req.State != gconst.StateDisable {
		return nil, errcode.InvalidParams.WithData("状态无效")
	}

	data := sharksql.ToUpdateData(req)
	if data == nil {
		data = map[string]any{}
	}
	delete(data, gconst.MerchantId)
	delete(data, "id")

	if req.RoleData != nil {
		var roleData string
		// 根角色无上级（商户超管 parent_id=0 与超管并列）。
		if role.ParentID == 0 {
			if int(role.MerchantID) != gconst.AdminMerchantId {
				// 商户根角色必须以商户全量树为上限，不能套用总后台树（含「商户管理」）。
				pruned, pruneErr := pruneRoleDataJSON(server.MerchantFullAuth, *req.RoleData)
				if pruneErr != nil {
					return nil, pruneErr
				}
				roleData = pruned
			} else {
				var childTree []*sharkauth.AuthNode
				if *req.RoleData != "" {
					if err := sonic.Unmarshal([]byte(*req.RoleData), &childTree); err != nil {
						return nil, errcode.InvalidParams.WithData("角色权限数据无效")
					}
				}
				roleData = sharkjson.ToJsonString(sharkauth.PruneAuth(childTree))
			}
		} else {
			var parent gdbmodel.XAdminRole
			err = s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.Id, role.ParentID)).Take(&parent).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errcode.RoleNotFound.WithData("上级角色不存在")
			}
			if err != nil {
				return nil, errcode.UnKnownError.WithData(err.Error())
			}
			pruned, pruneErr := pruneRoleDataJSON(parent.RoleData, *req.RoleData)
			if pruneErr != nil {
				return nil, pruneErr
			}
			roleData = pruned
			if int(role.MerchantID) != gconst.AdminMerchantId {
				roleData, pruneErr = pruneRoleDataJSON(server.MerchantFullAuth, roleData)
				if pruneErr != nil {
					return nil, pruneErr
				}
			}
		}
		data[gconst.RoleData] = roleData
	}
	if len(data) == 0 {
		return &AdminRoleUpdateResp{}, nil
	}

	rename := ""
	if req.RoleName != nil && *req.RoleName != "" && *req.RoleName != role.RoleName {
		rename = *req.RoleName
	}

	err = s.svc.Db.Transaction(func(tx *gorm.DB) error {
		// 改名时同步子角色 parent 冗余字段与账号 role_name，避免列表/鉴权展示滞后。
		if rename != "" {
			if err := tx.Table(gconst.XAdminRole).
				Where(sharksql.Eq(gconst.ParentId, req.Id)).
				Update(gconst.Parent, rename).Error; err != nil {
				return err
			}
			if err := tx.Table(gconst.XAdminUser).
				Where(sharksql.Eq(gconst.RoleId, req.Id)).
				Update(gconst.RoleName, rename).Error; err != nil {
				return err
			}
		}
		return tx.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.Id, req.Id)).Updates(data).Error
	})
	if sharksql.IsDuplicateKeyError(err) {
		return nil, errcode.RoleAlreadyExists
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}

	if roleDataRaw, ok := data[gconst.RoleData]; ok {
		if roleDataStr, ok := roleDataRaw.(string); ok {
			if syncErr := svc.SyncRoleAuthToRedis(s.svc, int(role.MerchantID), req.Id, roleDataStr); syncErr != nil {
				return nil, errcode.UnKnownError.WithData("角色已更新，但权限同步失败，请重试").WithErr(syncErr)
			}
		}
	} else if req.State != nil {
		// 状态变更不改权限树，仍用库内最新 role_data 覆盖 Redis，避免旧字段残留语义不清。
		if syncErr := svc.SyncRoleAuthToRedis(s.svc, int(role.MerchantID), req.Id, role.RoleData); syncErr != nil {
			return nil, errcode.UnKnownError.WithData("角色已更新，但权限同步失败，请重试").WithErr(syncErr)
		}
	}

	if req.RoleData != nil || req.State != nil || rename != "" {
		s.kickUsersByRoleId(req.Id)
	}
	return &AdminRoleUpdateResp{}, nil
}

// codegen:deletable
func (s *AdminService) AdminRoleDelete(ctx context.Context, req *AdminRoleDeleteReq) (*AdminRoleDeleteResp, error) {
	if req.Id <= 0 {
		return nil, errcode.InvalidParams.WithData("角色Id不能为空")
	}
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	if req.Id == token.RoleId {
		return nil, errcode.IllegalOperation.WithData("不能删除自己的角色")
	}

	var role gdbmodel.XAdminRole
	err := s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.Id, req.Id)).Take(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.RoleNotFound
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	if role.Parent == "" || role.ParentID == 0 {
		return nil, errcode.IllegalOperation.WithData("不能删除根角色")
	}
	if role.RoleName == platformSuperAdminRoleName && int(role.MerchantID) == gconst.AdminMerchantId {
		return nil, errcode.IllegalOperation.WithData("不能删除超级管理员")
	}

	children := s.getRoleChildren(token.MerchantId, token.RoleId)
	if err := validateRoleManageScope(token, children, int(role.MerchantID), int(role.ID), "删除", s.isPlatformSuperAdmin(token)); err != nil {
		return nil, err
	}

	var childCount int64
	err = s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.ParentId, req.Id)).Count(&childCount).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	if childCount > 0 {
		return nil, errcode.RoleHasChildren
	}

	var userCount int64
	err = s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.RoleId, req.Id)).Count(&userCount).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	if userCount > 0 {
		return nil, errcode.RoleInUse
	}

	err = s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.Id, req.Id)).Delete(nil).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	_ = svc.DeleteRoleAuthFromRedis(s.svc, int(role.MerchantID), req.Id)
	return &AdminRoleDeleteResp{}, nil
}

// codegen:deletable
// AdminUserList 可见范围与角色一致：自己角色+下级角色下的账号；仅平台超管附加全部商户账号。
func (s *AdminService) AdminUserList(ctx context.Context, req *AdminUserListReq) (*AdminUserListResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	req.MerchantIds = s.svc.TrimMerchantIds(token.MerchantId, req.MerchantIds)

	users := []gdbmodel.XAdminUser{}
	// 与角色列表相同：自身角色子树（含自己），不含平级/上级。
	roleIds := s.getRoleSubtree(token.MerchantId, token.RoleId)
	if len(roleIds) > 0 {
		var own []gdbmodel.XAdminUser
		db := sharkdb.NewTableWithReq(s.svc.Db.Table(gconst.XAdminUser), req).In(gconst.RoleId, roleIds)
		err := db.Gorm().Find(&own).Error
		if err != nil {
			return nil, errcode.UnKnownError.WithData(err.Error())
		}
		users = append(users, own...)
	}
	// 与角色可见性一致：仅平台超管可读其他商户账号。
	if s.isPlatformSuperAdmin(token) {
		var merchantUsers []gdbmodel.XAdminUser
		db := sharkdb.NewTableWithReq(s.svc.Db.Table(gconst.XAdminUser), req).Ne(gconst.MerchantId, gconst.AdminMerchantId)
		err := db.Gorm().Find(&merchantUsers).Error
		if err != nil {
			return nil, errcode.UnKnownError.WithData(err.Error())
		}
		users = append(users, merchantUsers...)
	}

	uniqueUsers := make(map[int64]gdbmodel.XAdminUser)
	for _, user := range users {
		uniqueUsers[user.ID] = user
	}
	users = make([]gdbmodel.XAdminUser, 0, len(uniqueUsers))
	for _, user := range uniqueUsers {
		users = append(users, user)
	}
	sort.Slice(users, func(i, j int) bool {
		return users[i].CreateTime.After(users[j].CreateTime)
	})

	roleParentByID := map[int64]int32{}
	if len(users) > 0 {
		roleIDSet := make([]int, 0)
		seenRole := map[int]struct{}{}
		for _, user := range users {
			rid := int(user.RoleID)
			if rid <= 0 {
				continue
			}
			if _, ok := seenRole[rid]; ok {
				continue
			}
			seenRole[rid] = struct{}{}
			roleIDSet = append(roleIDSet, rid)
		}
		if len(roleIDSet) > 0 {
			var roles []gdbmodel.XAdminRole
			err := s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.In(gconst.Id, roleIDSet)).Find(&roles).Error
			if err != nil {
				return nil, errcode.UnKnownError.WithData(err.Error())
			}
			for _, role := range roles {
				roleParentByID[role.ID] = role.ParentID
			}
		}
	}

	resp := AdminUserListResp{Data: make([]AdminUserListItem, 0)}
	for _, user := range users {
		if len(req.MerchantIds) > 0 && !containsInt(req.MerchantIds, int(user.MerchantID)) {
			continue
		}
		if req.Account != nil && user.Account != *req.Account {
			continue
		}
		user.Password = ""
		user.VerifySecret = ""
		resp.Data = append(resp.Data, AdminUserListItem{
			XAdminUser:   user,
			RoleParentID: roleParentByID[int64(user.RoleID)],
		})
	}
	return &resp, nil
}

// codegen:deletable
func (s *AdminService) AdminUserCreate(ctx context.Context, req *AdminUserCreateReq) (*AdminUserCreateResp, error) {
	if req.MerchantId == 0 {
		return nil, errcode.InvalidParams.WithData("商户ID不能为空")
	}
	if req.Account == "" {
		return nil, errcode.InvalidParams.WithData("账号不能为空")
	}
	if req.Password == "" {
		return nil, errcode.InvalidParams.WithData("密码不能为空")
	}
	if req.RoleId == 0 {
		return nil, errcode.InvalidParams.WithData("角色ID不能为空")
	}
	if req.RoleName == "" {
		return nil, errcode.InvalidParams.WithData("角色不能为空")
	}

	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	if token.MerchantId != gconst.AdminMerchantId {
		req.MerchantId = token.MerchantId
	}

	roleIds := s.getRoleChildren(token.MerchantId, token.RoleId)
	isSuperAdmin := s.isPlatformSuperAdmin(token)
	var role gdbmodel.XAdminRole
	err := s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.Id, req.RoleId)).Take(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.RoleNotFound
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	if role.State != int32(gconst.StateEnable) {
		return nil, errcode.RoleDisabled.WithData("角色已禁用")
	}
	if role.MerchantID != int32(req.MerchantId) {
		return nil, errcode.IllegalOperation.WithData("角色不属于该商户")
	}
	if err := validateAdminUserScope(token, roleIds, req.MerchantId, req.RoleId, "添加", isSuperAdmin); err != nil {
		return nil, err
	}

	secret, qrcode := sharkverify.NewSecret("验证码", req.Account)
	err = s.svc.Db.Table(gconst.XAdminUser).Create(map[string]any{
		gconst.Id:           sharkutils.RandNum(100000, 999999),
		gconst.MerchantId:   req.MerchantId,
		gconst.Account:      req.Account,
		gconst.Password:     sharkutils.BcryptHash(req.Password),
		gconst.RoleId:       req.RoleId,
		gconst.RoleName:     role.RoleName,
		gconst.State:        req.State,
		gconst.Memo:         req.Memo,
		gconst.VerifySecret: secret,
	}).Error
	if sharksql.IsDuplicateKeyError(err) {
		return nil, errcode.AccountAlreadyExists
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	return &AdminUserCreateResp{QRCode: qrcode, Secret: secret}, nil
}

// codegen:deletable
func (s *AdminService) AdminUserUpdate(ctx context.Context, req *AdminUserUpdateReq) (*AdminUserUpdateResp, error) {
	if req.Id == 0 {
		return nil, errcode.InvalidParams.WithData("用户Id不能为空")
	}
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}

	var user gdbmodel.XAdminUser
	err := s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, req.Id)).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.UserNotFound
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}

	roleIds := s.getRoleChildren(token.MerchantId, token.RoleId)
	isSuperAdmin := s.isPlatformSuperAdmin(token)
	if err := validateAdminUserScope(token, roleIds, int(user.MerchantID), int(user.RoleID), "修改", isSuperAdmin); err != nil {
		return nil, err
	}

	merchantId, roleId := int(user.MerchantID), int(user.RoleID)
	if req.MerchantId != nil {
		merchantId = *req.MerchantId
	}
	if req.RoleId != nil {
		roleId = *req.RoleId
	}

	data := sharksql.ToUpdateData(req)
	if data == nil {
		data = map[string]any{}
	}
	if req.Password != nil && *req.Password != "" {
		data[gconst.Password] = sharkutils.BcryptHash(*req.Password)
	}
	if req.MerchantId != nil || req.RoleId != nil || req.RoleName != nil {
		if merchantId <= 0 || roleId <= 0 {
			return nil, errcode.InvalidParams.WithData("商户ID和角色ID必须大于0")
		}
		if err := validateAdminUserScope(token, roleIds, merchantId, roleId, "修改", isSuperAdmin); err != nil {
			return nil, err
		}
		var role gdbmodel.XAdminRole
		err = s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.Id, roleId)).Take(&role).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.RoleNotFound
		}
		if err != nil {
			return nil, errcode.UnKnownError.WithData(err.Error())
		}
		if role.MerchantID != int32(merchantId) {
			return nil, errcode.IllegalOperation.WithData("角色不属于该商户")
		}
		if role.State != int32(gconst.StateEnable) {
			return nil, errcode.RoleDisabled
		}
		data[gconst.MerchantId] = merchantId
		data[gconst.RoleId] = roleId
		data[gconst.RoleName] = role.RoleName
	}
	if len(data) == 0 {
		return &AdminUserUpdateResp{}, nil
	}

	err = s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, req.Id)).Updates(data).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	if err := svc.DeleteToken(s.svc, req.Id); err != nil {
		return nil, errcode.UnKnownError.WithData("账号已更新，但登录状态清理失败，请重试").WithErr(err)
	}
	return &AdminUserUpdateResp{}, nil
}

// codegen:deletable
func (s *AdminService) AdminUserDelete(ctx context.Context, req *AdminUserDeleteReq) (*AdminUserDeleteResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	var user gdbmodel.XAdminUser
	err := s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, req.Id)).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.UserNotFound
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}

	roleIds := s.getRoleChildren(token.MerchantId, token.RoleId)
	if err := validateAdminUserScope(token, roleIds, int(user.MerchantID), int(user.RoleID), "删除", s.isPlatformSuperAdmin(token)); err != nil {
		return nil, err
	}

	err = s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, req.Id)).Delete(nil).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	_ = svc.DeleteToken(s.svc, req.Id)
	return &AdminUserDeleteResp{}, nil
}

// codegen:deletable
func (s *AdminService) AdminUserChangeVerifySecretEx(ctx context.Context, req *AdminUserChangeVerifySecretExReq) (*AdminUserChangeVerifySecretExResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	var user gdbmodel.XAdminUser
	err := s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, req.Id)).Take(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.UserNotFound
		}
		return nil, errcode.UnKnownError.WithData(err.Error())
	}

	roleIds := s.getRoleChildren(token.MerchantId, token.RoleId)
	if err := validateAdminUserScope(token, roleIds, int(user.MerchantID), int(user.RoleID), "修改", s.isPlatformSuperAdmin(token)); err != nil {
		return nil, err
	}

	secret, qrcode := sharkverify.NewSecret("验证码", user.Account)
	err = s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.Id, req.Id)).Update(gconst.VerifySecret, secret).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	_ = svc.DeleteToken(s.svc, req.Id)
	return &AdminUserChangeVerifySecretExResp{QRCode: qrcode, Secret: secret}, nil
}

// codegen:deletable
// AdminLogList 系统日志分页查询；商户仅本商户，总后台非超管仅总控日志，超管可查全部。
func (s *AdminService) AdminLogList(ctx context.Context, req *AdminLogListReq) (*AdminLogListResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}

	req.MerchantId = s.svc.TrimMerchantId(token.MerchantId, req.MerchantId)
	if token.MerchantId == gconst.AdminMerchantId && !s.isPlatformSuperAdmin(token) {
		// 总后台非超管不能看商户操作日志，与角色/账号可见性一致。
		adminMerchantId := gconst.AdminMerchantId
		req.MerchantId = &adminMerchantId
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}

	db := sharkdb.NewTableWithReq(s.svc.Db.Table(gconst.XAdminLog), req).Gorm()
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}

	var rows []gdbmodel.XAdminLog
	err := db.Order(sharksql.Desc(gconst.CreateTime)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rows).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	if rows == nil {
		rows = []gdbmodel.XAdminLog{}
	}
	return &AdminLogListResp{Data: rows, Total: total}, nil
}

// codegen:deletable
// MerchantList 仅总后台可查；返回全部商户，支持名称模糊与状态过滤。
func (s *AdminService) MerchantList(ctx context.Context, req *MerchantListReq) (*MerchantListResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	if token.MerchantId != gconst.AdminMerchantId {
		return nil, errcode.IllegalOperation.WithData("仅总后台可管理商户")
	}

	var rows []gdbmodel.XMerchant
	err := sharkdb.NewTableWithReq(s.svc.Db.Table(gconst.XMerchant), req).Gorm().
		Order(sharksql.Desc(gconst.CreateTime)).
		Find(&rows).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	if rows == nil {
		rows = []gdbmodel.XMerchant{}
	}
	return &MerchantListResp{Data: rows}, nil
}

// codegen:deletable
// MerchantCreate 创建商户并引导超管：同事务写入商户、商户超管角色（全量商户权限）与超管账号，
// 验证码秘钥自动生成；事务成功后再灌 Redis，避免商户超管登录后鉴权点为空。
func (s *AdminService) MerchantCreate(ctx context.Context, req *MerchantCreateReq) (*MerchantCreateResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	if token.MerchantId != gconst.AdminMerchantId {
		return nil, errcode.IllegalOperation.WithData("仅总后台可管理商户")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errcode.InvalidParams.WithData("商户名称不能为空")
	}
	if strings.TrimSpace(req.Account) == "" {
		return nil, errcode.InvalidParams.WithData("超管账号不能为空")
	}
	if req.Password == "" {
		return nil, errcode.InvalidParams.WithData("超管密码不能为空")
	}
	if req.State != gconst.StateEnable && req.State != gconst.StateDisable {
		return nil, errcode.InvalidParams.WithData("状态无效")
	}
	if server.MerchantFullAuth == "" {
		return nil, errcode.UnKnownError.WithData("商户权限树未初始化")
	}

	merchantID := 0
	roleID := 0
	secret := ""
	qrcode := ""
	roleData := server.MerchantFullAuth

	// 用事务保证商户 / 超管角色 / 超管账号同成功或同失败，避免出现无超管的半成品商户。
	err := s.svc.Db.Transaction(func(tx *gorm.DB) error {
		for i := 0; i < 8; i++ {
			// 商户 ID 用三位随机数，避开总控 AdminMerchantId=1。
			candidate := sharkutils.RandNum(100, 1000)
			if candidate == gconst.AdminMerchantId {
				continue
			}
			createErr := tx.Table(gconst.XMerchant).Create(map[string]any{
				gconst.Id:    candidate,
				gconst.Name:  name,
				gconst.State: req.State,
				gconst.Memo:  req.Memo,
			}).Error
			if createErr == nil {
				merchantID = candidate
				break
			}
			if sharksql.IsDuplicateKeyError(createErr, "idx_name") {
				return errcode.MerchantAlreadyExists
			}
			if sharksql.IsDuplicateKeyError(createErr) {
				continue
			}
			return errcode.UnKnownError.WithData(createErr.Error())
		}
		if merchantID == 0 {
			return errcode.UnKnownError.WithData("生成商户ID失败，请重试")
		}

		roleID = sharkutils.RandNum(100000, 999999)
		createRoleErr := tx.Table(gconst.XAdminRole).Create(map[string]any{
			gconst.Id:         roleID,
			gconst.MerchantId: merchantID,
			gconst.ParentId:   0,
			gconst.Parent:     "",
			gconst.RoleName:   merchantSuperAdminRoleName,
			gconst.RoleData:   roleData,
			gconst.Memo:       "商户超级管理员",
			gconst.State:      gconst.StateEnable,
		}).Error
		if sharksql.IsDuplicateKeyError(createRoleErr) {
			return errcode.RoleAlreadyExists
		}
		if createRoleErr != nil {
			return errcode.UnKnownError.WithData(createRoleErr.Error())
		}

		secret, qrcode = sharkverify.NewSecret("验证码", req.Account)
		createUserErr := tx.Table(gconst.XAdminUser).Create(map[string]any{
			gconst.Id:           sharkutils.RandNum(100000, 999999),
			gconst.MerchantId:   merchantID,
			gconst.Account:      strings.TrimSpace(req.Account),
			gconst.Password:     sharkutils.BcryptHash(req.Password),
			gconst.RoleId:       roleID,
			gconst.RoleName:     merchantSuperAdminRoleName,
			gconst.State:        gconst.StateEnable,
			gconst.Memo:         "商户超级管理员账号",
			gconst.VerifySecret: secret,
		}).Error
		if sharksql.IsDuplicateKeyError(createUserErr) {
			return errcode.AccountAlreadyExists
		}
		if createUserErr != nil {
			return errcode.UnKnownError.WithData(createUserErr.Error())
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if syncErr := svc.SyncRoleAuthToRedis(s.svc, merchantID, roleID, roleData); syncErr != nil {
		return nil, errcode.UnKnownError.WithData("商户已创建，但权限同步失败，请重试或联系运维").WithErr(syncErr)
	}
	return &MerchantCreateResp{
		Id:     merchantID,
		QRCode: qrcode,
		Secret: secret,
	}, nil
}

// codegen:deletable
// MerchantUpdate 仅更新商户自身字段，不改动超管账号/角色。
func (s *AdminService) MerchantUpdate(ctx context.Context, req *MerchantUpdateReq) (*MerchantUpdateResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	if token.MerchantId != gconst.AdminMerchantId {
		return nil, errcode.IllegalOperation.WithData("仅总后台可管理商户")
	}
	if req.Id <= 0 || req.Id == gconst.AdminMerchantId {
		return nil, errcode.InvalidParams.WithData("商户ID无效")
	}
	if req.State != nil && *req.State != gconst.StateEnable && *req.State != gconst.StateDisable {
		return nil, errcode.InvalidParams.WithData("状态无效")
	}

	var merchant gdbmodel.XMerchant
	err := s.svc.Db.Table(gconst.XMerchant).Where(sharksql.Eq(gconst.Id, req.Id)).Take(&merchant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.MerchantNotFound
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}

	data := map[string]any{}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errcode.InvalidParams.WithData("商户名称不能为空")
		}
		data[gconst.Name] = name
	}
	if req.State != nil {
		data[gconst.State] = *req.State
	}
	if req.Memo != nil {
		data[gconst.Memo] = *req.Memo
	}
	if len(data) == 0 {
		return &MerchantUpdateResp{}, nil
	}

	err = s.svc.Db.Table(gconst.XMerchant).Where(sharksql.Eq(gconst.Id, req.Id)).Updates(data).Error
	if sharksql.IsDuplicateKeyError(err, "idx_name") {
		return nil, errcode.MerchantAlreadyExists
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	return &MerchantUpdateResp{}, nil
}

// codegen:deletable
// MerchantDelete 删除商户时一并清掉该商户下全部管理员账号与角色，并清理 Redis 权限与会话。
func (s *AdminService) MerchantDelete(ctx context.Context, req *MerchantDeleteReq) (*MerchantDeleteResp, error) {
	token := svc.GetTokenFromContext(ctx)
	if token == nil {
		return nil, errcode.UnAuthorized.WithData("未登录")
	}
	if token.MerchantId != gconst.AdminMerchantId {
		return nil, errcode.IllegalOperation.WithData("仅总后台可管理商户")
	}
	if req.Id <= 0 || req.Id == gconst.AdminMerchantId {
		return nil, errcode.InvalidParams.WithData("商户ID无效")
	}

	var merchant gdbmodel.XMerchant
	err := s.svc.Db.Table(gconst.XMerchant).Where(sharksql.Eq(gconst.Id, req.Id)).Take(&merchant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.MerchantNotFound
	}
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}

	var users []gdbmodel.XAdminUser
	err = s.svc.Db.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.MerchantId, req.Id)).Find(&users).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}
	var roles []gdbmodel.XAdminRole
	err = s.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.MerchantId, req.Id)).Find(&roles).Error
	if err != nil {
		return nil, errcode.UnKnownError.WithData(err.Error())
	}

	// 先删账号再删角色再删商户，避免残留引用；Redis/会话在事务外清理。
	err = s.svc.Db.Transaction(func(tx *gorm.DB) error {
		if delErr := tx.Table(gconst.XAdminUser).Where(sharksql.Eq(gconst.MerchantId, req.Id)).Delete(nil).Error; delErr != nil {
			return errcode.UnKnownError.WithData(delErr.Error())
		}
		if delErr := tx.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.MerchantId, req.Id)).Delete(nil).Error; delErr != nil {
			return errcode.UnKnownError.WithData(delErr.Error())
		}
		if delErr := tx.Table(gconst.XMerchant).Where(sharksql.Eq(gconst.Id, req.Id)).Delete(nil).Error; delErr != nil {
			return errcode.UnKnownError.WithData(delErr.Error())
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		_ = svc.DeleteToken(s.svc, int(user.ID))
	}
	for _, role := range roles {
		_ = svc.DeleteRoleAuthFromRedis(s.svc, req.Id, int(role.ID))
	}
	return &MerchantDeleteResp{}, nil
}
