package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	equipmentapi "git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	goCtrlConf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	goCtrlUtil "git.utapp.cn/das-go/internal/das-config-server/go-control/util"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	httpclientApi "git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// IYfkAdapterService 云辅控适配器服务接口
type IYfkAdapterService interface {
	// GetVoltageOverTime 获取电压合格率
	GetVoltageOverTime(ctx context.Context, tokenId, deviceId string) (*float32, error)
	// GetOverLoadValue 获取过载值
	GetOverLoadValue(ctx context.Context, tokenId, deviceId string) (*float32, error)
	// GetTransformerById 根据ID获取配变信息
	GetTransformerById(ctx context.Context, tokenId, areaId string) (*api.DeviceInfo, error)
	// GetDeviceById 根据ID获取设备信息
	GetDeviceById(ctx context.Context, tokenId, deviceId string) (*api.DeviceDTO, error)
	// GetRangeById 获取调节范围信息（从 power_repository.go 合并）
	GetRangeById(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error)
	// GetAdjustRange 获取微电网可调能力范围（HTTP调用）
	GetAdjustRange(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error)
	// ListSwitch 查询线路下的开关设备
	ListSwitch(ctx context.Context, lineId string) ([]*api.SwitchEquipmentVO, error)
	// ListHistoryYc 查询历史遥测数据
	ListHistoryYc(ctx context.Context, terminalIds []string, propertyName string, startTime, endTime string) ([]*api.HistoryYcVo, error)
	// TransformerPowerLine 查询馈线下交换功率历史数据
	TransformerPowerLine(ctx context.Context, lineId string, startTime, endTime string) ([]*api.HistoryRecordData, error)
	// GetStatisticData 查询统计数据
	GetStatisticData(ctx context.Context, stationMrid, feederMrid, radioAreaMrid string) (*api.StatisticsDataVO, error)
	// SendSetParamCmd 发送设置参数命令
	SendSetParamCmd(ctx context.Context, controlId, operator, tokenId, propertyName, value string, execType int, execId string) error

	// GetControlZoneByLine 查询线路下的可控台区
	GetControlZoneByLine(ctx context.Context, tokenId, lineId string) ([]api.ZoneInfo, error)
	// GetZoneByLine 查询线路下的台区
	GetZoneByLine(ctx context.Context, lineId string, subregionMrid string) ([]api.ZoneInfo, error)
	// GetRangeData 获取调节范围数据（从Redis或实时数据服务）
	GetRangeData(ctx context.Context, tenantId, lineId, courtsId string) (*api.RangeDataVO, error)

	// GetRadioAreaByType 按类型查询台区
	GetRadioAreaByType(ctx context.Context, dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error)
	// GetListByTypes 按类型查询设备列表
	GetListByTypes(ctx context.Context, tokenId, lineId string, areaId string, types []string) ([]*api.Equipment, error)
	// QueryEquipmentRatedCurrent 查询设备额定电流
	QueryEquipmentRatedCurrent(ctx context.Context, tokenId string, ids []string) ([]*api.EquipmentRatedCurrent, error)
	// GetPowerByNetId 获取微电网功率数据
	GetPowerByNetId(ctx context.Context, tokenId, netId string) (*api.StatisticsDataVO, error)
	// GetTransformerByNetId 获取微电网下配变信息
	GetTransformerByNetId(ctx context.Context, tokenId, netId string) (*api.DeviceInfo, error)
	// GetNetworkDataVo 获取微电网实时数据
	GetNetworkDataVo(ctx context.Context, areaId string) (*api.NetworkDataVO, error)
	// GetEconomicStrategies 获取经济策略列表
	GetEconomicStrategies(ctx context.Context, areaId string) ([]*api.EconomicStrategyVo, error)
	// QueryCourtsScuId 查询台区的SCU设备ID
	QueryCourtsScuId(ctx context.Context, courtsId string) (string, error)
}

// ==================== 以下方法待统一实现 ====================

// yfkAdapterService 云辅控适配器服务实现
type yfkAdapterService struct {
}

