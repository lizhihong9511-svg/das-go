// @File options.go
// @Description
// @Author  wuhanqin

// Package options contains flags and options for initializing an das-forecast-server
package options

import (
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/json"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// Options das-forecast-server 所需要的配置
// 仅保留 数据库、Redis、MQTT 三项能力所需的最小配置字段。
type Options struct {
	GenericServerRunOptions *genericoptions.ServerRunOptions       `json:"server"   mapstructure:"server"`
	InsecureServing         *genericoptions.InsecureServingOptions `json:"insecure" mapstructure:"insecure"`
	Log                     *log.Options                           `json:"log"      mapstructure:"log"`
	FeatureOptions          *genericoptions.FeatureOptions         `json:"feature"  mapstructure:"feature"`
	SkywalkingOptions       *genericoptions.SkywalkingOptions      `json:"skywalking" mapstructure:"skywalking"`
	DatabaseOptions         *genericoptions.MySQLOptions           `json:"database"    mapstructure:"database"`
	MQTTOptions             *genericoptions.MQTTOptions            `json:"mqtt" mapstructure:"mqtt"`

	// 预测模型 Excel 文件上传根目录。
	//   - 用于 /config/forecast/model/importExcel 接口保存用户上传的 Excel 训练数据文件；
	//   - 文件命名规则：{id}_{YYYYMMDDHHMMSS}.xlsx；
	//   - 保存完整路径会回写到 t_base_forecast_model.excel_path 字段，便于后续按模型定位文件。
	//   - 为空时 service 层使用默认值 "./uploads/forecast/excel/"。
	ForecastExcelUploadPath string `json:"forecast_excel_upload_path" mapstructure:"forecast_excel_upload_path"`

	// 训练服务 URL 表（按 (model_type, algorithm_type) 组合路由）。
	//   - key 形如 "{model_type}:{algorithm_type}"，例 "load:lstm"、"weather:cnn"；
	//   - value 为上游训练服务的完整 URL（含 http(s):// 前缀）；
	//   - 未配置任何 key 时所有训练请求直接拒绝。
	//   - 配置示例：
	//     forecast_train_urls:
	//       load:lstm: "http://algo-train.internal/v1/load/lstm/train"
	//       load:cnn:  "http://algo-train.internal/v1/load/cnn/train"
	//       weather:lstm: "http://algo-train.internal/v1/weather/lstm/train"
	ForecastTrainURLs   map[string]string `json:"forecast_train_urls" mapstructure:"forecast_train_urls"`
	ForecastPredictURLs map[string]string `json:"forecast_predict_urls" mapstructure:"forecast_predict_urls"`

	// TrainResultTopic alg-train 推送训练结果消息的 MQTT 主题；本服务订阅此主题消费结果以更新模型终态。
	//   - 字段名加 mqtt 前缀是为了与通用 mqtt topic 字段区分；
	//   - 完整 yaml 形如：
	//       mqtt:
	//         train_result_topic: das/forecast/train/result
	//   - 空值时走默认值 "das/forecast/train/result"，与 alg-train 推送端约定保持一致。
	TrainResultTopic string `json:"train_result_topic" mapstructure:"train_result_topic"`
}

// NewOptions creates a new Options object with default parameters.
func NewOptions() *Options {
	return &Options{
		GenericServerRunOptions: genericoptions.NewServerRunOptions(),
		InsecureServing:         genericoptions.NewInsecureServingOptions(),
		Log:                     log.NewOptions(),
		FeatureOptions:          genericoptions.NewFeatureOptions(),
		SkywalkingOptions:       genericoptions.NewSkywalkingOptions(),
		DatabaseOptions:         genericoptions.NewMySQLOptions(),
		MQTTOptions:             genericoptions.NewMQTTOptions(),
	}
}

// ApplyTo 应用选项到 genericapiserver.Config
// 当前 forecast-server 不向 genericConfig 注入额外选项，保留为空实现。
func (o *Options) ApplyTo(c *genericapiserver.Config) error {
	return nil
}

func (o *Options) String() string {
	data, _ := json.Marshal(o)

	return string(data)
}

// Complete 对选项进行补全
// 比如在某些值缺失的情况下补充默认值
func (o *Options) Complete() error {
	if o.ForecastExcelUploadPath == "" {
		o.ForecastExcelUploadPath = "./uploads/forecast/excel/"
	}
	if o.TrainResultTopic == "" {
		o.TrainResultTopic = "das/forecast/train/result"
	}
	return nil
}

// ExcelUploadPath 的运行时持有者，避免在 service/controller/task 之间显式传 options。
//
// 启动流程：app.go 在 run() 中调用 options.SetExcelUploadPath(opts.ForecastExcelUploadPath)
// 完成注入；service 层通过 options.GetExcelUploadPath() 读取。
//
// 为什么用全局：现有 service / controller / task 都通过 service.NewService() 无参构造，
// 没办法把 options 沿调用链透下去；引入运行时全局是改动最小的方案。
// 仅在 app 启动期写入一次，运行时只读，安全。
var excelUploadPath = "./uploads/forecast/excel/"

// SetExcelUploadPath 设置 Excel 上传根目录（启动时调用一次）。
func SetExcelUploadPath(path string) {
	if path == "" {
		return
	}
	excelUploadPath = path
}

// GetExcelUploadPath 读取 Excel 上传根目录（未显式设置时返回默认值）。
func GetExcelUploadPath() string {
	return excelUploadPath
}

// trainURLs 训练服务 URL 表的运行时持有者（拷贝 map，避免上游配置改动污染运行时）。
//
// 启动流程：app.go 在 run() 中调用 options.SetTrainURLs(opts.ForecastTrainURLs)
// 完成注入；service / httpclient 通过 options.GetTrainURLs() 读取。
//
// 为什么用全局：同上（service 链无 options 透传能力）。
var trainURLs = map[string]string{}

var predictURLs = map[string]string{}

// SetTrainURLs 设置训练服务 URL 表（启动时调用一次）。空 map 也会覆盖默认值。
func SetTrainURLs(urls map[string]string) {
	// 拷贝一份，防止调用方后续修改 map 影响运行时。
	cp := make(map[string]string, len(urls))
	for k, v := range urls {
		cp[k] = v
	}
	trainURLs = cp
}

// GetTrainURLs 读取训练服务 URL 表（从未设置过时会得到空 map）。
func GetTrainURLs() map[string]string {
	return trainURLs
}

// SetPredictURLs 设置训练服务 URL 表（启动时调用一次）。空 map 也会覆盖默认值。
func SetPredictURLs(urls map[string]string) {
	// 拷贝一份，防止调用方后续修改 map 影响运行时。
	cp := make(map[string]string, len(urls))
	for k, v := range urls {
		cp[k] = v
	}
	predictURLs = cp
}

// GetPredictURLs 读取训练服务 URL 表（从未设置过时会得到空 map）。
func GetPredictURLs() map[string]string {
	return predictURLs
}
