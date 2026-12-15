package svc

import (
	"app/gconst"
	"context"
	"errors"
	"fmt"
	"strings"
	"template-admin/errcode"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/cast"
)

// Token 是登录会话快照，按 userId 单 key 存 Redis：同一账号再次登录会顶掉旧会话。
type Token struct {
	Token        string `json:"token"`
	UserId       int    `json:"user_id"`
	MerchantId   int    `json:"merchant_id"`
	Account      string `json:"account"`
	RoleId       int    `json:"role_id"`
	VerifySecret string `json:"verify_secret"`
}

func (t *Token) Save(svc *Context) error {
	key := tokenKey(svc, t.UserId)
	bytes, err := sonic.Marshal(t)
	if err != nil {
		return fmt.Errorf("marshal token: %w", err)
	}
	return svc.RedisCluster.Set(svc.Context, key, string(bytes), time.Minute*30).Err()
}

func (t *Token) Refresh(svc *Context) error {
	key := tokenKey(svc, t.UserId)
	return svc.RedisCluster.Expire(svc.Context, key, time.Minute*30).Err()
}

func (t *Token) Delete(svc *Context) error {
	key := tokenKey(svc, t.UserId)
	return svc.RedisCluster.Del(svc.Context, key).Err()
}

// HasPermission 读 Redis 扁平权限；调用方需保证登录/改角色后已 SyncRoleAuthToRedis。
func (t *Token) HasPermission(svc *Context, permission string) bool {
	value := svc.RedisCluster.HGet(svc.Context, svc.Key.AdminRoleAuth(t.MerchantId, t.RoleId), permission).Val()
	if cast.ToInt(value) == 1 {
		return true
	}
	return false
}

// NewToken 生成 "userId:uuid" 格式，鉴权时可先从 header 解析 userId 再定位 Redis key。
func NewToken(userId int) *Token {
	return &Token{
		Token:  fmt.Sprintf("%d:%s", userId, strings.ReplaceAll(uuid.New().String(), "-", "")),
		UserId: userId,
	}
}

func GetTokenFromContext(c context.Context) *Token {
	v := c.Value(gconst.Token)
	if v != nil {
		if token, ok := v.(*Token); ok {
			return token
		}
	}
	return nil
}

// GetTokenFromRequest 从 x-token 恢复会话；失败时 Abort，调用方只需判断 nil。
// 除格式校验外，还会比对 Redis 中完整 token 字符串，防止仅伪造 userId 前缀。
func GetTokenFromRequest(svc *Context, c *gin.Context) *Token {
	token := c.GetHeader("x-token")
	if token == "" {
		c.Error(errcode.UnAuthorized.WithData("未填写token"))
		c.Abort()
		return nil
	}
	var userId int
	n, err := fmt.Sscanf(token, "%d:", &userId)
	if err != nil || n != 1 {
		c.Error(errcode.UnAuthorized.WithData("token格式错误"))
		c.Abort()
		return nil
	}
	key := tokenKey(svc, userId)
	value, err := svc.RedisCluster.Get(c.Request.Context(), key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			c.Error(errcode.UnAuthorized.WithData("token不存在"))
			c.Abort()
			return nil
		}
		c.Error(errcode.UnAuthorized.WithData("获取token失败").WithErr(err))
		c.Abort()
		return nil
	}
	var t Token
	err = sonic.Unmarshal([]byte(value), &t)
	if err != nil {
		c.Error(errcode.UnAuthorized.WithData("解析token失败").WithErr(err))
		c.Abort()
		return nil
	}
	if t.Token != token {
		c.Error(errcode.UnAuthorized.WithData("token已过期"))
		c.Abort()
		return nil
	}
	return &t
}

func DeleteToken(svc *Context, userId int) error {
	key := tokenKey(svc, userId)
	return svc.RedisCluster.Del(svc.Context, key).Err()
}

func tokenKey(svc *Context, userId int) string {
	return fmt.Sprintf("%v:token:%v:%v", svc.Project, svc.Name, userId)
}