// NewYfkAdapterService 创建云辅控适配器服务实例
func NewYfkAdapterService() IYfkAdapterService {
	return &yfkAdapterService{}
}

// GetTransformerById 根据ID获取配变信息（从 device_repository.go 合并）
func (s *yfkAdapterService) GetTransformerById(ctx context.Context, tokenId, areaId string) (*api.DeviceInfo, error) {
	equipments, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
		RadioAreaMrid: areaId,
		Types:         []string{"10001"},
	})
	if err != nil {
		return nil, err
	}
	if len(equipments) == 0 {
		return nil, fmt.Errorf("台区下未查询到配变设备: areaId=%s", areaId)
	}
	return &api.DeviceInfo{
		Id:          equipments[0].Mrid,
		Name:        equipments[0].Name,
		ActivePower: 0,
		RatedPower:  1000,
	}, nil
}

// GetRangeById 获取调节范围信息（从 power_repository.go 合并）
func (s *yfkAdapterService) GetRangeById(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetRangeData(ctx, "", "", areaId)
	if err != nil {
		return nil, err
	}
	return &api.RangeInfo{
		StorageUpper:         float32(data.StorageUp),
		StorageLower:         float32(data.StorageDown),
		PhotovoltaicUpper:    float32(data.PhotovoltaicUp),
		PhotovoltaicLower:    float32(data.PhotovoltaicDown),
		Photovoltaic:         float32(data.Photovoltaic),
		PhotovoltaicRated:    float32(data.PhotovoltaicRated),
		ChargingPileGunUpper: float32(data.ChargingUp),
		ChargingPileGunLower: float32(data.ChargingDown),
		BiogasUpper:          float32(data.BiogasUp),
		BiogasLower:          float32(data.BiogasDown),
		LoadUpper:            float32(data.LoadUp),
		LoadLower:            float32(data.LoadDown),
	}, nil
}

// GetAdjustRange 获取微电网可调能力范围（HTTP调用）
func (s *yfkAdapterService) GetAdjustRange(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetAdjustRange(ctx, areaId)
	if err != nil {
		return nil, err
	}
	return &api.RangeInfo{
		StorageUpper:         float32(data.StorageUp),
		StorageLower:         float32(data.StorageDown),
		PhotovoltaicUpper:    float32(data.PhotovoltaicUp),
		PhotovoltaicLower:    float32(data.PhotovoltaicDown),
		ChargingPileGunUpper: float32(data.ChargingUp),
		ChargingPileGunLower: float32(data.ChargingDown),
		BiogasUpper:          float32(data.BiogasUp),
		BiogasLower:          float32(data.BiogasDown),
		LoadUpper:            float32(data.LoadUp),
		LoadLower:            float32(data.LoadDown),
	}, nil
}

// GetVoltageOverTime 获取电压合格率
// 作用：从 yfk-dataquery-service 获取设备的电压合格率
// 必要性：用于线路平衡计算中的电压合格率分析
// 返回说明：数据无效（质量码非1、值缺失或解析失败）时返回 (nil, nil)，表示"无有效数据"，
// 调用方必须按"数据无效"处理（跳本轮平衡判定），不能当作 0 参与计算
func (s *yfkAdapterService) GetVoltageOverTime(ctx context.Context, tokenId, deviceId string) (*float32, error) {
	data, err := yfkclient.NewYfkHttpClient().RealtimeDataQueryService().GetRealtimeData(ctx, "data_yc", deviceId+":PhVPassDay_phsA")
	if err != nil {
		return nil, err
	}
	return realtimeDataValue(data), nil
}

// GetOverLoadValue 获取过载值
// 返回说明：数据无效时返回 (nil, nil)，含义同 GetVoltageOverTime
func (s *yfkAdapterService) GetOverLoadValue(ctx context.Context, tokenId, deviceId string) (*float32, error) {
	data, err := yfkclient.NewYfkHttpClient().RealtimeDataQueryService().GetRealtimeData(ctx, "data_yc", deviceId+":LoadRate")
	if err != nil {
		return nil, err
	}
	return realtimeDataValue(data), nil
}

