# 错误码

！！系统错误码列表，由 `codegen -type=int -doc` 命令生成，不要对此文件做任何更改。

## 功能说明

如果返回结果中存在 `code` 字段，则表示调用 API 接口失败。例如：

```json
{
  "code": 100101,
  "message": "数据库错误"
}
```

上述返回中 `code` 表示错误码，`message` 表示该错误的具体信息。每个错误同时也对应一个 HTTP 状态码，比如上述错误码对应了 HTTP 状态码 500(服务器错误)。

## 错误码列表

BDS-Server 系统支持的错误码列表如下：

| Identifier | Code | HTTP Code | Description |
| ---------- | ---- | --------- | ----------- |
| ErrSuccess | 100001 | 200 | OK. |
| ErrUnknown | 100002 | 500 | 服务器错误 |
| ErrBind | 100003 | 400 | 绑定参数错误 |
| ErrValidation | 100004 | 400 | 参数检验失败 |
| ErrTokenInvalid | 100005 | 401 | Token 不合法 |
| ErrPageNotFound | 100006 | 404 | 找不到页面 |
| ErrRecordNotFound | 100007 | 404 | 找不到记录 |
| ErrCallApi | 100008 | 400 | 调用接口错误 |
| ErrUnrealized | 100009 | 400 | 方法未实现 |
| ErrDatabase | 100101 | 500 | 数据库错误 |
| ErrRecordExist | 100102 | 400 | 记录已存在 |
| ErrNoLogin | 5002 | 401 | 未登录 |
| ErrLoginExpire | 5003 | 401 | 用户信息过期，请重新登录 |
| ErrPermissionDenied | 5004 | 403 | 抱歉，您当前没有访问权限 |
| ErrLackOfToken | 5005 | 401 | 缺少token，请检查并重新登录 |
| ErrExpired | 5006 | 401 | Token 已失效 |
| ErrEncrypt | 100206 | 401 | 加密错误 |
| ErrSignatureInvalid | 100207 | 401 | 签名不合法 |
| ErrPasswordIncorrect | 100208 | 401 | 密码不正确 |
| ErrEncodingFailed | 100301 | 500 | 编码错误 |
| ErrDecodingFailed | 100302 | 500 | 解码错误 |
| ErrInvalidJSON | 100303 | 500 | JSON格式不正确 |
| ErrEncodingJSON | 100304 | 500 | JSON序列化错误 |
| ErrDecodingJSON | 100305 | 500 | JSON反序列化错误 |
| ErrInvalidYaml | 100306 | 500 | Yaml格式不正确 |
| ErrEncodingYaml | 100307 | 500 | Yaml序列化错误 |
| ErrDecodingYaml | 100308 | 500 | Yaml反序列化错误 |
| ErrUserNotFound | 110001 | 404 | 用户位未找到 |
| ErrUserAlreadyExist | 110002 | 400 | 用户已存在 |

