// @File
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

// 本服务允许的 http 状态码
// StatusOK                           = 200 // RFC 7231, 6.3.1
// StatusBadRequest                   = 400 // RFC 7231, 6.5.1
// StatusUnauthorized                 = 401 // RFC 7235, 3.1
// StatusForbidden                    = 403 // RFC 7231, 6.5.3
// StatusNotFound                     = 404 // RFC 7231, 6.5.4
// StatusInternalServerError          = 500 // RFC 7231, 6.6.1

// Package code 定义本服务业务错误码
// 错误码会返回给用户，主要用于展示错误类型，以定位错误问题
// 规则: 错误码为六位整数,
// 错误代码说明, 例子: 100101
// 10: 服务
// 01: 某个服务下的某个模块
// 01: 模块下的错误码序号，每个模块可以注册100个错误
package code