// realtimeDataValue 取实时数据响应中的第一个有效值
// 无效场景：响应为空、非对象、质量码非1、值缺失或无法解析，统一返回 nil
func realtimeDataValue(data *dataquery_api.RealTimeData) *float32 {
	if data == nil || len(data.Data) == 0 {
		return nil
	}
	item, ok := data.Data[0].(map[string]interface{})
	if !ok {
		return nil
	}
	if !isQualityValid(item["quality"]) {
		return nil
	}
	value, ok := parseRealtimeValue(item["value"])
	if !ok {
		return nil
	}
	return &value
}

// isQualityValid 判断质量码是否有效（==1）
// 说明：实时数据源为 Redis Hash，字段值统一序列化为字符串（如 "0"），
// 因此必须按字符串比较；同时兼容数字类型，缺失或未知类型一律判为无效（fail-close）
func isQualityValid(raw interface{}) bool {
	switch quality := raw.(type) {
	case string:
		return strings.TrimSpace(quality) == "1"
	case float64:
		return quality == 1
	case float32:
		return quality == 1
	case int:
		return quality == 1
	case int64:
		return quality == 1
	default:
		return false
	}
}

// parseRealtimeValue 解析实时数据的值，兼容字符串与数字类型
func parseRealtimeValue(raw interface{}) (float32, bool) {
	switch value := raw.(type) {
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return 0, false
		}
		return float32(parsed), true
	case float64:
		return float32(value), true
	case float32:
		return value, true
	default:
		return 0, false
	}
}

// GetDeviceById 根据ID获取设备信息
// 作用：从 yfk-config-service 获取设备详细信息
func (s *yfkAdapterService) GetDeviceById(ctx context.Context, tokenId, deviceId string) (*api.DeviceDTO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().ListPointInfoByDevices(ctx, &httpclientApi.ObjectDataDTO{
		Type: "data_device",
		Data: []*httpclientApi.DevicesObjectDTO{
			{
				Mrid:    deviceId,
				Analogs: []string{"A_phsA", "PhV_phsA", "LinV_phsAB", "TotW", "TotVar", "TotPF", "LoadRate"},
				// 配变台账无 RatedPower 属性，容量字段是 RatedCapacity(kVA)，两个都查并互相兜底
				Ledger: []string{"RatedVoltage", "RatedCurrent", "RatedPower", "RatedCapacity"},
			},
		},
	})
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	device := data[0]
	dto := &api.DeviceDTO{}
	for _, analog := range device.Analogs {
		switch analog.AttrName {
		case "A_phsA":
			v := float32(analog.Value)
			dto.Current = &v
		case "PhV_phsA", "LinV_phsAB":
			v := float32(analog.Value)
			dto.Voltage = &v
		case "TotW":
			v := float32(analog.Value)
			dto.ActivePower = &v
		case "TotVar":
			v := float32(analog.Value)
			dto.ReactivePower = &v
		case "TotPF":
			v := float32(analog.Value)
			dto.Cos = &v
		case "LoadRate":
			v := float32(analog.Value)
			dto.LoadRate = &v
		case "PhVPassDay_phsA":
			v := float32(analog.Value)
			dto.NowLoad = &v
		}
	}
	for _, led := range device.Ledger {
		switch led.Name {
		case "RatedVoltage":
			v, _ := strconv.ParseFloat(led.Value, 64)
			fv := float32(v)
			dto.RatedVoltage = &fv
		case "RatedCurrent":
			v, _ := strconv.ParseFloat(led.Value, 64)
			fv := float32(v)
			dto.RatedCurrent = &fv
		case "RatedPower":
			v, _ := strconv.ParseFloat(led.Value, 64)
			fv := float32(v)
			dto.RatedPower = &fv
		case "RatedCapacity":
			// 配变容量(kVA)：仅当 RatedPower 未取到时回填，供折算取"允许最大有功"上限
			if dto.RatedPower != nil {
				break
			}
			v, _ := strconv.ParseFloat(led.Value, 64)
			fv := float32(v)
			dto.RatedPower = &fv
		}
	}
	return dto, nil
}

