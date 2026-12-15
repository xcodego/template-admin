package svc

import (
	"fmt"
	"strconv"

	"github.com/bytedance/sonic"
	"github.com/xcodego/shark/sharkauth"
)

// SyncRoleAuthToRedis 把角色权限树扁平化写入 Redis Hash，供鉴权 HGET。
// 先删后写，避免旧权限字段残留。
func SyncRoleAuthToRedis(svc *Context, merchantId, roleId int, roleDataJSON string) error {
	if svc == nil || merchantId <= 0 || roleId <= 0 {
		return fmt.Errorf("invalid sync role auth args")
	}
	var tree []*sharkauth.AuthNode
	if roleDataJSON != "" {
		if err := sonic.Unmarshal([]byte(roleDataJSON), &tree); err != nil {
			return fmt.Errorf("unmarshal role_data: %w", err)
		}
	}
	flat := sharkauth.Flatten(tree)
	key := svc.Key.AdminRoleAuth(merchantId, roleId)
	if err := svc.RedisCluster.Del(svc.Context, key).Err(); err != nil {
		return fmt.Errorf("del role auth %s: %w", key, err)
	}
	if len(flat) == 0 {
		return nil
	}
	fields := make(map[string]string, len(flat))
	for path, auth := range flat {
		fields[path] = strconv.Itoa(auth)
	}
	if err := svc.RedisCluster.HSet(svc.Context, key, fields).Err(); err != nil {
		return fmt.Errorf("hset role auth %s: %w", key, err)
	}
	return nil
}

// DeleteRoleAuthFromRedis 删除角色权限 Hash；商户删除时清理配套鉴权缓存。
func DeleteRoleAuthFromRedis(svc *Context, merchantId, roleId int) error {
	if svc == nil || merchantId <= 0 || roleId <= 0 {
		return nil
	}
	key := svc.Key.AdminRoleAuth(merchantId, roleId)
	return svc.RedisCluster.Del(svc.Context, key).Err()
}
