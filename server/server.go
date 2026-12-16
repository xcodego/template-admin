package server

import (
	"app/gconst"
	"app/gdbmodel"
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"template-admin/errcode"
	"template-admin/svc"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/xcodego/shark/sharkauth"
	"github.com/xcodego/shark/sharkjson"
	"github.com/xcodego/shark/sharksql"
	"github.com/xcodego/shark/sharkutils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// MerchantFullAuth 是商户侧全量权限树 JSON，供创建商户角色时作为裁剪上限。
var MerchantFullAuth string

// Server 负责 HTTP 中间件、权限表初始化，以及启动期引导超管数据。
type Server struct {
	svc *svc.Context
	// distFS 嵌入的前端构建产物（根目录含 dist/），用于同进程提供管理台页面。
	distFS embed.FS
	// adminPathAuth / merchantPathAuth：URL → 所需权限路径；"*" 表示仅校验登录态。
	// 总后台与商户分两套表，避免商户 token 误用总后台权限节点。
	adminPathAuth    map[string][]string
	merchantPathAuth map[string][]string
}

func NewServer(svc *svc.Context, distFS embed.FS) *Server {
	return &Server{
		svc:    svc,
		distFS: distFS,
		// 登录实际挂在 GinEngine（无中间件）；仍登记进表是为了让 checkAuth 不误报。
		// 登出需要有效 token，但不应再要求业务权限点，故用 "*"。
		adminPathAuth: map[string][]string{
			"/v1/Options":                     {"*"},
			"/v1/AdminUserLogin":              {"*"},
			"/v1/AdminUserLogout":             {"*"},
			"/v1/AdminUserAuth":               {"*"},
			"/v1/AdminUserProfile":            {"*"},
			"/v1/AdminUserChangePassword":     {"*"},
			"/v1/AdminUserChangeVerifySecret": {"*"},
			"/v1/AdminRoleOptions":            {"*"},
		},
		merchantPathAuth: map[string][]string{
			"/v1/Options":                     {"*"},
			"/v1/AdminUserLogin":              {"*"},
			"/v1/AdminUserLogout":             {"*"},
			"/v1/AdminUserAuth":               {"*"},
			"/v1/AdminUserProfile":            {"*"},
			"/v1/AdminUserChangePassword":     {"*"},
			"/v1/AdminUserChangeVerifySecret": {"*"},
			"/v1/AdminRoleOptions":            {"*"},
		},
	}
}

func (m *Server) Start() {
	m.svc.GinEngine.Use(m.log())
	// Router 在此创建并挂鉴权；业务 handler 必须用这份 Router，不能另起 /api 分组。
	m.svc.Router = m.svc.GinEngine.Group("/api")
	m.svc.Router.Use(m.auth())
	m.initAuth()
	m.serveDist()
	// Hunt 先 Start Server 再 Start Router；用 goroutine + 短延迟等路由注册完再核对权限表，
	// 避免在空路由表上误判通过，或阻塞主启动流程。
	go m.checkAuth()
}

// serveDist 用嵌入的 dist 提供前端静态资源；未命中文件时回退 index.html，兼容 Vue 路由。
// 不用 http.FileServer/FileFromFS：它们会对 index.html 发 301 到 ./，在根路径下会坏掉。
func (m *Server) serveDist() {
	sub, err := fs.Sub(m.distFS, "dist")
	if err != nil {
		panic(fmt.Errorf("embed dist: %w", err))
	}

	writeFile := func(c *gin.Context, name string) bool {
		data, err := fs.ReadFile(sub, name)
		if err != nil {
			return false
		}
		ctype := mime.TypeByExtension(filepath.Ext(name))
		if ctype == "" {
			ctype = http.DetectContentType(data)
		}
		c.Data(http.StatusOK, ctype, data)
		return true
	}
	serveIndex := func(c *gin.Context) {
		if !writeFile(c, "index.html") {
			c.Status(http.StatusNotFound)
		}
	}

	m.svc.GinEngine.GET("/", serveIndex)
	m.svc.GinEngine.NoRoute(func(c *gin.Context) {
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusNotFound)
			return
		}
		path := c.Request.URL.Path
		// /api、/swagger 由既有路由处理；未匹配时不应落到前端页面。
		if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/swagger") {
			c.Status(http.StatusNotFound)
			return
		}
		rel := strings.TrimPrefix(path, "/")
		if rel == "" || rel == "index.html" {
			serveIndex(c)
			return
		}
		if writeFile(c, rel) {
			return
		}
		serveIndex(c)
	})
}