// ListSwitch 查询线路下的开关设备
func (s *yfkAdapterService) ListSwitch(ctx context.Context, lineId string) ([]*api.SwitchEquipmentVO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().ListSwitch(ctx, &httpclientApi.SwitchQueryVO{
		FeederMrid:        lineId,
		FilterSecondEmpty: true,
	})
	if err != nil {
		return nil, err
	}
	// 过滤掉不在线的开关（SecondActive为true的保留）
	res := make([]*api.SwitchEquipmentVO, 0)
	for _, vo := range data {
		if vo != nil && vo.SecondActive {
			//if vo != nil {
			res = append(res, &api.SwitchEquipmentVO{
				Name:             vo.Name,
				UpperLimitU:      vo.UpperLimitU,
				LowLimitU:        vo.LowLimitU,
				RatedVoltage:     float32(vo.RatedVoltage),
				RatedVoltageUnit: vo.RatedVoltageUnit,
				RatedCurrent:     float32(vo.RatedCurrent),
				RatedCurrentUnit: vo.RatedCurrentUnit,
				FirstMrid:        vo.FirstMrid,
				SecondMrid:       vo.SecondMrid,
				RadioAreaMrid:    vo.RadioAreaMrid,
				StationMrid:      vo.StationMrid,
				SecondActive:     vo.SecondActive,
				IsOutputSwitch:   vo.IsOutputSwitch,
			})
		}
	}
	return res, nil
}

// ListHistoryYc 查询历史遥测数据
// 方法作用：从云辅控服务获取指定终端的历史遥测数据
// 必要性：用于线路平衡计算中的电压合格率、负载率等历史数据分析
func (s *yfkAdapterService) ListHistoryYc(ctx context.Context, terminalIds []string, propertyName string, startTime, endTime string) ([]*api.HistoryYcVo, error) {
	mridList := make([]string, 0, len(terminalIds))
	for _, terminalId := range terminalIds {
		mridList = append(mridList, terminalId+":"+propertyName)
	}

	records, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetHistoryRecordVoList(ctx, mridList, startTime, endTime)
	if err != nil {
		return nil, err
	}

	result := make([]*api.HistoryYcVo, 0, len(records))
	for _, r := range records {
		data := make([]api.HistoryRecordData, 0, len(r.Data))
		for _, d := range r.Data {
			if d != nil {
				data = append(data, api.HistoryRecordData{
					Mrid:    d.Mrid,
					Time:    d.Time,
					TimeStr: d.TimeStr,
					Value:   d.Value,
				})
			}
		}
		result = append(result, &api.HistoryYcVo{
			Mrid:  r.Mrid,
			Total: r.Total,
			Data:  data,
		})
	}
	return result, nil
}

// TransformerPowerLine 查询馈线下配变功率曲线
func (s *yfkAdapterService) TransformerPowerLine(ctx context.Context, lineId string, startTime, endTime string) ([]*api.HistoryRecordData, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().TransformerPowerLine(ctx, startTime, endTime, lineId)
	if err != nil {
		return nil, err
	}
	result := make([]*api.HistoryRecordData, 0, len(data))
	for _, d := range data {
		if d != nil {
			result = append(result, &api.HistoryRecordData{
				Mrid:    d.Mrid,
				Time:    d.Time,
				TimeStr: d.TimeStr,
				Value:   d.Value,
			})
		}
	}
	return result, nil
}

// GetStatisticData 查询统计数据
func (s *yfkAdapterService) GetStatisticData(ctx context.Context, stationMrid, feederMrid, radioAreaMrid string) (*api.StatisticsDataVO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetStatisticData(ctx, stationMrid, feederMrid, radioAreaMrid)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	return &api.StatisticsDataVO{
		GenPac:          data.GenPac,
		PhotovoltaicPac: data.PhotovoltaicPac,
		WindPac:         data.WindPac,
		StoragePac:      data.StoragePac,
		ChargingPac:     data.ChargingPac,
		LoadPac:         data.LoadPac,
		NormalLoadPac:   data.NormalLoadPac,
		BiogasPac:       data.BiogasPac,
		TransformerPac:  data.TransformerPac,
		UpValuePac:      data.UpValuePac,
	}, nil
}

