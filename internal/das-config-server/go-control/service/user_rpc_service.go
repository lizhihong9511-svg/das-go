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
//
// 当前尚未接入真实用户RPC：只校验 token 非空即放行，不做真实性/权限校验。
type UserRpcServiceImpl struct{}

// NewUserRpcServiceImpl 创建用户RPC服务实现
func NewUserRpcServiceImpl() *UserRpcServiceImpl {
	return &UserRpcServiceImpl{}
}

// 注:系统操作者白名单已收敛到 util/yk_common_util.go 的 SystemOperatorPrefixes
// (#7 单一数据源;本文件旧名单缺 @@BLACK_START@@ 导致两处口径不一致)。
// 系统操作者消息在 mq_msg_handler 入口即被 SkipUserCheck 分流豁免,
// 不会进入本文件的权限校验流程(#5)。

// maskToken 对 token 进行脱敏，只保留前 4 位，其余替换为 ****
func maskToken(token string) string {
	if len(token) <= 4 {
		return "****"
	}
	return token[:4] + "****"
}

// rejectPermission 统一构造"拒绝"结果并留审计日志
func rejectPermission(apiUrl, tokenId, reason string) *model.YKResultReason {
	log.Printf("[权限拒绝] 拒绝操作! apiUrl=%s, tokenId=%s, reason=%s", apiUrl, maskToken(tokenId), reason)
	return &model.YKResultReason{
		YKResult: model.YKRspResultFailed,
		Reason:   reason,
	}
}

// GetUserInfo 获取指定token的用户详细信息
//
// 当前策略（尚未接入真实用户RPC）：只校验 token 非空。
//   - token 为空 → 返回 nil，调用方按"获取失败"拒绝；
//   - token 非空 → 返回默认 Level=1 用户，放行人工操作。
//
// 风险提示：此策略下任意非空 token 都能获得合法用户身份（即 H1 报告描述的提权面），
// 仅适用于内网/联调环境。接入真实用户服务后，必须改为按 token 查询真实用户，
// 查不到即返回 nil（拒绝）。
func (s *UserRpcServiceImpl) GetUserInfo(tokenId string) *model.UserInfo {
	log.Printf("获取用户信息! token:%s", maskToken(tokenId))
	if tokenId == "" {
		log.Printf("[权限拒绝] GetUserInfo: token为空,拒绝")
		return nil
	}
	// TODO: 通过RPC调用用户服务获取真实用户信息，替换下面的默认用户
	return &model.UserInfo{Level: 1}
}

// CheckUserPermission 校验操作权限
//
// 当前策略（尚未接入真实用户RPC）：只校验 token 非空，不校验具体权限项。
//   - token 为空 → 拒绝；
//   - token 非空 → 放行。
//
// 风险提示：同 GetUserInfo。接入真实 RPC 后必须改为按 apiUrl+token 校验真实权限。
func (s *UserRpcServiceImpl) CheckUserPermission(apiUrl, tokenId string) *model.YKResultReason {
	log.Printf("检查用户是否有 %s 权限! token:%s", apiUrl, maskToken(tokenId))
	if tokenId == "" {
		// (#5)(#7) 这里只做 token 非空校验：
		//   1) 不按 apiUrl 匹配系统操作者前缀——入参是权限URL,拿它匹配操作者前缀属于参数错位;
		//   2) 系统操作者消息在 mq_msg_handler 入口已被 SkipUserCheck + HMAC 验签分流豁免,
		//      不会进入本函数,此处无需再豁免。
		return rejectPermission(apiUrl, tokenId, "token为空,不允许操作")
	}
	// TODO: 通过RPC调用用户服务校验权限，替换下面的默认放行
	return &model.YKResultReason{
		YKResult: model.YKRspResultSuccess,
		Reason:   "",
	}
}
