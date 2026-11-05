package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
)

// ModelTemplateParams 是 das-python-forecast 的 POST /api/upload_model/download 入参。
//
// 字段与上游约定严格一致（snake_case）：
//   - mrid                业务标识（台区 / 区域 mrid）；
//   - model_type          模型族，例如 "Photovoltaic"；
//   - algorithm_type      算法族，例如 "LSTM"；
//   - is_variable_length  是否变长模型。
type ModelTemplateParams struct {
	Mrid             string `json:"mrid"`
	ModelType        string `json:"model_type"`
	AlgorithmType    string `json:"algorithm_type"`
	IsVariableLength bool   `json:"is_variable_length"`
}

// Validate 校验必填字段；nil 表示通过。
//
// 说明：is_variable_length 为 bool，缺省 false 即可，故不参与必填校验。
func (p *ModelTemplateParams) Validate() error {
	if p == nil {
		return errors.New("下载模版参数为空")
	}
	if p.Mrid == "" {
		return errors.New("mrid 不能为空")
	}
	if p.ModelType == "" {
		return errors.New("model_type 不能为空")
	}
	if p.AlgorithmType == "" {
		return errors.New("algorithm_type 不能为空")
	}
	return nil
}

// ModelTemplateResult 是 /api/upload_model/download 的透传结果。
//
// 上游有两种可能的响应形态，均在此统一承载：
//  1. 二进制文件流（Content-Type 非 JSON）：Content 为模板文件字节，
//     ContentDisposition 为上游原始响应头，controller 据此触发浏览器下载；
//  2. JSON 响应：IsJSON=true，Payload 为原始响应体，Message 为上游提示文案。
type ModelTemplateResult struct {
	// HTTPStatus 上游响应状态码透传，便于上层区分 4xx / 5xx。
	HTTPStatus int
	// ContentType 上游响应 Content-Type。
	ContentType string
	// ContentDisposition 上游响应 Content-Disposition（可能为空）。
	ContentDisposition string
	// Content 上游直接返回二进制模板文件时的字节内容。
	Content []byte
	// Payload 上游返回 JSON 时的原始响应体。
	Payload json.RawMessage
	// IsJSON 标记上游返回的是 JSON 而不是二进制文件。
	IsJSON bool
	// Message 上游 JSON 中的 message / msg 文案（便于直接展示给前端）。
	Message string
}

// DownloadModelTemplate 转发到 das-python-forecast 的 POST /api/upload_model/download。
//
// 行为：
//   - 校验入参并以 JSON body（snake_case 字段）发送；
//   - 上游返回二进制文件 → Content 承载字节，controller 透传为浏览器下载；
//   - 上游返回 JSON → Payload 承载原始 body，由 controller 决定如何透传；
//   - 非 2xx 不在此处报错，仅通过 HTTPStatus 透传，由 service 层统一转业务错误。
func (c *ModelUploadClient) DownloadModelTemplate(ctx context.Context, params *ModelTemplateParams) (*ModelTemplateResult, error) {
	if c == nil || c.client == nil {
		return nil, errors.New("model upload client 未初始化")
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	if c.basePath == "" {
		return nil, errors.New("das-python-forecast.http.base-path 未配置")
	}

	body, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("序列化请求体失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/upload_model/download", c.basePath), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("调用上游失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取上游响应失败: %w", err)
	}

	result := &ModelTemplateResult{
		HTTPStatus:         resp.StatusCode,
		ContentType:        resp.Header.Get("Content-Type"),
		ContentDisposition: resp.Header.Get("Content-Disposition"),
	}

	if IsJSONContentType(result.ContentType) {
		result.IsJSON = true
		result.Payload = respBody
		result.Message = extractJSONMessage(respBody)
		return result, nil
	}

	result.Content = respBody
	return result, nil
}

// BusinessCode 从 JSON 响应体中提取上游业务码（code 字段）。
//
// 上游可能在 HTTP 200 里返回 code != 200 表示业务失败，
// 因此除 HTTP 状态码外还需要读这一层。
//
// 返回 0 表示未携带 code 字段（调用方按"无业务码"处理，不判失败）。
func (r *ModelTemplateResult) BusinessCode() int {
	if r == nil || !r.IsJSON || len(r.Payload) == 0 {
		return 0
	}
	var env struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(r.Payload, &env); err != nil {
		return 0
	}
	return env.Code
}

// BusinessData 从 JSON 响应体中提取 data 字段（原始形态）。
//
// 返回 (nil, false) 表示响应体没有 data 字段，调用方应回传整个响应体。
func (r *ModelTemplateResult) BusinessData() (json.RawMessage, bool) {
	if r == nil || !r.IsJSON || len(r.Payload) == 0 {
		return nil, false
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal(r.Payload, &env); err != nil {
		return nil, false
	}
	data, ok := env["data"]
	if !ok || len(data) == 0 || string(data) == "null" {
		return nil, false
	}
	return data, true
}

// IsJSONContentType 判断 Content-Type 是否为 JSON 形态。
func IsJSONContentType(contentType string) bool {
	ct := strings.ToLower(strings.TrimSpace(contentType))
	if idx := strings.Index(ct, ";"); idx >= 0 {
		ct = strings.TrimSpace(ct[:idx])
	}
	return ct == "application/json" || strings.HasSuffix(ct, "+json")
}

// extractJSONMessage 从 JSON body 中尽力提取 message / msg 文案。
// 解析失败返回空串（调用方决定兜底文案）。
func extractJSONMessage(body []byte) string {
	var env struct {
		Message string `json:"message"`
		Msg     string `json:"msg"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return ""
	}
	if env.Message != "" {
		return env.Message
	}
	return env.Msg
}

// BuildContentDisposition 生成 attachment 形式的 Content-Disposition 响应头。
//
// 文件名含中文等非 ASCII 字符时，裸写在 header 里会让部分浏览器乱码，
// 因此同时给出两个形式：
//   - filename="..."：ASCII 回退名（非法字符已剔除）；
//   - filename*=UTF-8”<percent-encoded>：RFC 5987 编码，浏览器优先采用。
func BuildContentDisposition(fileName string) string {
	asciiName := sanitizeASCIIFileName(fileName)
	encoded := url.PathEscape(fileName)
	if asciiName == "" {
		return fmt.Sprintf(`attachment; filename*=UTF-8''%s`, encoded)
	}
	return fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, asciiName, encoded)
}

// sanitizeASCIIFileName 剔除文件名里的非 ASCII 字符与引号，得到可安全写入 header 的回退名。
func sanitizeASCIIFileName(fileName string) string {
	var b strings.Builder
	for _, r := range fileName {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.' || r == '-' || r == '_' || r == ' ':
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// ExtractFileName 从 Content-Disposition 响应头中解析文件名。
//
// 兼容两种写法：
//   - filename="model.onnx"
//   - filename*=UTF-8”%E6%A8%A1%E6%9D%BF.onnx
//
// 解析不到时返回空串，由调用方决定默认文件名。
func ExtractFileName(contentDisposition string) string {
	if contentDisposition == "" {
		return ""
	}
	_, params, err := mime.ParseMediaType(contentDisposition)
	if err != nil {
		return ""
	}
	if name := params["filename"]; name != "" {
		return name
	}
	if ext := params["filename*"]; ext != "" {
		// 形如 UTF-8''%E4%B8%AD%E6%96%87.txt
		if idx := strings.LastIndex(ext, "''"); idx >= 0 {
			if decoded, decErr := url.PathUnescape(ext[idx+2:]); decErr == nil {
				return decoded
			}
		}
	}
	return ""
}