// SendSetParamCmd 发送设置参数命令
// 作用：通过HTTP调用云辅控的参数设置接口，下发储能控制指令
// 必要性：用于主动平衡时向储能设备下发功率调节命令
func (s *yfkAdapterService) SendSetParamCmd(ctx context.Context, controlId, operator, tokenId,
	propertyName, value string, execType int, execId string) error {
	// 操作类型：0-参数查询,1-参数设置,2-参数激活,3-撤销参数设置
	// 必须与 config 侧 SendPWParamCmd 由 Type 推导 Code 的映射保持一致，
	// 否则 Code 参与 HMAC 签名后收发两侧不一致，验签必然失败。
	opType := execType
	if opType < 0 || opType > 3 {
		opType = 1
	}
	code := goCtrlConf.YkCodePwParamSetReq
	switch opType {
	case 0:
		code = goCtrlConf.YkCodePwParamGetReq
	case 2:
		code = goCtrlConf.YkCodePwParamActivateReq
	case 3:
		code = goCtrlConf.YkCodePwParamCancelReq
	}

	// 构建参数设置请求
	paramReq := &model.PWParamReqInfo{
		ReqInfo: model.ReqInfo{
			Code:     code,
			Time:     time.Now().UnixMilli(),
			UUID:     execId, // 使用execId作为UUID
			Operator: operator,
			Token:    tokenId,
			TaskID:   execId, // 业务任务ID：同一控制记录重试时复用，接收方幂等去重按 taskId+nonce
		},
		Data: model.PWParamReqData{
			PWBaseData: model.PWBaseData{
				DeviceId: controlId,
				Paras: map[string]any{
					propertyName: newPWParamValue(value),
				},
			},
			Area:       "0",
			IsActivate: 1, // 1-激活参数
			Type:       opType,
		},
	}

	// config 控制入口默认 strict 鉴权：系统身份消息必须自签，否则 401 或验签失败
	if err := signPWParamReq(paramReq); err != nil {
		log.Printf("控制命令签名失败: %v, controlId=%s, execId=%s", err, controlId, execId)
		return fmt.Errorf("控制命令签名失败: %w", err)
	}

	// 调用HTTP接口发送参数设置命令
	_, err := yfkclient.NewYfkHttpClient().RemoteControlService().SendPwParamCmd(ctx, paramReq)
	if err != nil {
		log.Printf("发送参数设置命令失败: %v, controlId=%s, propertyName=%s, value=%s", err, controlId, propertyName, value)
		return fmt.Errorf("发送参数设置命令失败: %w", err)
	}

	log.Printf("发送参数设置命令成功: controlId=%s, propertyName=%s, value=%s, execId=%s", controlId, propertyName, value, execId)
	return nil
}

// newPWParamValue 把字符串参数值转成带类型的参数值对象（数采按 type 取对应值字段）。
//
// 能解析为数值时按"小数"(type=0)下发，用 float64 承载不丢精度；
// 解析失败则按"位串"(type=3)下发，保证非数值参数也能透传。
func newPWParamValue(value string) map[string]any {
	if f, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err == nil {
		return model.NewPWParamValue(model.PWParamValueTypeDec, f)
	}
	return model.NewPWParamValue(model.PWParamValueTypeStr, value)
}

