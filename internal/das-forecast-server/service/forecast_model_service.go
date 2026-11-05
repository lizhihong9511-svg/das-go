package service

import (
	contextpkg "context"
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/common"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/options"
	"git.utapp.cn/das-go/internal/das-forecast-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/spf13/viper"

	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type forecastModelService struct {
	srv srv_interface.Server
}

func newForecastModelService(srv srv_interface.Server) srv_interface.ForecastModelService {
	return &forecastModelService{
		srv: srv,
	}
}

// 训练开关配置 key。集中常量便于跨文件引用 + 单测 mock。
const (
	forecastTrainEnabledKey     = "forecast_train.enabled"
	forecastTrainDenyMessageKey = "forecast_train.deny_message"
	forecastTrainDefaultDeny    = "训练入口已被关闭（forecast_train.enabled=false），如需训练请在配置文件 / 环境变量中开启"
)

// isTrainEnabled 读 forecast_train.enabled 配置。
//
// 语义：
//   - 未配置时视为 true（向后兼容，避免升级后默认禁用训练）；
//   - 配置非 bool（typo / 误填）时也视为 true + log warn，
//     避免 typo 误禁用训练流程；warn 引导运维核对。
//
// 调用代价：仅一次 viper map 查找，可忽略。
func isTrainEnabled() bool {
	if !viper.IsSet(forecastTrainEnabledKey) {
		return true
	}
	// 走 IsSet 路径时直接取原始字符串解析，避免 viper.GetBool 对
	// "ture"/"yes" 这类 typo 静默返回 false 导致训练被误禁用。
	raw := viper.GetString(forecastTrainEnabledKey)
	switch raw {
	case "true", "True", "TRUE", "1", "yes", "YES", "on", "ON":
		return true
	case "false", "False", "FALSE", "0", "no", "NO", "off", "OFF":
		return false
	case "":
		// 留空按开启处理（与未配置一致）。
		return true
	default:
		log.Warnf("forecast_train.enabled=%q 解析为非 bool，按开启处理（请改为 true / false）", raw)
		return true
	}
}

// trainDenyMessage 读 forecast_train.deny_message 配置；留空用默认文案。
func trainDenyMessage() string {
	msg := viper.GetString(forecastTrainDenyMessageKey)
	if msg == "" {
		return forecastTrainDefaultDeny
	}
	return msg
}

func (f forecastModelService) Add(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel) (bool, error) {
	//给id赋值使用雪花id格式，确保唯一性
	t.ID = common.GenerateID()
	t.CreateTime = time.Now().Format("2006-01-02 15:04:05")
	err := f.srv.Store().GetGORMDB().WithContext(context).Create(t).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// UploadModel 把 multipart 入参透明转发到 das-python-forecast 的 /api/upload_model，
// 并在 DB 预检通过后把台账行刷新为"已就绪"状态。
//
// 设计要点：
//   - 入参 params 由 controller 层从 multipart 解析后注入；service 层不再二次读 form。
//   - 转发通过 httpclient.NewDefaultModelUploadClient()，基地址由配置
//     viper("das-python-forecast.http.base-path") 提供，与训练 / 预测共享同一服务。
//   - 存在性预检 + 落库：
//     1) 先按 (mrid, model_type, algorithm_type) 在 DB 查台账行；不存在直接报错，
//     避免 ONNX 上传到上游后无台账可引用、变成孤儿文件；
//     2) 上游成功落盘 ONNX 后，用预检的 id 更新台账行：
//     status=Ready + model_name + model_path + training_data_size + training_data_quality + apply_time=now，
//     让 ManualPredict / 定时任务能立即使用本次上传的模型文件。
func (f forecastModelService) UploadModel(context *gin.Context, params *httpclient.UploadModelParams) (*httpclient.ModelUploadResult, error) {
	if params == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "上传参数为空")
	}
	// 0. 存在性预检：先在 DB 里查 (mrid, model_type, algorithm_type) 对应的预测模型行，
	//    不存在直接返回业务错误 —— 避免无效 ONNX 落盘到上游（无台账可引用、变成孤儿文件）。
	existing, lookupErr := f.findModelByTuple(context, params.Mrid, params.ModelType, params.AlgorithmType)
	if lookupErr != nil {
		return nil, lookupErr
	}
	if existing == nil || existing.ID == "" {
		return nil, errors.WithCode(code.ErrBusinessCode,
			"台账不存在该模型，请先在预测模型台账创建 mrid=[%s] model_type=[%s] algorithm_type=[%s] 的记录后再上传 ONNX",
			params.Mrid, params.ModelType, params.AlgorithmType)
	}

	cli := httpclient.NewDefaultModelUploadClient()
	result, err := cli.UploadModel(context.Request.Context(), params)
	if err != nil {
		log.Errorf("UploadModel 调用上游失败: mrid=%s err=%v", params.Mrid, err)
		// 即使上游 HTTP 非 2xx，cli 也会给出 result；这里把 result 一并附带给上层，前端可见。
		return result, errors.WithCode(code.ErrBusinessCode, "上传模型到上游失败: %s", err.Error())
	}
	if result == nil || result.Code != 200 {
		log.Warnf("UploadModel 上游返回非成功: mrid=%s message=%s", params.Mrid, resultMessage(result))
		return result, nil
	}
	log.Infof("UploadModel 上传成功: mrid=%s model_path=%s", params.Mrid, result.ModelPath)

	// 1. 上游成功落盘 ONNX → 用预检拿到的 id 去更新对应预测模型行（不再次 select），
	//    置 status=Ready + 写回 model_name / model_path / training_data_size / training_data_quality + apply_time=now，
	//    让 ManualPredict / 定时任务能立即使用本次上传的模型文件。
	//    预检已通过，这里 select 不会落空；若出现 not found（极小概率：DB 行被并发删除），
	//    仅 log warn，不回滚已落盘的上游 ONNX —— 让业务方感知"上传成功"+ 运维核对台账。
	f.markModelReadyByTuple(context, existing.ID, params.TrainDataSize, params.TrainDataQuality, result.ModelName, result.ModelPath)
	return result, nil
}

// DownloadModelTemplate 把模版下载入参转发到 das-python-forecast 的
// POST /api/upload_model/download。
//
// 设计要点：
//   - 与 UploadModel 共用同一上游（das-python-forecast）与同一基地址配置；
//   - 本接口是"只读取模版"，不写台账、不落库，因此不做 UploadModel 那样的
//     台账存在性预检；
//   - 上游返回二进制模板文件时，result.Content 承载字节、result.ContentDisposition
//     承载文件名提示，由 controller 透传为浏览器下载；
//   - 上游返回 JSON 时，result.IsJSON=true、result.Payload 承载原始响应体，
//     由 controller 决定透传内容。
func (f forecastModelService) DownloadModelTemplate(context *gin.Context, params *httpclient.ModelTemplateParams) (*httpclient.ModelTemplateResult, error) {
	if params == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "模版下载参数为空")
	}

	cli := httpclient.NewDefaultModelUploadClient()
	result, err := cli.DownloadModelTemplate(context.Request.Context(), params)
	if err != nil {
		log.Errorf("DownloadModelTemplate 调用上游失败: mrid=%s err=%v", params.Mrid, err)
		return nil, errors.WithCode(code.ErrBusinessCode, "下载模版到上游失败: %s", err.Error())
	}
	if result == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "上游返回为空")
	}
	if result.HTTPStatus < 200 || result.HTTPStatus >= 300 {
		msg := result.Message
		if msg == "" {
			msg = fmt.Sprintf("上游 HTTP %d", result.HTTPStatus)
		}
		log.Warnf("DownloadModelTemplate 上游返回非成功: mrid=%s status=%d message=%s",
			params.Mrid, result.HTTPStatus, msg)
		return result, errors.WithCode(code.ErrBusinessCode, "下载模版失败: %s", msg)
	}
	// JSON 响应额外校验上游业务码：HTTP 200 但 code != 200 同样算业务失败。
	if bizCode := result.BusinessCode(); bizCode != 0 && bizCode != 200 {
		msg := result.Message
		if msg == "" {
			msg = fmt.Sprintf("上游 code %d", bizCode)
		}
		log.Warnf("DownloadModelTemplate 上游业务码非成功: mrid=%s code=%d message=%s",
			params.Mrid, bizCode, msg)
		return result, errors.WithCode(code.ErrBusinessCode, "下载模版失败: %s", msg)
	}
	log.Infof("DownloadModelTemplate 上游返回成功: mrid=%s is_json=%v size=%d",
		params.Mrid, result.IsJSON, len(result.Content))
	return result, nil
}

// findModelByTuple 按 (mrid, model_type, algorithm_type) 三元组查询预测模型台账行。
//
// 设计意图：UploadModel 的存在性预检复用与 AddWithExcel 完全相同的唯一约束，
// 避免在调用方分别维护"key 拼装 + 唯一索引"两份逻辑。
//
// 返回：找到则返回行（ID 非空），找不到 / DB 错误分别走 errors.WithCode。
func (f forecastModelService) findModelByTuple(ctx *gin.Context, mrid, modelType, algorithmType string) (*tbaseforecastmodel.TBaseForecastModel, error) {
	if mrid == "" || modelType == "" || algorithmType == "" {
		return nil, errors.WithCode(code.ErrBusinessCode,
			"台账查询参数不全: mrid=%q model_type=%q algorithm_type=%q",
			mrid, modelType, algorithmType)
	}
	db := f.srv.Store().GetGORMDB().WithContext(ctx)
	var m tbaseforecastmodel.TBaseForecastModel
	err := db.Where("mrid = ? AND model_type = ? AND algorithm_type = ?",
		mrid, modelType, algorithmType).
		Order("create_time asc").
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.WithCode(code.ErrBusinessCode, "台账查询失败: %s", err.Error())
	}
	return &m, nil
}