func (m *Server) Stop() {
}

func (m *Server) log() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 静态页与资源不记接口日志，避免刷库。
		if !strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.Next()
			return
		}
		start := time.Now()
		var body []byte
		if c.Request.Body != nil {
			body, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		}

		c.Next()

		// 就地递归去敏：password/token/secret/verify/code 相关字段写成 ***
		mask := func(root any) {
			stack := []any{root}
			for len(stack) > 0 {
				cur := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				switch v := cur.(type) {
				case map[string]any:
					for k, item := range v {
						lk := strings.ToLower(k)
						if strings.Contains(lk, "password") ||
							strings.Contains(lk, "token") ||
							strings.Contains(lk, "secret") ||
							strings.Contains(lk, "verify") ||
							strings.Contains(lk, "code") {
							v[k] = "***"
							continue
						}
						stack = append(stack, item)
					}
				case []any:
					stack = append(stack, v...)
				}
			}
		}

		maskedBody := ""
		if len(body) > 0 {
			var data any
			if err := sonic.Unmarshal(body, &data); err != nil {
				maskedBody = string(body)
			} else {
				mask(data)
				if b, err := sonic.Marshal(data); err == nil {
					maskedBody = string(b)
				} else {
					maskedBody = string(body)
				}
			}
		}

		m.svc.Logger.Info("接口请求信息",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("full_path", c.FullPath()),
			zap.String("query", c.Request.URL.RawQuery),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("ip", sharkutils.GetClientIp(c.Request)),
			zap.String("user_agent", c.Request.UserAgent()),
			zap.String("body", maskedBody),
			zap.String("errors", c.Errors.String()),
		)

		// 所有请求都落库；无 token 时用户字段留空（如登录前）。
		row := map[string]any{
			gconst.Id:         sharkutils.RandNum(100000, 999999),
			gconst.MerchantId: 0,
			gconst.Account:    "",
			gconst.UserId:     0,
			gconst.ReqPath:    c.Request.RequestURI,
			gconst.ReqData:    maskedBody,
			gconst.Ip:         sharkutils.GetClientIp(c.Request),
		}
		if t, ok := c.Get(gconst.Token); ok {
			if token, ok := t.(*svc.Token); ok && token != nil {
				row[gconst.MerchantId] = token.MerchantId
				row[gconst.Account] = token.Account
				row[gconst.UserId] = token.UserId
			}
		}
		_ = m.svc.Db.Table(gconst.XAdminLog).Create(row).Error
	}
}

// auth 统一校验登录态与接口权限；未登录或权限不足时 Abort，由全局错误处理返回业务码。
func (m *Server) auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.Next()
			return
		}
		// 必须用 Path：RequestURI 含 query，会导致与权限表 key 对不上。
		uri := strings.TrimPrefix(c.Request.URL.Path, "/api")
		// 登录无 token，直接放行；权限表仍保留该路径以免 checkAuth 误报。
		if uri == "/v1/AdminUserLogin" {
			c.Next()
			return
		}
		token := svc.GetTokenFromRequest(m.svc, c)
		if token == nil {
			// GetTokenFromRequest 已 Abort 并写入错误
			return
		}
		c.Set(gconst.Token, token)
		authdata := m.adminPathAuth
		if token.MerchantId != gconst.AdminMerchantId {
			authdata = m.merchantPathAuth
		}
		auths, ok := authdata[uri]
		if !ok {
			c.Error(errcode.UnAuthorized.WithData("未配置权限"))
			c.Abort()
			return
		}

		// 任一匹配权限点即可放行；写权限与查看权限分离，需分别授权。
		finded := false
		for _, auth := range auths {
			if auth == "*" {
				finded = true
				break
			}
			value := m.svc.RedisCluster.HGet(m.svc.Context, m.svc.Key.AdminRoleAuth(token.MerchantId, token.RoleId), auth).Val()
			if cast.ToInt(value) == 1 {
				finded = true
				break
			}
		}
		if !finded {
			c.Error(errcode.PermissionDenied.WithData("权限不足:" + strings.Join(auths, ", ")))
			c.Abort()
			return
		}
		// 滑动续期：有流量的会话保持 30 分钟，避免操作中途掉线。
		_ = token.Refresh(m.svc)
		c.Next()
	}
}

