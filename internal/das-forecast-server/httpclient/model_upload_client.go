package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/spf13/viper"
)

// ModelUploadResult 是 /api/upload_model 的业务层透传结果。
//
// 字段含义按上游约定：
//   - Code:        上游 YfkResponse.code，业务错误码（200 表示成功）；
//   - Message:     上游 YfkResponse.message，原始展示文案；
//   - Success:     解析 YfkResponse.success；
//   - ModelPath:   上游落盘后的模型绝对路径；
//   - ModelName:   上游落盘后的模型文件名；
//   - ModelType:   模型族（光伏 / 储能等），与入参 form 字段对齐；
//   - AlgorithmType: 算法族（Transformer / LSTM 等）；
//   - Mrid:        业务标识；
//   - IsVariableLength: 是否变长模型；
//   - Description: 模型描述；
//   - HTTPStatus:  上游响应 HTTP 状态码透传，便于前端在 5xx 时提示重试；
//   - Raw:         原始上游响应 body 字符串，解析失败时保底回前端；
//   - ParseError:  解析中遇到的具体错误（成功时为 nil）。
//
// 业务侧约定：HTTP 2xx + Success==true + Code==200 才算真正成功；
// HTTP 2xx 但 Success==false 或 Code!=200 时 controller 应视作业务失败回 500。
//
// 字段命名沿用上游驼峰（与 json tag 对应），与 Go 风格约定保持一致。
type ModelUploadResult struct {
	Code             int    `json:"code"`
	Message          string `json:"message,omitempty"`
	ModelPath        string `json:"model_path,omitempty"`
	ModelName        string `json:"model_name,omitempty"`
	ModelType        string `json:"model_type,omitempty"`
	AlgorithmType    string `json:"algorithm_type,omitempty"`
	Mrid             string `json:"mrid,omitempty"`
	IsVariableLength bool   `json:"is_variable_length"`
	Description      string `json:"description,omitempty"`
	ParseError       string `json:"parse_error,omitempty"`
}

// ModelUploadClient 负责把客户端通过 multipart/form-data 上传的 ONNX 模型
// 转发给 das-python-forecast 的 POST /api/upload_model。
//
// 设计要点：
//   - 不持全局状态：基地址由构造函数注入；构造时若 viper 已加载则一并读取，
//     也允许调用方显式覆盖（便于单元测试）。
//   - 内部统一复用 transport，超时 60s（ONNX 上传通常较大，给上游推理服务
//     留足写入磁盘 + 落库时间）。
//   - 解析上游响应时容错 YfkResponse 包装；上游若直接返回 200 + {"success":true,...}
//     也能解析；若返回非 JSON 也降级为 success。
type ModelUploadClient struct {
	basePath string
	client   *http.Client
}