// resultMessage 防御性读取 result.Message，避免上游返回 nil 时崩溃。
func resultMessage(r *httpclient.ModelUploadResult) string {
	if r == nil {
		return ""
	}
	return r.Message
}

// markModelReadyByTuple 把指定 id 的预测模型置为 status=Ready 并刷元数据。
//
// 调用契约：
//  1. 入参 id 必须非空（caller 已先 select 验过存在）；
//  2. 这里不再二次 select —— 一是省一次 DB 往返，二是 pre-check 已保证存在性。
//  3. update 失败仅 log warn，不向 controller 抛错 —— ONNX 已成功落盘到上游，
//     状态错位只是 DB 层的数据治理问题，让用户感知"上传成功"+ 运维核对更友好。
//  4. 幂等：重复调用仅刷新元数据；不影响其它业务字段，与 Update() 行为一致。
func (f forecastModelService) markModelReadyByTuple(ctx *gin.Context, id string, dataSize int, dataQuality float64, modelName, modelPath string) {
	if id == "" {
		log.Error("markModelReadyByTuple: id 为空无法更新")
		return
	}
	db := f.srv.Store().GetGORMDB().WithContext(ctx)

	// 用 caller 预检的 id 精确 update；不再二次 select。
	// 不强制 status 初始值（NoTrain / Training / Fail 都允许切换到 Ready），
	// 因为本函数的语义是"模型文件已就绪"，与上游训练异步链路完全解耦。
	res := db.Model(&tbaseforecastmodel.TBaseForecastModel{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":                api.StatusReady,
			"model_name":            modelName,
			"model_path":            modelPath,
			"training_data_size":    dataSize,
			"training_data_quality": dataQuality,
			"apply_time":            time.Now().Format("2006-01-02 15:04:05"),
		})
	if res.Error != nil {
		log.Warnf("UploadModel 更新模型状态为 Ready 失败: id=%s err=%v（ONNX 已上传成功，请人工核对状态）",
			id, res.Error)
		return
	}
	if res.RowsAffected == 0 {
		// 极小概率：预检通过到 update 之间该行被并发删除；不要让用户感知到"失败"。
		log.Warnf("UploadModel 更新模型状态影响行数为 0: id=%s（可能被并发删除，ONNX 已上传成功，请人工核对）",
			id)
		return
	}
	log.Infof("UploadModel 模型已置为就绪: id=%s model_name=%s model_path=%s data_size=%d data_quality=%.4f",
		id, modelName, modelPath, dataSize, dataQuality)
}

// AddWithExcel 新增预测模型并同时保存上传的 Excel 文件到 options.ForecastExcelUploadPath。
// 流程：
//  0. 联合唯一性校验：mrid + model_type + algorithm_type 不能与已有记录重复；
//  1. 生成 id（覆盖 t.ID）；
//  2. 保存文件到 {UploadPath}/{id}_{YYYYMMDDHHMMSS}.xlsx，拿绝对路径；
//  3. 把绝对路径写入 t.ExcelPath 并 Create 到数据库；
//  4. 若数据库写入失败，回滚删除刚保存的文件，避免脏文件残留。
//
// 返回新创建的预测模型 id。
func (f forecastModelService) AddWithExcel(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel, file *multipart.FileHeader) (string, error) {
	if t == nil {
		return "", errors.WithCode(code.ErrBusinessCode, "预测模型参数为空")
	}

	db := f.srv.Store().GetGORMDB().WithContext(context)

	// 0. 联合唯一性预检：mrid + model_type + algorithm_type 不能与已有记录重复。
	//    命中则直接返回业务错误，避免后续白白落盘 Excel 与抢 id。
	var dup tbaseforecastmodel.TBaseForecastModel
	if err := db.Where("mrid = ? AND model_type = ? AND algorithm_type = ?",
		t.Mrid, t.ModelType, t.AlgorithmType).
		First(&dup).Error; err == nil {
		return "", errors.WithCode(code.ErrBusinessCode,
			"台账[%s]模型类型[%s]算法类型[%s]已存在",
			t.Mrid, t.ModelType, t.AlgorithmType)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", fmt.Errorf("联合唯一性校验失败: %w", err)
	}

	// 1. 生成 id。
	t.ID = common.GenerateID()
	//初始化都是待训练
	t.Status = api.StatusNoTrain
	t.CreateTime = time.Now().Format("2006-01-02 15:04:05")

	// 2. 解析上传目录。
	uploadDir := options.GetExcelUploadPath()
	if uploadDir == "" {
		uploadDir = "./uploads/forecast/excel/"
	}
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return "", fmt.Errorf("创建上传目录失败: %w", err)
	}

	// 3. 文件名规则：{id}_{YYYYMMDDHHMMSS}.xlsx（保留原始扩展名，空则默认 .xlsx）。
	var fileName string
	if file != nil {
		ext := filepath.Ext(file.Filename)
		if ext == "" {
			ext = ".xlsx"
		}
		fileName = fmt.Sprintf("%s_%s%s", t.Name, time.Now().Format("20060102150405"), ext)
	}
	absPath, err := filepath.Abs(filepath.Join(uploadDir, fileName))
	if err != nil {
		return "", fmt.Errorf("解析保存路径失败: %w", err)
	}

	// 4. 保存文件（仅在传入 file 时执行）。
	if file != nil {
		if err := context.SaveUploadedFile(file, absPath); err != nil {
			return "", fmt.Errorf("保存上传文件失败: %w", err)
		}
		t.ExcelPath = absPath
	}

	// 5. 落库；失败时把已保存的文件回滚删除，避免脏文件残留。
	if err := db.Create(t).Error; err != nil {
		if file != nil {
			if rmErr := os.Remove(absPath); rmErr != nil {
				log.Warnf("数据库写入失败，删除已保存文件 %s 失败: %v", absPath, rmErr)
			}
		}
		return "", fmt.Errorf("新增预测模型失败: %w", err)
	}

	return t.ID, nil
}

// Delete 按 ID 物理删除预测模型 + 联动清理关联的 Excel 文件。
//
// 修复点（之前 Delete 看起来成功但记录没真删掉的根因）：
//  1. 之前的实现不检查 RowsAffected，命中 0 行也返回 (true, nil) ——
//     如果 id 拼写或前端传参异常就完全静默成功，运维会误以为是后端 bug；
//  2. 没有联动清理 Excel 文件，删除模型后 server 上 Excel 会变成孤儿文件。
//
// 新语义：
//   - id 为空 / 模型不存在（0 行受影响）→ 业务错误；
//   - DB 删除成功后再 best-effort 删除 Excel 文件，失败仅 warn 不影响业务正确性；
//   - 返回 (true, nil)。
func (f forecastModelService) Delete(context *gin.Context, id string) (bool, error) {
	if id == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	db := f.srv.Store().GetGORMDB().WithContext(context)

	// 1. 先把记录查出来，拿到 excel_path（用于删除后清理文件）。
	var existing tbaseforecastmodel.TBaseForecastModel
	if err := db.Where("id = ?", id).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
		}
		return false, err
	}

	// 2. 物理删除。
	res := db.Where("id = ?", id).Delete(&tbaseforecastmodel.TBaseForecastModel{})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		// 防御性：刚才 First 明明命中，这里却说没删掉 —— 通常意味着并发删除。
		return false, errors.WithCode(code.ErrBusinessCode, "预测模型已被并发删除")
	}

	// 3. 联动清理 Excel 文件（best-effort，失败仅记日志）。
	if existing.ExcelPath != "" {
		if rmErr := os.Remove(existing.ExcelPath); rmErr != nil && !os.IsNotExist(rmErr) {
			log.Warnf("清理已删除模型的 Excel 文件 %s 失败: %v（数据库记录已删除，运维可手动清理）", existing.ExcelPath, rmErr)
		}
	}

	return true, nil
}

// statusApply 模型启用后的状态值（业务约定，与 prediction_task 里的 status='Apply' 过滤对齐）。
const statusApply = "Apply"

// Apply 启用模型：仅更新 status="Apply" 与 apply_time=now，不动其他业务字段。
//
// 设计动机：
//   - 老 Update 也能把 status 改成 Apply 并刷新 apply_time，但同时还会覆盖
//     model_name / description / mrid，与"应用"的最小动作语义不符；
//   - 前端"应用"按钮只需要确认这次启用动作，把整行覆盖能力暴露给它既不安全
//     也容易被误用；
//   - 单独接口便于将来加审计 / 鉴权 / 业务事件通知。
//
// 语义：
//   - id 为空 → 业务错误；
//   - 模型不存在 → 业务错误；
//   - 幂等：重复 Apply 仅刷新 apply_time（前端可重复点击）。
func (f forecastModelService) Apply(context *gin.Context, id string) (bool, error) {
	if id == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	db := f.srv.Store().GetGORMDB().WithContext(context)

	// 1. 先查记录存在性，给前端更精确的错误。
	var existing tbaseforecastmodel.TBaseForecastModel
	if err := db.Where("id = ?", id).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
		}
		return false, err
	}

	// 2. 仅更新状态与应用时间。
	existing.Status = api.StatusApply
	existing.ApplyTime = time.Now().Format("2006-01-02 15:04:05")
	if err := db.Save(&existing).Error; err != nil {
		return false, fmt.Errorf("更新模型应用状态失败: %w", err)
	}
	return true, nil
}