// initAuth 在启动时：合并权限表、引导超管、按最新权限树裁剪存量角色，并灌入 Redis。
// 失败直接 panic：权限数据不一致时继续对外服务风险更高。
func (m *Server) initAuth() {
	MerchantFullAuth = sharkjson.ToJsonString(sharkauth.NormalizeAuthTree(merchantAuth, 1))
	pathAuth := sharkauth.Permissions(adminAuth)
	for path, auths := range pathAuth {
		m.adminPathAuth[path] = auths
	}
	pathAuth = sharkauth.Permissions(merchantAuth)
	for path, auths := range pathAuth {
		m.merchantPathAuth[path] = auths
	}
	adminFullAuth := sharkauth.NormalizeAuthTree(adminAuth, 1)
	adminFullAuthJSON := sharkjson.ToJsonString(adminFullAuth)

	// 超管角色权限始终覆盖为代码中的全量树，保证发版新增接口后超管自动具备权限。
	var superRole gdbmodel.XAdminRole
	err := m.svc.Db.Table(gconst.XAdminRole).
		Where(sharksql.Eq(gconst.MerchantId, gconst.AdminMerchantId)).
		Where(sharksql.Eq(gconst.RoleName, "超级管理员")).
		Take(&superRole).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		roleID := sharkutils.RandNum(100000, 999999)
		err = m.svc.Db.Table(gconst.XAdminRole).Create(map[string]any{
			gconst.Id:         roleID,
			gconst.MerchantId: gconst.AdminMerchantId,
			gconst.State:      gconst.StateEnable,
			gconst.RoleName:   "超级管理员",
			gconst.Parent:     "",
			gconst.RoleData:   adminFullAuthJSON,
			gconst.Memo:       "拥有最高权限",
		}).Error
		if err != nil {
			panic(err)
		}
		superRole.ID = int64(roleID)
		superRole.MerchantID = int32(gconst.AdminMerchantId)
		superRole.RoleData = adminFullAuthJSON
	} else if err != nil {
		panic(err)
	} else {
		db := m.svc.Db.Table(gconst.XAdminRole).
			Where(sharksql.Eq(gconst.Id, superRole.ID)).
			Update(gconst.RoleData, adminFullAuthJSON)
		if db.Error != nil {
			panic(db.Error)
		}
		superRole.RoleData = adminFullAuthJSON
	}

	// 空库引导默认 admin/admin，且必须写入 role_id，否则登录后鉴权 Redis key 对不上。
	var adminCount int64
	err = m.svc.Db.Table(gconst.XAdminUser).Count(&adminCount).Error
	if err != nil {
		panic(err)
	}
	if adminCount == 0 {
		userID := sharkutils.RandNum(100000, 999999)
		password := sharkutils.BcryptHash("admin")
		err = m.svc.Db.Table(gconst.XAdminUser).Create(map[string]any{
			gconst.Id:         userID,
			gconst.MerchantId: gconst.AdminMerchantId,
			gconst.Account:    "admin",
			gconst.Password:   password,
			gconst.RoleId:     superRole.ID,
			gconst.RoleName:   "超级管理员",
			gconst.State:      gconst.StateEnable,
			gconst.Memo:       "超级管理员账号",
		}).Error
		if err != nil {
			panic(err)
		}
	} else {
		// 兼容旧引导数据：只写了 RoleName、RoleId 仍为 0。
		db := m.svc.Db.Table(gconst.XAdminUser).
			Where(sharksql.Eq(gconst.MerchantId, gconst.AdminMerchantId)).
			Where(sharksql.Eq(gconst.RoleName, "超级管理员")).
			Where(sharksql.Eq(gconst.RoleId, 0)).
			Update(gconst.RoleId, superRole.ID)
		if db.Error != nil {
			panic(db.Error)
		}
	}

	// 代码删权限后，存量非超管角色可能仍持有已移除节点；按当前全量树裁剪，防止越权残留。
	{
		roles := []*gdbmodel.XAdminRole{}
		err = m.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Eq(gconst.MerchantId, gconst.AdminMerchantId)).Find(&roles).Error
		if err != nil {
			panic(err)
		}
		for _, role := range roles {
			if role.RoleName == "超级管理员" {
				continue
			}
			roleData := []*sharkauth.AuthNode{}
			if err = sonic.Unmarshal([]byte(role.RoleData), &roleData); err != nil {
				panic(fmt.Errorf("unmarshal admin role %d: %w", role.ID, err))
			}
			roleData = sharkauth.PruneUnauthorizedAuthTree(adminFullAuth, roleData)
			role.RoleData = sharkjson.ToJsonString(roleData)
			db := m.svc.Db.Table(gconst.XAdminRole).
				Where(sharksql.Eq(gconst.Id, role.ID)).
				Update(gconst.RoleData, role.RoleData)
			if db.Error != nil {
				panic(db.Error)
			}
		}
	}

	merchantSuperAuth := sharkauth.NormalizeAuthTree(merchantAuth, 1)
	// 商户角色同样按商户全量树裁剪，避免商户侧持有总后台独有权限节点。
	{
		roles := []*gdbmodel.XAdminRole{}
		err = m.svc.Db.Table(gconst.XAdminRole).Where(sharksql.Neq(gconst.MerchantId, gconst.AdminMerchantId)).Find(&roles).Error
		if err != nil {
			panic(err)
		}
		for _, role := range roles {
			roleData := []*sharkauth.AuthNode{}
			if err = sonic.Unmarshal([]byte(role.RoleData), &roleData); err != nil {
				panic(fmt.Errorf("unmarshal merchant role %d: %w", role.ID, err))
			}
			roleData = sharkauth.PruneUnauthorizedAuthTree(merchantSuperAuth, roleData)
			role.RoleData = sharkjson.ToJsonString(roleData)
			db := m.svc.Db.Table(gconst.XAdminRole).
				Where(sharksql.Eq(gconst.Id, role.ID)).
				Update(gconst.RoleData, role.RoleData)
			if db.Error != nil {
				panic(db.Error)
			}
		}
	}

	// DB 裁剪完成后整表灌 Redis，保证发版新增权限点立刻可鉴权。
	{
		roles := []*gdbmodel.XAdminRole{}
		err = m.svc.Db.Table(gconst.XAdminRole).Find(&roles).Error
		if err != nil {
			panic(err)
		}
		for _, role := range roles {
			if syncErr := svc.SyncRoleAuthToRedis(m.svc, int(role.MerchantID), int(role.ID), role.RoleData); syncErr != nil {
				panic(fmt.Errorf("sync role auth merchant=%d role=%d: %w", role.MerchantID, role.ID, syncErr))
			}
		}
	}
}

// checkAuth 启动后核对：每个已注册 /api 路由都必须出现在权限表中，漏配直接 panic 暴露问题。
func (m *Server) checkAuth() {
	time.Sleep(time.Second * 2)
	for _, route := range m.svc.GinEngine.Routes() {
		if !strings.HasPrefix(route.Path, "/api") {
			continue
		}
		path := strings.TrimPrefix(route.Path, "/api")
		if _, oka := m.adminPathAuth[path]; !oka {
			if _, okm := m.merchantPathAuth[path]; !okm {
				panic(fmt.Sprintf("未配置权限: %v", path))
			}
		}
	}
}