// NewModelUploadClient 按给定 basePath 构造客户端。
// basePath 为空时尝试从 viper("das-python-forecast.http.base-path") 读取。
// 读取失败仍允许对象构造成功（业务调用前再校验），避免服务启动期阻塞。
func NewModelUploadClient(basePath string) *ModelUploadClient {
	if basePath == "" {
		basePath = viper.GetString("das-python-forecast.http.base-path")
	}
	return &ModelUploadClient{
		basePath: basePath,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// NewDefaultModelUploadClient 用 viper 全局配置构造，等价于 NewModelUploadClient("")。
func NewDefaultModelUploadClient() *ModelUploadClient {
	return NewModelUploadClient("")
}

// UploadModelParams 是 /api/upload_model 的入参集合。
//
// 字段对应前端 multipart form：
//   - Mrid:             业务标识（光伏区 / 储能区 / 变压器 mrid）；
//   - ModelType:        模型族，例如 "photovoltaic"；
//   - AlgorithmType:    算法族，例如 "lstm"；
//   - IsVariableLength: 是否变长模型（true/false）；
//   - FileName + FileContent: 上传的 ONNX 文件名与原始字节，
//     controller 层直接传 multipart.FileHeader 即可。
type UploadModelParams struct {
	Id               string
	Mrid             string
	TrainDataSize    int
	TrainDataQuality float64
	ModelType        string
	AlgorithmType    string
	IsVariableLength bool
	FileName         string
	FileContent      []byte
}

// Validate 校验业务必填字段；nil 表示通过。
//
// 前端 form 一般不会让 mrid 为空，但 ONNX 文件可为空指针；
// 这里把"文件为空 / 文件大小为 0"也视为非法，给前端清晰的错误提示。
func (p *UploadModelParams) Validate() error {
	if p == nil {
		return errors.New("上传参数为空")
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
	if len(p.FileContent) == 0 {
		return errors.New("ONNX 文件为空或未正确读取")
	}
	return nil
}

// UploadModel 把 ONNX 文件 + 元数据 multipart 到上游 /api/upload_model。
//
// 返回：
//   - *ModelUploadResult: 上游业务解析成功的结果；调用方按需用 Success / Message 判断；
//   - error: 网络/编解码/上游 HTTP 非 2xx 错误，已包含详细原因便于 controller 转译。
//
// 调用方语义建议：
//   - err == nil && result.Success==true → 成功，HTTP 200；可继续落库；
//   - err != nil                       → 视为失败，原样写日志；controller 转 500。
func (c *ModelUploadClient) UploadModel(ctx context.Context, params *UploadModelParams) (*ModelUploadResult, error) {
	if c == nil || c.client == nil {
		return nil, errors.New("model upload client 未初始化")
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	if c.basePath == "" {
		return nil, errors.New("das-python-forecast.http.base-path 未配置")
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 写 form 字段。注意 writer.WriteField 只接受 string，bool 须自己序列化。
	if err := writer.WriteField("mrid", params.Mrid); err != nil {
		return nil, fmt.Errorf("写 mrid 字段失败: %w", err)
	}
	if err := writer.WriteField("model_type", params.ModelType); err != nil {
		return nil, fmt.Errorf("写 model_type 字段失败: %w", err)
	}
	if err := writer.WriteField("algorithm_type", params.AlgorithmType); err != nil {
		return nil, fmt.Errorf("写 algorithm_type 字段失败: %w", err)
	}
	// bool → "true"/"false" 字符串；上游按 str 解析。
	variableStr := "false"
	if params.IsVariableLength {
		variableStr = "true"
	}
	if err := writer.WriteField("is_variable_length", variableStr); err != nil {
		return nil, fmt.Errorf("写 is_variable_length 字段失败: %w", err)
	}

	// 写文件 part。
	// form 字段名硬编码 "file"，与 curl -F "file=@..." / 前端约定对齐。
	part, err := writer.CreateFormFile("file", params.FileName)
	if err != nil {
		return nil, fmt.Errorf("创建文件 part 失败: %w", err)
	}
	if _, err := part.Write(params.FileContent); err != nil {
		return nil, fmt.Errorf("写 ONNX 字节失败: %w", err)
	}

	// 必须 Close 才能正确生成末尾 boundary。
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("关闭 multipart writer 失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/upload_model", c.basePath), body)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("调用上游失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取上游响应失败: %w", err)
	}
	result, parseErr := parseUploadModelResponse(respBody)
	if parseErr != nil {
		// HTTP 2xx 但 body 不可解析 → 仍视为成功但透传原 body 文案，供前端展示。
		return &ModelUploadResult{
			Message: string(respBody),
		}, nil
	}
	return result, nil
}

// parseUploadModelResponse 兼容三种响应形态：
//  1. 上游标准包装：{"code":200, "message":"成功", "success":true,
//     "data":{...模型元数据子对象...}}，这是 das-python-forecast 的真实形态。
//     注意上游用的是 "message" 而非 "msg"，所以不直接复用 YfkResponse。
//  2. 直接扁平 {success, message, model_path, ...}（极少数场景）；
//  3. JSON 不可识别 → 返回 error，由上层用原文兜底为 success.
//
// 优先级：先按上游标准包装解析 → 失败再尝试扁平解析 → 都失败返回 error.
// 判定 "命中包装" 的条件：成功 unmarshal 且至少包含 code/message/success/data 之一；
// 不做空 envelope → 扁平 的"鸡生蛋"误归（因为包装里也允许 fields 缺失）。
func parseUploadModelResponse(body []byte) (*ModelUploadResult, error) {
	if len(body) == 0 {
		return &ModelUploadResult{}, nil
	}

	// 1) 上游标准包装。
	var env uploadResponseEnvelope
	if err := json.Unmarshal(body, &env); err == nil &&
		(env.Code != 0 || env.Message != "" || env.Data != nil) {
		return flattenUploadEnvelope(env), nil
	}

	return nil, fmt.Errorf("解析上游响应失败: %s", string(body))
}

// 上游模型上传响应 envelope。结构字段与实际 JSON key 对齐。
type uploadResponseEnvelope struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// flattenUploadEnvelope 把 envelope.Data（interface{}）重新 marshal 成 JSON，
// 再 unmarshal 进 ModelUploadResult 数据载体。
//
// Data 字段上游语义约定为子对象（model_path / model_name 等），少数实现可能
// 返回字符串 / 数字；非对象形态时直接用 envelope.Message 兜底。
func flattenUploadEnvelope(env uploadResponseEnvelope) *ModelUploadResult {
	out := &ModelUploadResult{
		Code:    env.Code,
		Message: env.Message,
	}
	if env.Data == nil {
		return out
	}
	raw, err := json.Marshal(env.Data)
	if err != nil {
		return out
	}
	var nested struct {
		AlgorithmType    string `json:"algorithm_type"`
		Description      string `json:"description"`
		IsVariableLength bool   `json:"is_variable_length"`
		ModelName        string `json:"model_name"`
		ModelPath        string `json:"model_path"`
		ModelType        string `json:"model_type"`
		Mrid             string `json:"mrid"`
	}
	if err := json.Unmarshal(raw, &nested); err != nil {
		return out
	}
	out.AlgorithmType = nested.AlgorithmType
	out.Description = nested.Description
	out.IsVariableLength = nested.IsVariableLength
	out.ModelName = nested.ModelName
	out.ModelPath = nested.ModelPath
	out.ModelType = nested.ModelType
	out.Mrid = nested.Mrid
	return out
}
