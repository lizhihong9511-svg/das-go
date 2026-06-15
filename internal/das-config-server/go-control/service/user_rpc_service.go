package service

import (
	"log"

	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
)

// UserRpcService 用户服务调用接口（与 Java: UserRpcService 对应）
// 主要用于调用用户服务提供的RPC接口
type UserRpcService interface {
	// GetUserInfo 获取指定token的用户详细信息
	GetUserInfo(tokenId string) *model.UserInfo
	// CheckUserPermission 校验操作权限
	CheckUserPermission(apiUrl, tokenId string) *model.YKResultReason
}

// UserRpcServiceImpl 用户服务调用接口实现（与 Java: UserRpcServiceImpl 对应）
type UserRpcServiceImpl struct {
	// TODO: 接入真实的用户服务RPC客户端（如Thrift/gRPC）
}

// NewUserRpcServiceImpl 创建用户RPC服务实现
func NewUserRpcServiceImpl() *UserRpcServiceImpl {
	return &UserRpcServiceImpl{}
}

// GetUserInfo 获取指定token的用户详细信息
func (s *UserRpcServiceImpl) GetUserInfo(tokenId string) *model.UserInfo {
	log.Printf("获取用户信息! token:%s", tokenId)
	// TODO: 通过RPC调用用户服务获取真实用户信息
	// 当前返回默认用户信息，避免在未接入RPC时阻断所有操作
	return &model.UserInfo{
		Level: 1,
	}
}

// CheckUserPermission 校验操作权限
func (s *UserRpcServiceImpl) CheckUserPermission(apiUrl, tokenId string) *model.YKResultReason {
	log.Printf("检查用户是否有 %s 权限! token:%s", apiUrl, tokenId)
	// TODO: 通过RPC调用用户服务校验权限
	// 当前默认放行，接入真实服务后替换为实际RPC调用
	return &model.YKResultReason{
		YKResult: model.YKRspResultSuccess,
		Reason:   "",
	}
}