// signPWParamReq 为系统身份(@@XXX@@)控制命令补齐 v2 HMAC 签名四件套。
//
// 必要性：config 的 /config/gxjc/control/* 默认 AUTH_MODE=strict，
// checkControlAuth 要求系统身份消息必须携带 signTs + signature + taskId + nonce，
// 且签名覆盖 operator/uuid/code/time/taskId/nonce 与指令载荷摘要。
// 缺任一字段会被直接 401，签名内容不一致则会在 HandleMsg 验签阶段被拒。
//
// 注意：调用本函数前必须把 Code / Time / UUID / Data 全部填好——它们都参与签名，
// 签完再改任何一个字段都会导致验签失败。config 侧 SendPWParamCmd 已改为
// "Time 仅在为 0 时补全"，以保留此处自签的时间戳。
func signPWParamReq(req *model.PWParamReqInfo) error {
	if !goCtrlUtil.NewYKCommonUtil().SkipUserCheck(req.Operator) {
		return nil // 普通用户身份走 token 鉴权，无需签名
	}
	// AUTH_MODE=off:config 侧接收方直接放行、不验签,这里也不再自签,
	// 允许不配置 DAS_GO_CONTROL_SYSTEM_SECRET 跑通下发(仅限本地/联调调试)。
	// 注意:本开关读的是 dispatch 自己进程的 env,需与 config 保持一致。
	if goCtrlUtil.GetAuthMode() == goCtrlUtil.AuthModeOff {
		log.Printf("[AUTH-OFF] 控制命令签名已跳过(AUTH_MODE=off,无需密钥),operator=%s, execId=%s", req.Operator, req.TaskID)
		return nil
	}
	secret, ok := goCtrlUtil.SystemSecret()
	if !ok {
		return fmt.Errorf("环境变量 %s 未配置，系统身份控制命令无法签名", goCtrlUtil.EnvSystemSecret)
	}
	if req.TaskID == "" {
		req.TaskID = uuid.New().String()
	}
	if req.Nonce == "" {
		req.Nonce = uuid.New().String()
	}
	req.SignTs = time.Now().Unix()
	req.Signature = goCtrlUtil.SignRequest(secret, goCtrlUtil.SignPayload{
		Operator:   req.Operator,
		UUID:       req.UUID,
		SignTs:     req.SignTs,
		TaskID:     req.TaskID,
		Nonce:      req.Nonce,
		Code:       req.Code,
		Time:       req.Time,
		DataDigest: goCtrlUtil.PWParamDataDigest(req.Data),
	})
	return nil
}

// GetControlZoneByLine 查询线路下的可控台区
func (s *yfkAdapterService) GetControlZoneByLine(ctx context.Context, tokenId, lineId string) ([]api.ZoneInfo, error) {
	equipments, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
		FeederMrid: lineId,
		Types:      []string{"10012", "10014"},
	})
	if err != nil {
		return nil, err
	}
	// 收集有储能或光伏设备的台区ID
	radioAreaIds := make(map[string]bool)
	for _, eq := range equipments {
		if eq.RadioAreaMrid != "" {
			radioAreaIds[eq.RadioAreaMrid] = true
		}
	}
	radioAreas, err := yfkclient.NewYfkHttpClient().BaseRadioAreaService().List(ctx, &radio_area.RadioAreaQueryDTO{
		FeederMrid: lineId,
	})
	if err != nil {
		return nil, err
	}
	// 过滤出有储能或光伏设备的台区
	res := make([]api.ZoneInfo, 0)
	for _, area := range radioAreas {
		if radioAreaIds[area.Mrid] {
			res = append(res, api.ZoneInfo{
				Mrid:          area.Mrid,
				Name:          area.Name,
				FeederMrid:    area.FeederMrid,
				StationMrid:   area.StationMrid,
				SubregionMrid: area.SubregionMrid,
			})
		}
	}
	return res, nil
}

// GetZoneByLine 查询线路下的台区
func (s *yfkAdapterService) GetZoneByLine(ctx context.Context, lineId, subregionMrid string) ([]api.ZoneInfo, error) {

	radioAreas, err := yfkclient.NewYfkHttpClient().BaseRadioAreaService().List(ctx, &radio_area.RadioAreaQueryDTO{
		SubregionMrid: subregionMrid,
		FeederMrid:    lineId,
	})
	if err != nil {
		return nil, err
	}
	// 过滤出有储能或光伏设备的台区
	res := make([]api.ZoneInfo, 0)
	for _, area := range radioAreas {
		res = append(res, api.ZoneInfo{
			Mrid:          area.Mrid,
			Name:          area.Name,
			FeederMrid:    area.FeederMrid,
			StationMrid:   area.StationMrid,
			SubregionMrid: area.SubregionMrid,
		})
	}
	return res, nil
}