// manualPredictTimeout 手动预测整体超时上限。
//
// 单次预测链路较长：查历史（跨月子表）→ 拉两次气象 → 调上游预测 → 落库（按月分表建表 + 覆盖写）。
// 给 10 分钟余量；超时后 ctx 取消，各步 DB / HTTP 调用会相应返回 context deadline 错误，
// 不会出现任务悬挂。
const manualPredictTimeout = 10 * time.Minute

// ManualPredictById 按模型 id 手动触发一次预测并落库，返回落库条数。
//
// 行为链路（不依赖 task 包，本方法自包含一套完整实现）：
//  1. 按 id 查模型，校验存在且 status='Apply'（未应用的模型禁止预测，避免对未训练完成的模型发起请求）；
//  2. 按今日 00:00 为锚点取过去 manualPredictLookbackDays 天（7 天 = 672 点）历史功率；
//  3. 拉历史实测气象填入每点 temp / irradiance，拉目标日预测气象（96 点）；
//  4. 按 (model_type, algorithm_type) 路由到上游预测接口（如 Photovoltaic:Transform:fixedNd）；
//  5. 解析结果落库 forecast_data_YYYYMM（同 model_name + create_time 覆盖写，天然幂等，
//     重复手动预测不会产生重复行）。
//
// 与定时任务（task.PredictionTask，cron "0 30 0 * * *"）的关系：
// 两者的时间窗口、数据来源、URL 路由、落库逻辑完全一致，因此产出数据同构、可互相覆盖；
// 差别仅在于本方法只处理单个模型、由HTTP 请求触发而非定时调度。
//
// 错误语义：id 为空 / 模型不存在 / status 非 Apply / 预测链路失败，一律返回带业务码的错误，
// 由 controller 统一转成响应，不在此处吞异常。
func (f forecastModelService) ManualPredictById(context *gin.Context, id string) (int, error) {
	if id == "" {
		return 0, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}

	// 1. 按 id 查模型，校验存在性与应用状态。
	var model tbaseforecastmodel.TBaseForecastModel
	if err := f.srv.Store().GetGORMDB().WithContext(context).
		Where("id = ?", id).
		First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
		}
		return 0, err
	}
	if model.Status != api.StatusApply {
		return 0, errors.WithCode(code.ErrBusinessCode,
			"模型未应用（当前 status=%s），请先执行应用操作", model.Status)
	}

	// 2. model_type 白名单校验：气象 / 未知类型不接入历史数据通道。
	//    显式报错而非静默跳过，避免新增 model_type 拼写错误时前端只看到"落库0 条"而无从排查。
	if err := validateManualPredictModelType(model.ModelType); err != nil {
		return 0, errors.WithCode(code.ErrBusinessCode, "%v", err)
	}

	// 3. 时间窗口：按今日 00:00 对齐（与定时任务一致）。
	//    - 历史窗口 = [今日-7天 00:00, 今日 00:00)：7*96 = 672 个15min 桶；
	//    - 预测气象 / 目标日 = [今日 00:00, 明日 00:00)：96 点。
	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	anchor := dayStart.Format("2006-01-02 15:04:05")
	histStart := dayStart.AddDate(0, 0, -manualPredictLookbackDays).Format("2006-01-02 15:04:05")
	forecastEnd := dayStart.AddDate(0, 0, 1).Format("2006-01-02 15:04:05")

	log.Infof("手动预测开始: id=%s mrid=%s model_type=%s algorithm_type=%s, 历史窗口 [%s, %s)",
		id, model.Mrid, model.ModelType, model.AlgorithmType, histStart, anchor)

	// 4. 超时上下文：gin.Context 不是 context.Context，取其内嵌的 Request.Context()。
	//    不剥离请求取消 —— 前端断开即放弃本次预测，属于同步接口的预期语义。
	execCtx, cancel := contextpkg.WithTimeout(context.Request.Context(), manualPredictTimeout)
	defer cancel()

	// 5. 查历史功率并归一化为 15min 整桶（672 点）。
	histRows, err := f.srv.HistoryRealDataService().List(context, api.HistoryRealDataQueryDTO{
		Mrid:      model.Mrid,
		ModelType: model.ModelType,
		StartTime: histStart,
		EndTime:   anchor,
	})
	if err != nil {
		return 0, errors.WithCode(code.ErrBusinessCode, "查询历史实时库失败: %v", err)
	}
	loadPoints := make([]*api.TrainLoadPoint, 0, len(histRows))
	for _, r := range histRows {
		if r == nil || r.RecordTime == "" {
			continue
		}
		loadPoints = append(loadPoints, &api.TrainLoadPoint{Time: r.RecordTime, Power: r.Value})
	}
	histPoints, err := normalizeManualPredictBuckets(loadPoints, anchor, manualPredictLookbackDays)
	if err != nil {
		return 0, errors.WithCode(code.ErrBusinessCode, "%v", err)
	}

	// 6. 拉气象：历史实测（archive）填入每个历史点；目标日预测气象作为 forecast 入参。
	//    气象缺失不阻断 —— 上游允许气象序列为空，按无气象预测。
	weatherSvc := f.srv.WeatherDataService()
	if histSamples, wErr := queryManualPredictWeather(weatherSvc, context, model.SubregionMrid,
		histStart, anchor, "archive"); wErr != nil {
		log.Warnf("手动预测: mrid=%s 拉取历史气象失败, 按无气象预测: %v", model.Mrid, wErr)
	} else {
		fillManualPredictWeather(histPoints, histSamples)
	}

	// 目标日预测气象作为 forecast_data 入参。
	//    每点必须自带 time：上游按"日内时刻编号"分组，
	//    靠 time 把该点定位到具体钟点，再与同时刻的 7 天历史序列配对。
	//    气象缺失不阻断 —— 上游允许协变量序列为空，按无气象预测。
	var forecastData []httpclient.ForecastPoint
	if samples, wErr := queryManualPredictWeather(weatherSvc, context, model.SubregionMrid,
		anchor, forecastEnd, ""); wErr != nil {
		log.Warnf("手动预测: mrid=%s 拉取预测气象失败, 按无气象预测: %v", model.Mrid, wErr)
	} else {
		forecastData = make([]httpclient.ForecastPoint, 0, len(samples))
		for _, s := range samples {
			forecastData = append(forecastData, httpclient.ForecastPoint{
				Time:       s.Time,
				Temp:       s.Temp,
				Irradiance: s.Irradiance,
			})
		}
	}

	// 7. 调上游预测接口（按 model_type:algorithm_type 路由 URL）。
	result, err := httpclient.NewDefaultPredictionClient().Forecast(
		execCtx, model.ModelType, model.AlgorithmType, model.Mrid,
		histPoints, forecastData, anchor,
	)
	if err != nil {
		return 0, errors.WithCode(code.ErrBusinessCode, "调用预测接口失败: %v", err)
	}
	if result == nil || len(result.LoadData) == 0 {
		return 0, errors.WithCode(code.ErrBusinessCode, "预测接口未返回数据")
	}

	modelName := model.ModelName
	if result.ModelName != "" {
		modelName = result.ModelName
	}

	// 8. 解析结果并落库（时间格式异常的点跳过，不影响其余点）。
	rows := make([]*forecastdata.ForecastData, 0, len(result.LoadData))
	for _, p := range result.LoadData {
		ts, pErr := time.ParseInLocation("2006-01-02 15:04:05", p.Time, time.Local)
		if pErr != nil {
			log.Warnf("手动预测: mrid=%s 跳过时间格式异常点 %q: %v", model.Mrid, p.Time, pErr)
			continue
		}
		rows = append(rows, &forecastdata.ForecastData{
			Mrid:            model.Mrid,
			ModelName:       modelName,
			ModelType:       model.ModelType,
			RadioAreaMrid:   model.RadioAreaMrid,
			AlgorithmType:   model.AlgorithmType,
			Value:           p.Power,
			CreateTime:      ts.Format("2006-01-02 15:04:05"),
			CreateTimeStamp: ts.Unix(),
		})
	}
	if len(rows) == 0 {
		return 0, errors.WithCode(code.ErrBusinessCode, "预测结果时间格式全部异常，无有效数据")
	}

	saved, err := f.srv.ForecastDataService().BatchSave(context, rows)
	if err != nil {
		return saved, errors.WithCode(code.ErrBusinessCode, "落库失败: %v", err)
	}
	log.Infof("手动预测完成: id=%s mrid=%s 落库 %d 条 (预测 %d 点)", id, model.Mrid, saved, len(result.LoadData))
	return saved, nil
}

