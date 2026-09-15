package service

import (
	"log"
	"os"
	"strings"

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
	// strictMode 严格模式：未接入真实用户RPC时拒绝人工操作（仅放行系统操作者）。
	// 通过环境变量 DAS_GO_CONTROL_USER_RPC_STRICT 控制：
	//   "true"  → 严格模式（推荐，生产环境必须开启）
	//   "false" → 兼容模式（默认，便于开发调试接入阶段；正式上线前必须改为 true）
	// 任何调用方不得在未接入真实 RPC 的前提下把 strictMode 关闭。
	strictMode bool
}

// NewUserRpcServiceImpl 创建用户RPC服务实现
func NewUserRpcServiceImpl() *UserRpcServiceImpl {
	return &UserRpcServiceImpl{
		strictMode: resolveUserRpcStrictMode(),
	}
}

// resolveUserRpcStrictMode 解析严格模式开关
func resolveUserRpcStrictMode() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("DAS_GO_CONTROL_USER_RPC_STRICT")))
	if v == "" {
		// 默认开启严格模式。开发期如果需要走兼容模式，显式设置 DAS_GO_CONTROL_USER_RPC_STRICT=false
		log.Printf("[用户服务] 未设置 DAS_GO_CONTROL_USER_RPC_STRICT 环境变量,默认启用严格模式（未接入真实用户RPC时,除系统操作者外,全部拒绝人工操作）")
		return true
	}
	return v == "true" || v == "1" || v == "yes"
}

// systemOperatorPrefixes 系统操作者前缀（在 RPC 未接入时仍允许执行）
// 与 util/yk_common_util.go 中 SkipUserCheck 白名单保持一致：
//
//	@@SCHEDULEDTASK@@  @@JOINCTRL@@  @@DISPATCH@@  @@FAULT@@
//	@@TERMINAL@@       @@TOPO@@      @@AUTO_BALANCE@@
var systemOperatorPrefixes = []string{
	"@@SCHEDULEDTASK@@",
	"@@JOINCTRL@@",
	"@@DISPATCH@@",
	"@@FAULT@@",
	"@@TERMINAL@@",
	"@@TOPO@@",
	"@@AUTO_BALANCE@@",
}

// isSystemOperator 判断是否为系统操作者
func isSystemOperator(operator string) bool {
	for _, p := range systemOperatorPrefixes {
		if operator == p {
			return true
		}
	}
	return false
}

// maskToken 对 token 进行脱敏，只保留前 4 位，其余替换为 ****
func maskToken(token string) string {
	if len(token) <= 4 {
		return "****"
	}
	return token[:4] + "****"
}

// rejectPermission 未接入真实 RPC 时，统一返回“拒绝”结果
func rejectPermission(apiUrl, tokenId, reason string) *model.YKResultReason {
	log.Printf("[权限拒绝] 未接入真实用户RPC且处于严格模式,拒绝操作! apiUrl=%s, tokenId=%s, reason=%s", apiUrl, maskToken(tokenId), reason)
	return &model.YKResultReason{
		YKResult: model.YKRspResultFailed,
		Reason:   reason,
	}
}

// GetUserInfo 获取指定token的用户详细信息
// 在严格模式下，若 tokenId 为空或解析不出真实用户，返回 nil；调用方需按"获取失败"处理。
// 在兼容模式下（严格模式关闭），保持旧行为以避免阻断接入阶段的开发联调。
func (s *UserRpcServiceImpl) GetUserInfo(tokenId string) *model.UserInfo {
	log.Printf("获取用户信息! token:%s, strictMode=%v", maskToken(tokenId), s.strictMode)
	// TODO: 通过RPC调用用户服务获取真实用户信息
	if s.strictMode {
		if tokenId == "" {
			log.Printf("[权限拒绝] GetUserInfo: token为空,严格模式下拒绝")
			return nil
		}
		// 严格模式下不再返回任何"默认 Level=1 用户"——这正是 H1 报告里描述的提权源头
		log.Printf("[权限拒绝] GetUserInfo: 未接入真实用户RPC,严格模式下返回nil。token=%s", maskToken(tokenId))
		return nil
	}
	// 兼容模式（旧行为）：返回默认 Level=1 用户，仅用于开发调试
	return &model.UserInfo{Level: 1}
}

// CheckUserPermission 校验操作权限
// 严格模式下:不返回默认 Success——必须由真实 RPC 返回；当前未接入时直接拒绝,调用方应理解为"未授权"。
// 兼容模式下:保持旧行为返回 Success（仅用于开发调试）。
func (s *UserRpcServiceImpl) CheckUserPermission(apiUrl, tokenId string) *model.YKResultReason {
	log.Printf("检查用户是否有 %s 权限! token:%s, strictMode=%v", apiUrl, maskToken(tokenId), s.strictMode)
	// TODO: 通过RPC调用用户服务校验权限
	if s.strictMode {
		// 系统操作者豁免:人工操作者必须由真实 RPC 返回结果
		if isSystemOperator(apiUrl) {
			return &model.YKResultReason{
				YKResult: model.YKRspResultSuccess,
				Reason:   "系统操作者,在严格模式下仍放行",
			}
		}
		return rejectPermission(apiUrl, tokenId, "未接入真实用户RPC,严格模式下默认拒绝(请确认 DAS_GO_CONTROL_USER_RPC_STRICT 配置或等待真实 RPC 接入)")
	}
	// 兼容模式（旧行为）：默认放行,仅用于开发调试
	return &model.YKResultReason{
		YKResult: model.YKRspResultSuccess,
		Reason:   "",
	}
}

// IsStrictMode 暴露严格模式状态,便于其他组件判断
func (s *UserRpcServiceImpl) IsStrictMode() bool {
	return s.strictMode
}

// IsSystemOperator 暴露系统操作者判定,便于锁竞争分支复用同一白名单
func IsSystemOperator(operator string) bool {
	return isSystemOperator(operator)
}
