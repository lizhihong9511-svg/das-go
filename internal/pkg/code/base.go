// @File base.go
// @Description 定义通用的业务错误码
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package code

//go:generate codegen -type=int -doc -output ../../../docs/error_code_generated.md

// createsnowflake: 公共模块错误码 以10开头
const (
	// ErrSuccess - 200: OK.
	ErrSuccess int = iota + 100001

	// ErrUnknown - 500: 服务器错误
	ErrUnknown

	// ErrBind - 400: 绑定参数错误
	ErrBind

	// ErrValidation - 400: 参数检验失败
	ErrValidation

	// ErrTokenInvalid - 401: Token 不合法
	ErrTokenInvalid

	// ErrPageNotFound - 404: 找不到页面
	ErrPageNotFound

	// ErrRecordNotFound - 404: 找不到记录
	ErrRecordNotFound

	// ErrCallApi - 400: 调用接口错误
	ErrCallApi
	// ErrUnrealized - 400: 方法未实现
	ErrUnrealized
)

// ErrTranslationUnavailable - 200: 翻译暂不可用，请稍后重试。
const ErrTranslationUnavailable int = 100010

// createsnowflake: 数据库错误
const (
	// ErrDatabase - 500: 数据库错误
	ErrDatabase int = iota + 100101
	// ErrRecordExist - 400: 记录已存在
	ErrRecordExist
)

// 这一组错误与用户中心的统一
// createsnowflake: 认证和授权错误
const (
	// ErrNoLogin - 401: 未登录
	ErrNoLogin int = iota + 5002

	// ErrLoginExpire - 401: 用户信息过期，请重新登录
	ErrLoginExpire

	// ErrPermissionDenied - 403: 抱歉，您当前没有访问权限
	ErrPermissionDenied

	// ErrLackOfToken - 401: 缺少token，请检查并重新登录
	ErrLackOfToken

	// ErrExpired - 401: Token 已失效
	ErrExpired

	// ErrEncrypt - 401: 加密错误
	ErrEncrypt int = iota + 100201

	// ErrSignatureInvalid - 401: 签名不合法
	ErrSignatureInvalid

	// ErrPasswordIncorrect - 401: 密码不正确
	ErrPasswordIncorrect
)

// createsnowflake: 编码/解码错误
const (
	// ErrEncodingFailed - 500: 编码错误
	ErrEncodingFailed int = iota + 100301

	// ErrDecodingFailed - 500: 解码错误
	ErrDecodingFailed

	// ErrInvalidJSON - 500: JSON格式不正确
	ErrInvalidJSON

	// ErrEncodingJSON - 500: JSON序列化错误
	ErrEncodingJSON

	// ErrDecodingJSON - 500: JSON反序列化错误
	ErrDecodingJSON

	// ErrInvalidYaml - 500: Yaml格式不正确
	ErrInvalidYaml

	// ErrEncodingYaml - 500: Yaml序列化错误
	ErrEncodingYaml

	// ErrDecodingYaml - 500: Yaml反序列化错误
	ErrDecodingYaml
)

const (
	ErrBusinessCode = 9999
)