// GetRangeData 获取调节范围数据（从Redis或实时数据服务）
func (s *yfkAdapterService) GetRangeData(ctx context.Context, tenantId, lineId, courtsId string) (*api.RangeDataVO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetRangeData(ctx, "", lineId, courtsId)
	if err != nil {
		return nil, err
	}
	return &api.RangeDataVO{
		StorageUp:        data.StorageUp,
		StorageDown:      data.StorageDown,
		PhotovoltaicUp:   data.PhotovoltaicUp,
		PhotovoltaicDown: data.PhotovoltaicDown,
		ChargingUp:       data.ChargingUp,
		ChargingDown:     data.ChargingDown,
		BiogasUp:         data.BiogasUp,
		BiogasDown:       data.BiogasDown,
		LoadUp:           data.LoadUp,
		LoadDown:         data.LoadDown,
	}, nil
}

// GetRadioAreaByType 按类型查询台区
func (s *yfkAdapterService) GetRadioAreaByType(ctx context.Context, dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error) {
	types := make([]string, 0, len(dto.Types))
	for _, t := range dto.Types {
		if t != nil {
			types = append(types, t.JavaName)
		}
	}
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetRadioAreaByType(ctx, &httpclientApi.RadioAreaDTO{
		FeederMrid: dto.FeederMrid,
		Types:      types,
	})
	if err != nil {
		return nil, err
	}
	result := make([]*api.RadioAreaAndTransformerVO, 0, len(data))
	for _, d := range data {
		if d != nil {
			result = append(result, &api.RadioAreaAndTransformerVO{
				RadioAreaMrid:  d.RadioAreaMrid,
				TransformerIds: d.TransformerIds,
			})
		}
	}
	return result, nil
}

// GetListByTypes 按类型查询设备列表
func (s *yfkAdapterService) GetListByTypes(ctx context.Context, tokenId, lineId string, areaId string, types []string) ([]*api.Equipment, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
		FeederMrid:    lineId,
		RadioAreaMrid: areaId,
		Types:         types,
	})
	if err != nil {
		return nil, err
	}
	// 如果按FeederMrid查不到，尝试按RadioAreaMrid查询（兼容台区ID传入）
	if len(data) == 0 && lineId != "" {
		data, err = yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
			RadioAreaMrid: lineId,
			Types:         types,
		})
		if err != nil {
			return nil, err
		}
	}
	res := make([]*api.Equipment, 0, len(data))
	for _, item := range data {
		if item != nil {
			res = append(res, &api.Equipment{
				Mrid:          item.Mrid,
				Name:          item.Name,
				RadioAreaMrid: item.RadioAreaMrid,
				EquipmentType: int(item.EquipmentType),
			})
		}
	}
	return res, nil
}

// QueryEquipmentRatedCurrent 查询设备额定电流
func (s *yfkAdapterService) QueryEquipmentRatedCurrent(ctx context.Context, tokenId string, ids []string) ([]*api.EquipmentRatedCurrent, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().QueryEquipmentRatedCurrent(ctx, ids)
	if err != nil {
		return nil, err
	}
	result := make([]*api.EquipmentRatedCurrent, 0, len(data))
	for _, d := range data {
		if d != nil {
			item := &api.EquipmentRatedCurrent{
				EquipmentMrid: d.EquipmentMrid,
			}
			if d.RatedVoltage != "" {
				item.RatedVoltage = &d.RatedVoltage
			}
			if d.RatedCurrent != "" {
				item.RatedCurrent = &d.RatedCurrent
			}
			result = append(result, item)
		}
	}
	return result, nil
}

// GetPowerByNetId 获取微电网功率数据
// 作用：从 yfk-dataquery-service 获取微电网的负荷、光伏等功率数据
func (s *yfkAdapterService) GetPowerByNetId(ctx context.Context, tokenId, netId string) (*api.StatisticsDataVO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetStatisticData(ctx, "", "", netId)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	return &api.StatisticsDataVO{
		GenPac:          data.GenPac,
		PhotovoltaicPac: data.PhotovoltaicPac,
		WindPac:         data.WindPac,
		StoragePac:      data.StoragePac,
		ChargingPac:     data.ChargingPac,
		LoadPac:         data.LoadPac,
		NormalLoadPac:   data.NormalLoadPac,
		BiogasPac:       data.BiogasPac,
		TransformerPac:  data.TransformerPac,
		UpValuePac:      data.UpValuePac,
	}, nil
}