// ManualPredictByRange 按时间段手动触发一次预测并落库，返回落库条数。
//
// 与 ManualPredictById 的差异：不按 id 选模型，而是通过
// (mrid, modelType, algorithmType) 三元组定位预测模型台账行；
// 预测时间窗口由 startTime / endTime 指定（而非固定为"今日"）。
//
// 行为链路：
//  1. 按 (mrid, modelType, algorithmType) 查模型台账；
//  2. 以 startTime 为锚点取过去 7 天历史功率 + 实测气象；
//  3. 查 [startTime, endTime) 未来气候数据作为预测协变量；
//  4. 调上游预测接口（ForecastStrict），预测点数 = 未来气象输入点数；
//  5. 解析结果落库 forecast_data_YYYYMM。
//
// 时间约束：
//   - startTime / endTime 格式 "yyyy-MM-dd HH:mm:ss"，且须 15min 对齐；
//   - endTime > startTime；预测点数 = (endTime-startTime)/15min，
//     不要求整数天——输入多少个未来气象值就输出多少个预测值。
func (f forecastModelService) ManualPredictByRange(context *gin.Context, dto api.ManualPredictByRangeRequest) (int, error) {
	// 1. 参数校验。
	if dto.Mrid == "" {
		return 0, errors.WithCode(code.ErrBusinessCode, "mrid不能为空")
	}
	if dto.ModelType == "" {
		return 0, errors.WithCode(code.ErrBusinessCode, "modelType不能为空")
	}
	if dto.AlgorithmType == "" {
		return 0, errors.WithCode(code.ErrBusinessCode, "algorithmType不能为空")
	}
	if dto.StartTime == "" {
		return 0, errors.WithCode(code.ErrBusinessCode, "startTime不能为空")
	}
	if dto.EndTime == "" {
		return 0, errors.WithCode(code.ErrBusinessCode, "endTime不能为空")
	}

	// 2. 时间解析与校验。
	startTS, err := time.ParseInLocation("2006-01-02 15:04:05", dto.StartTime, time.Local)
	if err != nil {
		return 0, errors.WithCode(code.ErrBusinessCode, "startTime格式错误(应为 yyyy-MM-dd HH:mm:ss): %v", err)
	}
	endTS, err := time.ParseInLocation("2006-01-02 15:04:05", dto.EndTime, time.Local)
	if err != nil {
		return 0, errors.WithCode(code.ErrBusinessCode, "endTime格式错误(应为 yyyy-MM-dd HH:mm:ss): %v", err)
	}
	if startTS.Nanosecond() != 0 || startTS.Second() != 0 || startTS.Minute()%15 != 0 {
		return 0, errors.WithCode(code.ErrBusinessCode, "startTime须为15min对齐（秒/纳秒为0，分钟为0/15/30/45）")
	}
	if endTS.Nanosecond() != 0 || endTS.Second() != 0 || endTS.Minute()%15 != 0 {
		return 0, errors.WithCode(code.ErrBusinessCode, "endTime须为15min对齐（秒/纳秒为0，分钟为0/15/30/45）")
	}
	duration := endTS.Sub(startTS)
	if duration <= 0 {
		return 0, errors.WithCode(code.ErrBusinessCode, "endTime必须晚于startTime")
	}
	// 预测点数 = (endTime-startTime)/15min，不要求整数天。
	// 输入多少个未来气象值就输出多少个预测值。
	points := int(duration / (15 * time.Minute))
	if points <= 0 {
		return 0, errors.WithCode(code.ErrBusinessCode, "预测时间段至少为15min")
	}

	// 3. model_type 白名单校验。
	if err := validateManualPredictModelType(dto.ModelType); err != nil {
		return 0, errors.WithCode(code.ErrBusinessCode, "%v", err)
	}

	// 4. 查模型台账。
	model, err := f.findModelByTuple(context, dto.Mrid, dto.ModelType, dto.AlgorithmType)
	if err != nil {
		return 0, err
	}
	if model == nil {
		return 0, errors.WithCode(code.ErrBusinessCode,
			"预测模型不存在（mrid=%s modelType=%s algorithmType=%s）",
			dto.Mrid, dto.ModelType, dto.AlgorithmType)
	}

	// 5. 超时上下文。
	execCtx, cancel := contextpkg.WithTimeout(context.Request.Context(), manualPredictTimeout)
	defer cancel()

	// 6. 历史窗口 = [startTime-7d, startTime)：7*96 = 672 个 15min 桶。
	histStart := startTS.AddDate(0, 0, -manualPredictLookbackDays).Format("2006-01-02 15:04:05")
	histEnd := dto.StartTime

	log.Infof("手动预测(按时间段)开始: mrid=%s model_type=%s algorithm_type=%s, 预测窗口 [%s, %s) 共 %d 点, 历史窗口 [%s, %s)",
		dto.Mrid, dto.ModelType, dto.AlgorithmType, dto.StartTime, dto.EndTime, points, histStart, histEnd)

	// 7. 查历史功率并归一化为 15min 整桶（672 点）。
	histRows, err := f.srv.HistoryRealDataService().List(context, api.HistoryRealDataQueryDTO{
		Mrid:      dto.Mrid,
		ModelType: dto.ModelType,
		StartTime: histStart,
		EndTime:   histEnd,
	})
	if err != nil {
		return 0, errors.WithCode(code.ErrBusinessCode, "查询历史实时库失败: %v", err)
	}
	loadPoints := make([]*api.TrainLoadPoint, 0, len(histRows))
	for _, r := range histRows {
		if r == nil || r.RecordTime == "" {
			continue
		}
		loadPoints = append(loadPoints, &api.TrainLoadPoint{Time: r.RecordTime, Power: r.Value})
	}
	histPoints, err := normalizeManualPredictBuckets(loadPoints, histEnd, manualPredictLookbackDays)
	if err != nil {
		return 0, errors.WithCode(code.ErrBusinessCode, "%v", err)
	}

	// 8. 拉气象：历史实测（archive）填入每个历史点；预测时间段未来气候作为 forecast 入参。
	weatherSvc := f.srv.WeatherDataService()
	subregionMrid := model.SubregionMrid

	if histSamples, wErr := queryManualPredictWeather(weatherSvc, context, subregionMrid,
		histStart, histEnd, "archive"); wErr != nil {
		log.Warnf("手动预测(按时间段): mrid=%s 拉取历史气象失败, 按无气象预测: %v", dto.Mrid, wErr)
	} else {
		fillManualPredictWeather(histPoints, histSamples)
	}

	var forecastData []httpclient.ForecastPoint
	if samples, wErr := queryManualPredictWeather(weatherSvc, context, subregionMrid,
		dto.StartTime, dto.EndTime, ""); wErr != nil {
		log.Warnf("手动预测(按时间段): mrid=%s 拉取预测气象失败, 按无气象预测: %v", dto.Mrid, wErr)
	} else {
		forecastData = normalizeForecastWeatherBuckets(samples, dto.StartTime, points)
	}

	// 9. 调上游预测接口（ForecastStrict）：预测点数 = 未来气象输入点数，不要求整数天。
	result, err := httpclient.NewDefaultPredictionClient().ForecastStrict(
		execCtx, dto.ModelType, dto.AlgorithmType, dto.Mrid,
		&httpclient.ForecastRequest{
			StartTime:    dto.StartTime,
			LoadData:     histPoints,
			ForecastData: forecastData,
		},
	)
	if err != nil {
		return 0, errors.WithCode(code.ErrBusinessCode, "调用预测接口失败: %v", err)
	}
	if result == nil || len(result.LoadData) == 0 {
		return 0, errors.WithCode(code.ErrBusinessCode, "预测接口未返回数据")
	}

	modelName := model.ModelName
	if result.ModelName != "" {
		modelName = result.ModelName
	}

	// 10. 解析结果并落库。
	radioAreaMrid := dto.RadioAreaMrid
	if radioAreaMrid == "" {
		radioAreaMrid = model.RadioAreaMrid
	}
	rows := make([]*forecastdata.ForecastData, 0, len(result.LoadData))
	for _, p := range result.LoadData {
		ts, pErr := time.ParseInLocation("2006-01-02 15:04:05", p.Time, time.Local)
		if pErr != nil {
			log.Warnf("手动预测(按时间段): mrid=%s 跳过时间格式异常点 %q: %v", dto.Mrid, p.Time, pErr)
			continue
		}
		rows = append(rows, &forecastdata.ForecastData{
			Mrid:            dto.Mrid,
			ModelName:       modelName,
			ModelType:       dto.ModelType,
			RadioAreaMrid:   radioAreaMrid,
			AlgorithmType:   dto.AlgorithmType,
			Value:           p.Power,
			CreateTime:      ts.Format("2006-01-02 15:04:05"),
			CreateTimeStamp: ts.Unix(),
		})
	}
	if len(rows) == 0 {
		return 0, errors.WithCode(code.ErrBusinessCode, "预测结果时间格式全部异常，无有效数据")
	}

	saved, err := f.srv.ForecastDataService().BatchSave(context, rows)
	if err != nil {
		return saved, errors.WithCode(code.ErrBusinessCode, "落库失败: %v", err)
	}
	log.Infof("手动预测(按时间段)完成: mrid=%s 落库 %d 条 (预测 %d 点)", dto.Mrid, saved, len(result.LoadData))
	return saved, nil
}

// manualPredictLookbackDays 手动预测回看的历史天数（7 天 = 672 个 15min 点）。
const manualPredictLookbackDays = 7

// manualPredictBucketsPerDay 每天 96 个 15min 桶（24h × 4）。
const manualPredictBucketsPerDay = 96

// validateManualPredictModelType 校验 model_type 是否可接入预测历史通道。
//
// 支持（大小写不敏感）：Photovoltaic / PV、Load / NORMAL_LOAD、Storage、Transformer。
// 拒绝：Weather（气象模型自身即气象源，无需预测）、空串、未知类型。
//
// 与 task 包的 resolveDeviceType 规则一致，但独立实现以避免 service → task 的依赖。
// 未知类型显式报错而非静默跳过，避免 model_type 拼写错误时前端只看到"落库 0 条"无从排查。
func validateManualPredictModelType(modelType string) error {
	switch strings.ToUpper(strings.TrimSpace(modelType)) {
	case "PHOTOVOLTAIC", "PV", "LOAD", "NORMAL_LOAD", "STORAGE", "TRANSFORMER":
		return nil
	case "WEATHER", "":
		return fmt.Errorf("model_type=%q 不接入预测历史通道", modelType)
	default:
		return fmt.Errorf("未知的 model_type=%q，无法执行预测", modelType)
	}
}

// manualPredictWeatherSample 单条气象测点（统一内部格式，避免 forecast/actual 两套 model 互引）。
type manualPredictWeatherSample struct {
	Time       string  // 时刻字符串 "yyyy-MM-dd HH:mm:ss"
	Temp       float64 // 气温 ℃
	Irradiance float64 // 短波辐射 W/m²
}

