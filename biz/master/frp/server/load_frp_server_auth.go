package server

import (
	"crypto/sha256"
	"errors"

	"github.com/VaalaCat/frp-panel/pb"
	"github.com/VaalaCat/frp-panel/services/app"
	"github.com/VaalaCat/frp-panel/services/dao"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// loadFRPServerAuth 同步同租户全部用户的认证摘要，共享网关上连接器以创建者
// 身份登录（代理名前缀为创建者用户名）；旧版 Agent 只读 user/token_sha256
// 兼容字段（网关属主）。空快照使本地认证拒绝全部登录。
func loadFRPServerAuth(ctx *app.Context, ownerID, tenantID int) (*pb.FRPServerAuth, error) {
	owner, err := dao.NewQuery(ctx).GetUserByUserID(ownerID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &pb.FRPServerAuth{}, nil
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "cannot load frp authentication")
	}
	if !owner.Valid() || owner.TenantID != tenantID || owner.UserName == "" || owner.Token == "" {
		return &pb.FRPServerAuth{}, nil
	}
	users, err := dao.NewQuery(ctx).AdminGetAllUsers()
	if err != nil {
		return nil, status.Error(codes.Internal, "cannot load frp authentication")
	}
	auth := &pb.FRPServerAuth{User: owner.UserName}
	ownerDigest := sha256.Sum256([]byte(owner.Token))
	auth.TokenSha256 = ownerDigest[:]
	for _, u := range users {
		if u == nil || !u.Valid() || u.TenantID != tenantID || u.UserName == "" || u.Token == "" {
			continue
		}
		digest := sha256.Sum256([]byte(u.Token))
		auth.Users = append(auth.Users, &pb.FRPServerAuthUser{User: u.UserName, TokenSha256: digest[:]})
	}
	return auth, nil
}