// GetTransformerByNetId 获取微电网下配变信息
// 作用：查询微电网下的配变设备
func (s *yfkAdapterService) GetTransformerByNetId(ctx context.Context, tokenId, netId string) (*api.DeviceInfo, error) {
	equipments, err := yfkclient.NewYfkHttpClient().EquipmentService().List(ctx, &equipmentapi.EquipmentQueryOneDTO{
		AreaMrid:      netId,
		EquipmentType: 10001,
	})
	if err != nil {
		return nil, err
	}
	if len(equipments) == 0 || equipments[0] == nil {
		return nil, nil
	}
	return &api.DeviceInfo{
		Id:          equipments[0].Mrid,
		Name:        equipments[0].Name,
		ActivePower: 0,
		RatedPower:  1000,
	}, nil
}

// GetNetworkDataVo 获取微电网实时数据
// 作用：查询微电网的储能功率、交换功率等实时数据
func (s *yfkAdapterService) GetNetworkDataVo(ctx context.Context, areaId string) (*api.NetworkDataVO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetNetworkDataVo(ctx, areaId)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	return &api.NetworkDataVO{
		PhotovoltaicPac:     data.PhotovoltaicPac,
		PhotovoltaicRatePac: data.PhotovoltaicRatePac,
		StoragePac:          data.StoragePac,
		StorageSoc:          data.StorageSoc,
		StorageRatePac:      data.StorageRatePac,
		LoadPac:             data.LoadPac,
		LoadMinPac:          data.LoadMinPac,
		LoadMaxPac:          data.LoadMaxPac,
		BiogasPac:           data.BiogasPac,
		BiogasRatePac:       data.BiogasRatePac,
		TransformerPac:      data.TransformerPac,
	}, nil
}

// GetEconomicStrategies 获取经济策略列表
// 作用：查询微电网的经济策略配置
func (s *yfkAdapterService) GetEconomicStrategies(ctx context.Context, areaId string) ([]*api.EconomicStrategyVo, error) {
	list, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().StrategyList(ctx, areaId)
	if err != nil {
		return nil, err
	}

	var result []*api.EconomicStrategyVo
	for _, item := range list {
		vo := &api.EconomicStrategyVo{
			ID:               item.Id,
			AreaId:           item.MicrogridMrid,
			RegulationTarget: item.RegulationTarget,
			StartTime:        item.StartTime,
			EndTime:          item.EndTime,
			ElectricityPrice: item.ElectricityPrice,
		}
		if len(item.EconomicStrategyInfos) > 0 {
			vo.Priority = int(item.EconomicStrategyInfos[0].Priority)
		}
		for _, info := range item.EconomicStrategyInfos {
			vo.EconomicStrategyInfos = append(vo.EconomicStrategyInfos, &api.EconomicStrategyInfoDTO{
				Id:                 info.Id,
				StrategyId:         info.StrategyId,
				RegulationResource: info.RegulationResource,
				TargetStatus:       info.TargetStatus,
				Priority:           int(info.Priority),
				OperationUser:      info.OperationUser,
			})
		}
		result = append(result, vo)
	}
	return result, nil
}

// QueryCourtsScuId 查询台区的SCU设备ID
// 作用：根据台区ID查询对应的SCU（Station Control Unit）设备ID
// 必要性：用于下发控制指令时确定目标设备
func (s *yfkAdapterService) QueryCourtsScuId(ctx context.Context, courtsId string) (string, error) {
	// 查询台区下的SCU设备（类型20002为SCU设备）
	equipments, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
		RadioAreaMrid: courtsId,
		Types:         []string{"20002"},
	})
	if err != nil {
		return "", err
	}
	if len(equipments) == 0 {
		return "", nil
	}
	// 返回第一个SCU设备的MRID
	return equipments[0].Mrid, nil
}