// queryManualPredictWeather 按时间区间拉取气象测点（source 区分实测/预测表）。
//
// 返回按 data_time asc 排列的样本；无数据时返回空切片而非报错（调用方按"无气象"继续预测）。
func queryManualPredictWeather(
	svc srv_interface.WeatherDataService,
	gc *gin.Context,
	subregionMrid, startTime, endTime, source string,
) ([]manualPredictWeatherSample, error) {
	if svc == nil {
		return nil, nil
	}
	rows, err := svc.List(gc, api.WeatherDataQueryDTO{
		SubregionMrid: subregionMrid,
		StartTime:     startTime,
		EndTime:       endTime,
		Source:        source,
	})
	if err != nil {
		return nil, err
	}
	out := make([]manualPredictWeatherSample, 0, len(rows))
	for _, r := range rows {
		out = append(out, manualPredictWeatherSample{
			Time:       r.DataTime,
			Temp:       r.Temp,
			Irradiance: r.Radiation,
		})
	}
	return out, nil
}

// normalizeManualPredictBuckets 把历史功率归一化为 [windowEnd-days, windowEnd) 内的
// days*96 个 15min 整桶，时间升序、缺失补 0。
//
// 过滤规则：
//   - 仅保留 15min 整倍数（minute%15==0 且秒/纳秒为 0）的点；
//   - 丢弃窗口外与重复桶（同桶保留首次）；
//   - 桶数不足 days*96 时按缺测补 0（上游预测需要定长入参）。
//
// 注意：桶数严重不足（如全为 0）会让预测失去意义，故当有效点占比过低时直接报错，
// 避免用全 0 历史产出看似成功、实则无意义的预测数据。
func normalizeManualPredictBuckets(
	histRows []*api.TrainLoadPoint,
	windowEnd string,
	days int,
) ([]httpclient.HistoryLoadPoint, error) {
	anchor, err := time.ParseInLocation("2006-01-02 15:04:05", windowEnd, time.Local)
	if err != nil {
		return nil, fmt.Errorf("历史窗口右界时间格式错误(%q): %v", windowEnd, err)
	}
	if days <= 0 {
		days = manualPredictLookbackDays
	}
	windowStart := anchor.AddDate(0, 0, -days)
	bucketCount := days * manualPredictBucketsPerDay

	if len(histRows) == 0 {
		return nil, fmt.Errorf("未查询到过去%d天的历史数据（请确认历史补数任务已落库），无法预测", days)
	}

	// 1. 过滤 15min 整桶 + 去重。
	bucketToPower := make(map[int64]float64, bucketCount)
	for _, r := range histRows {
		if r == nil || r.Time == "" {
			continue
		}
		pt, pErr := time.ParseInLocation("2006-01-02 15:04:05", r.Time, time.Local)
		if pErr != nil {
			continue
		}
		// 整 15min 边界：minute ∈ {0,15,30,45} 且秒/纳秒为 0。
		if pt.Nanosecond() != 0 || pt.Second() != 0 || pt.Minute()%15 != 0 {
			continue
		}
		// 窗口外（早于windowStart 或 大于等于 anchor）→ 丢弃。
		if pt.Before(windowStart) || !pt.Before(anchor) {
			continue
		}
		// 同桶多次出现：保留首次。
		if _, exists := bucketToPower[pt.Unix()]; !exists {
			bucketToPower[pt.Unix()] = r.Power
		}
	}

	// 2. 有效点过低直接报错：全 0 或严重缺测的历史会让预测结果失去参考价值。
	//    阈值取50%，低于此值认为历史数据不可用。
	if len(bucketToPower)*2 < bucketCount {
		return nil, fmt.Errorf(
			"历史数据不足：%d天窗口应有 %d 个15min 点，实际仅 %d 个有效点，请确认历史补数任务已落库",
			days, bucketCount, len(bucketToPower))
	}

	// 3. 按时间升序输出，缺失桶补 0，保证定长。
	out := make([]httpclient.HistoryLoadPoint, 0, bucketCount)
	for i := 0; i < bucketCount; i++ {
		pt := windowStart.Add(time.Duration(i) * 15 * time.Minute)
		out = append(out, httpclient.HistoryLoadPoint{
			Time:  pt.Format("2006-01-02 15:04:05"),
			Power: bucketToPower[pt.Unix()],
		})
	}
	return out, nil
}

// fillManualPredictWeather 把历史实测气象按时刻精确填入histPoints 每点的 Temp/Irradiance。
//
// 用 time.Time Unix() 作为 map key 做 O(1) 查找；缺失的桶保持 0（与历史功率缺测补 0 语义一致）。
func fillManualPredictWeather(histPoints []httpclient.HistoryLoadPoint, samples []manualPredictWeatherSample) {
	if len(histPoints) == 0 || len(samples) == 0 {
		return
	}
	sampleByTs := make(map[int64]manualPredictWeatherSample, len(samples))
	for _, s := range samples {
		pt, err := time.ParseInLocation("2006-01-02 15:04:05", s.Time, time.Local)
		if err != nil {
			continue
		}
		sampleByTs[pt.Unix()] = s
	}
	for i := range histPoints {
		pt, err := time.ParseInLocation("2006-01-02 15:04:05", histPoints[i].Time, time.Local)
		if err != nil {
			continue
		}
		if s, ok := sampleByTs[pt.Unix()]; ok {
			histPoints[i].Temp = s.Temp
			histPoints[i].Irradiance = s.Irradiance
		}
	}
}

// normalizeForecastWeatherBuckets 把未来气候样本归一化为 [windowStart, windowStart+points*15min) 内的
// points 个 15min 整桶，缺失补 0。
//
// 与 normalizeManualPredictBuckets 类似，但输入为气象样本（temp/irradiance）而非功率，
// 缺失桶的 temp/irradiance 保持 0 值（上游按无气象降级处理）。
//
// 过滤规则：
//   - 仅保留 15min 整倍数（minute%15==0 且秒/纳秒为 0）的点；
//   - 丢弃窗口外与重复桶（同桶保留首次）；
//   - 桶数不足 points 时补零值桶（ForecastStrict 要求 forecast_data 长度 > 0）。
func normalizeForecastWeatherBuckets(
	samples []manualPredictWeatherSample,
	windowStart string,
	points int,
) []httpclient.ForecastPoint {
	if points <= 0 {
		return nil
	}
	anchor, err := time.ParseInLocation("2006-01-02 15:04:05", windowStart, time.Local)
	if err != nil {
		log.Warnf("normalizeForecastWeatherBuckets: windowStart 格式错误(%q): %v", windowStart, err)
		return nil
	}
	bucketCount := points

	// 1. 过滤 15min 整桶 + 去重。
	bucketToSample := make(map[int64]manualPredictWeatherSample, bucketCount)
	for _, s := range samples {
		pt, pErr := time.ParseInLocation("2006-01-02 15:04:05", s.Time, time.Local)
		if pErr != nil {
			continue
		}
		if pt.Nanosecond() != 0 || pt.Second() != 0 || pt.Minute()%15 != 0 {
			continue
		}
		// 窗口外（早于 anchor 或 超出 points 个 15min 桶）→ 丢弃。
		if pt.Before(anchor) || !pt.Before(anchor.Add(time.Duration(points)*15*time.Minute)) {
			continue
		}
		if _, exists := bucketToSample[pt.Unix()]; !exists {
			bucketToSample[pt.Unix()] = s
		}
	}

	// 2. 按时间升序输出，缺失桶补零值。
	out := make([]httpclient.ForecastPoint, 0, bucketCount)
	for i := 0; i < bucketCount; i++ {
		pt := anchor.Add(time.Duration(i) * 15 * time.Minute)
		s := bucketToSample[pt.Unix()]
		out = append(out, httpclient.ForecastPoint{
			Time:       pt.Format("2006-01-02 15:04:05"),
			Temp:       s.Temp,
			Irradiance: s.Irradiance,
		})
	}
	return out
}

// Update 按 ID 更新预测模型字段（先校验存在，再整行更新）
func (f forecastModelService) Update(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel) (bool, error) {
	if t == nil || t.ID == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	db := f.srv.Store().GetGORMDB().WithContext(context)

	var existing tbaseforecastmodel.TBaseForecastModel
	if err := db.Where("id = ?", t.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
		}
		return false, err
	}
	// 只覆盖可更新字段，避免传入 id 覆盖主键
	existing.ModelName = t.ModelName
	existing.Description = t.Description
	existing.Mrid = t.Mrid
	existing.Status = t.Status
	if t.Status == "Apply" {
		existing.ApplyTime = time.Now().Format("2006-01-02 15:04:05")
	}
	if err := db.Save(&existing).Error; err != nil {
		return false, err
	}
	return true, nil
}

// UpdateWithExcel 更新预测模型 +（可选）保存上传的 Excel 文件。
//
// 行为：
//  1. 校验 id 必填 + 模型存在；
//  2. file 非空时：保存到 options.ForecastExcelUploadPath/{id}_{YYYYMMDDHHMMSS}.xlsx，
//     把绝对路径写入 t.ExcelPath，再走 Save 落库；落库失败回滚删除文件；
//  3. file 为空时：仅按业务字段更新，excel_path 保持原值不变。
//  4. 落库成功后，若旧 excel_path 存在且与新路径不同，则清理旧文件，避免目录积累；
//     旧文件缺失时静默跳过，不影响业务正确性。
func (f forecastModelService) UpdateWithExcel(context *gin.Context, t *tbaseforecastmodel.TBaseForecastModel, file *multipart.FileHeader) (bool, error) {
	if t == nil || t.ID == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	db := f.srv.Store().GetGORMDB().WithContext(context)

	var existing tbaseforecastmodel.TBaseForecastModel
	if err := db.Where("id = ?", t.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
		}
		return false, err
	}
	// 记下旧文件路径，落库成功后用于清理（防止目录积累）。
	oldExcelPath := existing.ExcelPath
	existing.Description = t.Description
	existing.Mrid = t.Mrid
	existing.SubregionMrid = t.SubregionMrid
	existing.Name = t.Name
	// 2. 可选文件：保存到 {UploadPath}/{id}_{YYYYMMDDHHMMSS}.xlsx。
	var newExcelPath string
	var savedFile bool
	if file != nil {
		uploadDir := options.GetExcelUploadPath()
		if uploadDir == "" {
			uploadDir = "./uploads/forecast/excel/"
		}
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			return false, fmt.Errorf("创建上传目录失败: %w", err)
		}

		ext := filepath.Ext(file.Filename)
		if ext == "" {
			ext = ".xlsx"
		}
		fileName := fmt.Sprintf("%s_%s%s", t.Name, time.Now().Format("20060102150405"), ext)
		absPath, err := filepath.Abs(filepath.Join(uploadDir, fileName))
		if err != nil {
			return false, fmt.Errorf("解析保存路径失败: %w", err)
		}
		if err := context.SaveUploadedFile(file, absPath); err != nil {
			return false, fmt.Errorf("保存上传文件失败: %w", err)
		}
		newExcelPath = absPath
		savedFile = true
		existing.ExcelPath = absPath
	}

	// 3. 落库；失败时若上传了文件则回滚删除，避免脏文件残留。
	if err := db.Save(&existing).Error; err != nil {
		if savedFile {
			if rmErr := os.Remove(newExcelPath); rmErr != nil {
				log.Warnf("数据库更新失败，删除已保存文件 %s 失败: %v", newExcelPath, rmErr)
			}
		}
		return false, fmt.Errorf("更新预测模型失败: %w", err)
	}

	// 4. 落库成功后清理旧 Excel 文件：
	//    - 仅在本次实际上传了新文件时清理（避免误删老附件）；
	//    - 新旧路径不同才删（防御性，正常不会相等）；
	//    - 文件不存在时静默跳过（已被外部清理 / 第一次清盘路径）。
	if savedFile && oldExcelPath != "" && oldExcelPath != newExcelPath {
		if rmErr := os.Remove(oldExcelPath); rmErr != nil && !os.IsNotExist(rmErr) {
			// 文件删除失败不阻塞业务正确性（数据库已是新路径），仅记日志供运维清理。
			log.Warnf("清理旧 Excel 文件 %s 失败: %v（数据库已更新为新路径，业务无影响）", oldExcelPath, rmErr)
		}
	}
	return true, nil
}

// Get 按 ID 查询单条预测模型
func (f forecastModelService) Get(context *gin.Context, id string) (*tbaseforecastmodel.TBaseForecastModel, error) {
	if id == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	var out tbaseforecastmodel.TBaseForecastModel
	err := f.srv.Store().GetGORMDB().WithContext(context).
		Where("id = ?", id).
		First(&out).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &out, nil
}

// GetByMrid 按 Mrid 查询预测模型。
//
// 多条命中时优先取 status='Apply' 的；都没有则按 create_time asc 取最早一条。
// 用于预测定时任务按业务标识 (mrid) 拿 model_type / algorithm_type。
func (f forecastModelService) GetByMrid(context *gin.Context, mrid string) (*tbaseforecastmodel.TBaseForecastModel, error) {
	if mrid == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "mrid不能为空")
	}
	db := f.srv.Store().GetGORMDB().WithContext(context).
		Where("mrid = ?", mrid)
	// 优先取 Apply。
	var out tbaseforecastmodel.TBaseForecastModel
	err := db.Where("status = ?", "Apply").
		Order("create_time asc").
		First(&out).Error
	if err == nil {
		return &out, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	// 无 Apply 时回退到最早一条。
	if err := db.Order("create_time asc").First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &out, nil
}

func (f forecastModelService) Page(context *gin.Context, dto api.ModelQueryPageDTO) ([]*tbaseforecastmodel.TBaseForecastModel, int64, error) {
	var out []*tbaseforecastmodel.TBaseForecastModel
	query := f.srv.Store().GetGORMDB().WithContext(context).Model(&tbaseforecastmodel.TBaseForecastModel{})
	if dto.SubregionMrid != "" {
		query = query.Where("subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.ModelName != "" {
		query = query.Where("model_name LIKE ? or name LIKE ?", "%"+dto.ModelName+"%", "%"+dto.ModelName+"%")
	}
	if dto.ModelType != "" {
		query = query.Where("model_type = ?", dto.ModelType)
	}
	if dto.Status != "" {
		query = query.Where("status = ?", dto.Status)
	}
	if dto.AlgorithmType != "" {
		query = query.Where("algorithm_type = ?", dto.AlgorithmType)
	}
	if dto.StartTime != "" {
		query = query.Where("create_time >= ?", dto.StartTime)
	}
	if dto.EndTime != "" {
		query = query.Where("create_time <= ?", dto.EndTime)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&out).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return out, total, nil
}

// Train 触发模型训练：按 id 查记录 → 解析已保存的 Excel → 按 (model_type, algorithm_type)
// 路由到上游训练服务 → 上游 200 后回写训练数据量 + 状态。
//
// 失败语义（所有阶段都给业务错误）：
//   - id 为空 → 业务错误；
//   - 模型不存在 → 业务错误；
//   - excel_path 为空或文件不存在 → 业务错误；
//   - 解析失败 / 样本数 < 1344 → 业务错误；
//   - 未配置 (model_type, algorithm_type) 对应的训练 URL → 业务错误；
//   - 上游非 200 → 业务错误（携带上游 message）。
//
// 落库策略：训练成功后才回写 training_data_size / status；
// Train 训练指定预测模型（异步：函数返回 ≠ 训练完成）。
//
// 异步训练语义：
//   - 本函数只做"入队 + 状态变 Training"，训练实际执行由上游 alg-train 异步完成；
//   - 训练完成后 alg-train 通过 MQ 回调推训练结果，本服务消费方再改 status=Apply / Fail。
//   - 用户重复点击 /train 时，本函数在入口与抢占点两处拒绝。
//
// 防重入（DB 条件 update，原子 + 跨实例安全）：
//
//	入口 + 抢占点双层防护：
//	  - 入口：m.Status == Training → 直接拒绝（快速路径，避免无谓的 Excel 解析）。
//	  - 抢占：调上游之前用条件 update 原子改 status='Training' WHERE status != 'Training'，
//	    影响 0 行说明被并发请求或 MQ 抢占 → 拒绝。
//	  - 失败回滚：调上游失败时条件回滚 status（仅当 status 还是 Training 时回滚），
//	    避免冲掉 MQ 在窗口期改的 Apply / Fail。
//	  - 入队成功：保留 status=Training（已经是了）+ 落库 ModelName / TaskID / TrainingDataSize。
//	    用 Select 显式指定要保存的字段（不写 status），避免 m.Status 旧值覆盖。
//
// 已知边界：进程崩溃在抢占后、调上游前，status 会永远停在 Training。
// 需要 MQ 侧加"训练超时自动 Fail"或定时任务清扫（暂未实现）。
//
// 落库失败仅记日志，不重试也不冲销上游（训练动作已发生）。
func (f forecastModelService) Train(context *gin.Context, id string) (*httpclient.TrainResult, int, error) {
	if id == "" {
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}

	// 0. 训练开关预检：展示服务器（与其它业务共用一台机）通常训练会抢占大量 CPU/内存，
	//    直接关闭训练入口可以避免无谓的资源挤占和服务卡顿。
	//    - 配置项 forecast_train.enabled（YAML / 环境变量 FORECAST_TRAIN_ENABLED），
	//      默认 true（开启），关闭时返回明确业务错误；
	//    - 这里用 GetBool + 显式 IsSet 探测，未配置时视为开启以保持向后兼容；
	//    - 拒绝原因读 forecast_train.deny_message，留空使用默认文案。
	if !isTrainEnabled() {
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "%s", trainDenyMessage())
	}

	db := f.srv.Store().GetGORMDB().WithContext(context)

	// 1. 查模型。
	var m tbaseforecastmodel.TBaseForecastModel
	if err := db.Where("id = ?", id).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
		}
		return nil, 0, err
	}

	// 2. 入口检查：已经是 Training 状态直接拒绝（快速路径，避免无谓的 Excel 解析）。
	if m.Status == api.StatusTraining {
		return nil, 0, errors.WithCode(
			code.ErrBusinessCode,
			"该模型正在训练中（status=Training），请等待训练完成后再试",
		)
	}

	// 3. 校验 Excel 路径 + 文件存在。
	if m.ExcelPath == "" {
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "模型未上传训练数据文件")
	}
	if _, statErr := os.Stat(m.ExcelPath); statErr != nil {
		if os.IsNotExist(statErr) {
			return nil, 0, errors.WithCode(code.ErrBusinessCode, "训练数据文件不存在")
		}
		return nil, 0, fmt.Errorf("检查训练数据文件失败: %w", statErr)
	}

	// 4. 解析 Excel → {mrid, load_data}（要求 ≥14 天 × 96 点）。
	payload, err := utils.ParseTrainingExcel(m.ExcelPath, m.Mrid, nil)
	if err != nil {
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "解析训练Excel失败: %v", err)
	}

	// 5. 抢占训练位：原子条件 update（DB 层面，多实例 / 多进程都安全）。
	//    覆盖了 step 1 读 m 到 step 5 之间被 MQ / 并发请求改成 Training 的窗口。
	res := db.Model(&tbaseforecastmodel.TBaseForecastModel{}).
		Where("id = ? AND status != ?", id, api.StatusTraining).
		Update("status", api.StatusTraining)
	if res.Error != nil {
		return nil, 0, res.Error
	}
	if res.RowsAffected == 0 {
		// 抢占失败：被并发请求 / MQ 在窗口期改成 Training。
		return nil, 0, errors.WithCode(
			code.ErrBusinessCode,
			"该模型正在训练中（被并发请求或 MQ 抢占），请等待训练完成后重试",
		)
	}
	log.Infof("训练: 抢占成功 id=%s, 准备调上游", id)

	// 6. 构造训练客户端并调用上游（按 model_type:algorithm_type 路由）。
	cli := httpclient.NewDefaultTrainingClient()
	result, callErr := cli.Train(context.Request.Context(), m.ModelType, m.AlgorithmType, payload)
	if callErr != nil {
		// 6a. 条件回滚 status 到 step 1 读出的 m.Status（仅当 status 还是 Training 时才回滚），
		//     避免冲掉 MQ 在窗口期改的 Apply / Fail。回滚失败仅记日志（不影响业务正确性）。
		if m.Status != api.StatusTraining {
			rollRes := db.Model(&tbaseforecastmodel.TBaseForecastModel{}).
				Where("id = ? AND status = ?", id, api.StatusTraining).
				Update("status", m.Status)
			if rollRes.Error != nil {
				log.Warnf("训练失败后回滚 status 失败: id=%s, 原 status=%s, err=%v", id, m.Status, rollRes.Error)
			} else if rollRes.RowsAffected > 0 {
				log.Infof("训练: 调上游失败, 已回滚 status=%s id=%s", m.Status, id)
			}
		}
		return result, len(payload.LoadData), errors.WithCode(code.ErrBusinessCode, "调用训练服务失败: %v", callErr)
	}

	// 7. 入队成功：保留 status=Training（step 5 已是），落库 ModelName / TaskID / TrainingDataSize。
	//    用 Updates(map) 显式指定要保存的字段，避免 m.Status 旧值覆盖 step 5 写入的 Training。
	updates := map[string]interface{}{
		"training_data_size": len(payload.LoadData),
	}
	if result != nil {
		// 上游 data 块带回 model_name（ONNX 文件名）和 task_id（异步任务 id）。
		// 两个字段都非空时才覆盖，避免扁平响应里 model_name 为空把数据库原值洗掉。
		if result.ModelName != "" {
			updates["model_name"] = result.ModelName
		}
		if result.TaskID != "" {
			updates["task_id"] = result.TaskID
		}
	}
	if saveErr := db.Model(&tbaseforecastmodel.TBaseForecastModel{}).
		Where("id = ?", id).
		Updates(updates).Error; saveErr != nil {
		log.Warnf("训练结果回写数据库失败: id=%s, err=%v（训练已成功生效，不影响业务正确性）", id, saveErr)
	}

	log.Infof("训练: 入队成功 id=%s, status=Training（等待 MQ 回调）", id)
	return result, len(payload.LoadData), nil
}

// buildForecastData 把"未来协变量"组装成上游新协议要求的 forecast_data 列表。
//
// 新协议（优先）：直接用入参已带 time 的 forecast_data ——
// 上游按"日内时刻编号"分组，每点自带 time 才能定位到具体钟点，
// 与 load_data 中同时刻的 7 天历史序列配对成样本。
//
// 旧协议回落（兼容）：入参只给了 forecast_temp / forecast_irradiance 两个裸数组时，
// 按 start_time + 15min × 序号 派生每点时间，补齐成等价的 forecast_data。
//
// 为什么要回落而不是直接报错：旧前端/旧 Excel 模板仍在用裸数组，
// 直接断掉会让手动预测接口不可用；这里做无损转换，行为与旧协议等价。
//
// 时间派生失败（start_time 不可解析）时返回 nil：
// 此时无法保证每点 time 正确，交由上游按参数校验报错暴露，
// 不在这里用错误时间静默污染整个 forecast_data。
func buildForecastData(
	points []api.ForecastDataPoint,
	forecastTemp []float64,
	forecastIrradiance []float64,
	startTime string,
) []httpclient.ForecastPoint {
	// 新协议：已有带 time 的点，直接转换。
	if len(points) > 0 {
		out := make([]httpclient.ForecastPoint, 0, len(points))
		for _, p := range points {
			out = append(out, httpclient.ForecastPoint{
				Time:       p.Time,
				Temp:       p.Temp,
				Irradiance: p.Irradiance,
			})
		}
		return out
	}

	// 旧协议回落：裸数组 + start_time 派生时间。
	n := len(forecastTemp)
	if len(forecastIrradiance) < n {
		n = len(forecastIrradiance)
	}
	if n == 0 {
		return nil
	}
	base, err := time.ParseInLocation("2006-01-02 15:04:05", startTime, time.Local)
	if err != nil {
		log.Warnf("buildForecastData: start_time=%q 无法解析，旧协议 forecast_temp/forecast_irradiance 无法派生时间: %v", startTime, err)
		return nil
	}
	out := make([]httpclient.ForecastPoint, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, httpclient.ForecastPoint{
			Time:       base.Add(time.Duration(i) * 15 * time.Minute).Format("2006-01-02 15:04:05"),
			Temp:       forecastTemp[i],
			Irradiance: forecastIrradiance[i],
		})
	}
	return out
}

// ManualPredict 手动预测（测试接口）：按模型 id 取 (mrid, model_type, algorithm_type)，
// 调用 PredictionClient.ForecastStrict 实时预测并把结果原样返回。
//
// 行为差异（与定时任务不同）：
//   - 不做 Mock 降级：URL 未配置 / 上游失败 / 解析失败 / 上游未返回 load_data 一律返回 error，
//     便于测试接口把错误透传到前端；
//   - 入参 dto 完整接管 request body（load_data / start_time / forecast_data），
//     不再做 96 点数量校验（避免和前端约定不一致造成 400）；数量由上游检查。
//
// 业务校验：
//   - id 必填；
//   - 模型不存在 → 业务错误；
//   - 模型 status != "Apply" → 业务错误（未就绪模型不应触发预测测试，避免误判）；
//   - dto.LoadData 非空；未来协变量（forecast_data，或旧协议的 forecast_temp/forecast_irradiance）非空 → 业务错误。
//
// 备注：
//   - PredictionClient 实例与定时任务不同（每次 NewDefaultPredictionClient() 都是新实例，
//     内部从 options.GetPredictURLs() 读最新配置），状态无共享，URL 路由表是只读 map。
//   - 入参样例里的 "mrid" 字段不会被读取 —— 系统从数据库 t_base_forecast_model.mrid 取。
func (f forecastModelService) ManualPredict(context *gin.Context, dto api.ManualPredictRequest) (*httpclient.ForecastResult, error) {
	if dto.Id == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	if len(dto.LoadData) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "load_data不能为空")
	}
	// 未来协变量：新协议 forecast_data 优先；没填才回落到旧协议的裸数组。
	if len(dto.ForecastData) == 0 {
		if len(dto.ForecastTemp) == 0 {
			return nil, errors.WithCode(code.ErrBusinessCode, "forecast_data不能为空（或填写旧协议的 forecast_temp/forecast_irradiance）")
		}
		if len(dto.ForecastIrradiance) == 0 {
			return nil, errors.WithCode(code.ErrBusinessCode, "forecast_data不能为空（或填写旧协议的 forecast_temp/forecast_irradiance）")
		}
	}

	// 1. 按 id 查模型。
	var m tbaseforecastmodel.TBaseForecastModel
	if err := f.srv.Store().GetGORMDB().WithContext(context).
		Where("id = ?", dto.Id).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
		}
		return nil, err
	}

	// 2. 仅允许 Apply 状态的模型手动预测：
	//    未就绪模型（Training / Fail / NoTrain）调上游意义不大，且易误判结果。
	if m.Status != api.StatusApply {
		return nil, errors.WithCode(code.ErrBusinessCode,
			"模型未就绪（当前 status=%s），不允许手动预测", m.Status)
	}

	// 3. 准备 ForecastRequest，把"按 id 查到的事实"覆盖到请求体，避免传错。
	//
	//    注意 dto.LoadData 是 []api.TrainLoadPoint（*float64，区分 nil/0），
	//    上游 httpclient.HistoryLoadPoint 是 float64，nil 视为 0（与训练链路语义一致）。
	loadData := make([]httpclient.HistoryLoadPoint, 0, len(dto.LoadData))
	for _, p := range dto.LoadData {
		h := httpclient.HistoryLoadPoint{
			Time:  p.Time,
			Power: p.Power,
		}
		if p.Temp != nil {
			h.Temp = *p.Temp
		}
		if p.Irradiance != nil {
			h.Irradiance = *p.Irradiance
		}
		loadData = append(loadData, h)
	}
	ForecastReq := &httpclient.ForecastRequest{
		StartTime: dto.StartTime,
		LoadData:  loadData,
		ForecastData: buildForecastData(
			dto.ForecastData, dto.ForecastTemp, dto.ForecastIrradiance, dto.StartTime),
	}

	// 4. 调上游（不降级）。
	predictionClient := httpclient.NewDefaultPredictionClient()
	result, err := predictionClient.ForecastStrict(
		context.Request.Context(),
		m.ModelType,
		m.AlgorithmType,
		m.Mrid,
		ForecastReq,
	)
	if err != nil {
		return nil, err
	}

	log.Infof("手动预测: id=%s, mrid=%s, model_type=%s, algorithm_type=%s, load_in=%d, load_out=%d, success=%v",
		dto.Id, m.Mrid, m.ModelType, m.AlgorithmType, len(dto.LoadData), len(result.LoadData), result.Success)
	return result, nil
}

// ManualPredictWithExcel 手动预测（Excel 入参版）。
//
// 行为与 ManualPredict 强一致，仅入参不同：
//   - id 必填 + 模型存在 + status=Apply（与 ManualPredict 完全相同的 3 个前置）；
//   - 客户端通过 multipart/form-data 上传一个 .xlsx，controller 解析为 *multipart.FileHeader 后传入；
//   - service 直接打开 multipart 文件句柄流式解析 Excel（utils.ParsePredictExcelFromReader），
//     不落盘到磁盘 —— 手动预测是测试场景，落盘意义不大、还要清理临时文件；
//   - 解析失败时无任何 IO 副作用（无文件要回滚），直接返回业务错误；
//   - 解析成功后调 PredictionClient.ForecastStrict（同 ManualPredict 不降级语义），
//     不落库，结果原样返回。
//
// 入参返回失败时统一用 errors.WithCode(code.ErrBusinessCode, …)，
// controller 侧 4xx 给前端时保留详细原因（行号 / 期望行数 / 缺失列等）。
func (f forecastModelService) ManualPredictWithExcel(context *gin.Context, id string, file *multipart.FileHeader) (*httpclient.ForecastResult, error) {
	if id == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	if file == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "Excel 文件未上传（form 字段: file）")
	}
	if file.Size <= 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "Excel 文件为空")
	}

	// 1. 按 id 查模型；与 ManualPredict 一致，未就绪不允许预测。
	var m tbaseforecastmodel.TBaseForecastModel
	if err := f.srv.Store().GetGORMDB().WithContext(context).
		Where("id = ?", id).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
		}
		return nil, err
	}
	if m.Status != api.StatusApply {
		return nil, errors.WithCode(code.ErrBusinessCode,
			"模型未就绪（当前 status=%s），不允许手动预测", m.Status)
	}

	// 2. 直接打开 multipart 文件句柄流式解析 Excel —— 不写磁盘。
	//    *multipart.FileHeader.Open() 返回 io.Reader（multipart.File 也是 io.Reader），
	//    excelize.OpenReader 直接消费 xlsx zip 压缩流，无需中间落盘。
	src, err := file.Open()
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "打开 Excel 上传流失败: %s", err.Error())
	}
	defer src.Close()
	parsed, parseErr := utils.ParsePredictExcelFromReader(src, nil)
	if parseErr != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "解析 Excel 失败: %s", parseErr.Error())
	}

	// 3. 构造 ForecastRequest，调上游 ForecastStrict（不降级）。
	//    Excel 解析的 LoadData 已是 []api.TrainLoadPoint（*float64）形态，
	//    这里按 ManualPredict 同样的方式把 nil 视为 0，转换为 []httpclient.HistoryLoadPoint。
	loadData := make([]httpclient.HistoryLoadPoint, 0, len(parsed.LoadData))
	for _, p := range parsed.LoadData {
		h := httpclient.HistoryLoadPoint{
			Time:  p.Time,
			Power: p.Power,
		}
		if p.Temp != nil {
			h.Temp = *p.Temp
		}
		if p.Irradiance != nil {
			h.Irradiance = *p.Irradiance
		}
		loadData = append(loadData, h)
	}
	ForecastReq := &httpclient.ForecastRequest{
		StartTime:    parsed.StartTime,
		LoadData:     loadData,
		ForecastData: buildForecastData(parsed.ForecastData, parsed.ForecastTemp, parsed.ForecastIrradiance, parsed.StartTime),
	}

	predictionClient := httpclient.NewDefaultPredictionClient()
	result, err := predictionClient.ForecastStrict(
		context.Request.Context(),
		m.ModelType,
		m.AlgorithmType,
		m.Mrid,
		ForecastReq,
	)
	if err != nil {
		return nil, err
	}
	if result == nil || len(result.LoadData) == 0 {
		// 上游明确返回空集不落库，避免写出 0 行批次干扰 batch 任务去重判断。
		log.Warnf("手动预测(Excel): id=%s 预测结果为空, 跳过落库", id)
		return result, nil
	}

	// 4. 落库：把预测结果写入 forecast_data_YYYYMM 月度子表（与 batch 任务 / manual_predict
	//    落库路径完全一致）。model_name 取自模型台账；algorithm_type / model_type
	//    同步写入便于按维度过滤。
	//    单点时间异常（不可解析的 time 字符串）不影响其它点，warn 跳过。
	//    ID / 月份兜底由 BatchSave 内部处理（common.GenerateID + ensureMonthTimestamp）。
	rows := make([]*forecastdata.ForecastData, 0, len(result.LoadData))
	for _, p := range result.LoadData {
		if p.Time == "" {
			log.Warnf("手动预测(Excel): id=%s 跳过空 time 的预测点 (power=%.4f)", id, p.Power)
			continue
		}
		t, parseErr := time.ParseInLocation("2006-01-02 15:04:05", p.Time, time.Local)
		if parseErr != nil {
			log.Warnf("手动预测(Excel): id=%s 跳过时间格式异常点 %q: %v", id, p.Time, parseErr)
			continue
		}
		rows = append(rows, &forecastdata.ForecastData{
			Mrid:            m.Mrid,
			ModelName:       m.ModelName,
			ModelType:       m.ModelType,
			RadioAreaMrid:   m.RadioAreaMrid,
			AlgorithmType:   m.AlgorithmType,
			Value:           p.Power,
			CreateTime:      t.Format("2006-01-02 15:04:05"),
			CreateTimeStamp: t.Unix(),
		})
	}
	if len(rows) == 0 {
		// 所有点都解析失败，常见场景：上游返回了 ISO8601 而非我们的标准时间格式。
		// 不视为硬错误（预测已成功，库能容错），仍返回预测结果但 SavedCount=0。
		log.Warnf("手动预测(Excel): id=%s 所有预测点时间解析失败, 跳过落库 (load_out=%d)", id, len(result.LoadData))
		return result, nil
	}

	saved, saveErr := f.srv.ForecastDataService().BatchSave(context, rows)
	if saveErr != nil {
		// 落库失败不掩盖预测结果：原样返回预测，让调用方感知"预测已成功/落库失败"，
		// controller 可结合 saveErr 在响应里给运维提示。SavedCount 留 0。
		log.Errorf("手动预测(Excel): id=%s 落库失败: %v (预测 %d 点)", id, saveErr, len(result.LoadData))
		return result, errors.WithCode(code.ErrBusinessCode,
			"预测成功但落库失败: %s (预测 %d 点, 已落库 %d 点)",
			saveErr.Error(), len(result.LoadData), saved)
	}
	result.SavedCount = saved

	log.Infof("手动预测(Excel): id=%s, mrid=%s, model_type=%s, algorithm_type=%s, load_in=%d, load_out=%d, saved=%d, success=%v",
		id, m.Mrid, m.ModelType, m.AlgorithmType, len(loadData), len(result.LoadData), saved, result.Success)
	return result, nil
}

// GetExcelInfo 取指定模型记录的训练 Excel 元信息（createTime / fileName / fileSize）。
//
// 注意：
//   - 这里复用 forecastModelService.Get；其内部已校验 ID 必填；
//     我们额外补"模型未上传 Excel"的业务错误，避免前端拿到 nil 后还要再行猜。
//   - 文件不存在场景：仍返回元信息，但 fileSize = 0；让前端可区分"未上传"和"已丢失"。
func (f forecastModelService) GetExcelInfo(context *gin.Context, id string) (*api.ExcelInfoVO, error) {
	if id == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	m, err := f.Get(context, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
	}
	if m.ExcelPath == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "模型未上传训练数据文件")
	}

	vo := &api.ExcelInfoVO{
		ID:         m.ID,
		CreateTime: m.CreateTime,
		FileName:   filepath.Base(m.ExcelPath), // 仅暴露文件名，不暴露服务器目录
		FileSize:   0,
	}
	if fi, statErr := os.Stat(m.ExcelPath); statErr == nil {
		vo.FileSize = fi.Size()
	} else if !os.IsNotExist(statErr) {
		// 非 "不存在" 的 stat 错误：报业务错误（避免静默吞错）。
		return nil, fmt.Errorf("读取文件信息失败: %w", statErr)
	}
	return vo, nil
}

// DownloadExcel 取指定模型记录的训练 Excel 用于下载。
//
// 语义：
//   - id / 模型存在性 / excel_path 必填校验与 GetExcelInfo 保持一致；
//   - 文件物理不存在时给业务错误（前端应回 404 提示，不下发 0 字节文件）。
//
// 返回值：
//   - fileName  给前端做 download 文件名（"建议另存为"）；
//   - absPath   给 controller.FileAttachment 取真实流。
func (f forecastModelService) DownloadExcel(context *gin.Context, id string) (fileName, absPath string, err error) {
	if id == "" {
		return "", "", errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	m, err := f.Get(context, id)
	if err != nil {
		return "", "", err
	}
	if m == nil {
		return "", "", errors.WithCode(code.ErrBusinessCode, "预测模型不存在")
	}
	if m.ExcelPath == "" {
		return "", "", errors.WithCode(code.ErrBusinessCode, "模型未上传训练数据文件")
	}

	abs, absErr := filepath.Abs(m.ExcelPath)
	if absErr != nil {
		return "", "", fmt.Errorf("解析文件路径失败: %w", absErr)
	}
	if _, statErr := os.Stat(abs); statErr != nil {
		if os.IsNotExist(statErr) {
			return "", "", errors.WithCode(code.ErrBusinessCode, "训练数据文件不存在")
		}
		return "", "", fmt.Errorf("检查训练数据文件失败: %w", statErr)
	}
	return filepath.Base(abs), abs, nil
}
