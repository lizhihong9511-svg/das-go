package srv_interface

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"github.com/gin-gonic/gin"
	"net/http"
)

// DataQueryService 数据查询服务接口
type DataQueryService interface {
	OperationMonitoringService() OperationMonitoringService
	RealtimeDataQueryService() RealtimeDataQueryService
	ConventionLoadService() ConventionLoadService
	ExportDataService() ExportDataService
	HistoryService() HistoryService
	StatisticsService() StatisticsService
	RadioAreaMonitorService() RadioAreaMonitorService
	FeederMonitoringService() FeederMonitoringService
	MicroNetworkService() MicroNetworkService
}

// OperationMonitoringService 操作监控服务接口
type OperationMonitoringService interface {
	// PowerLineOperationByMrid 通过mrid获取线路运行状态数据
	PowerLineOperationByMrid(ctx context.Context, mrid string, typeParam string) (*dataquery_api.LineOperatingTotalVo, error)

	// AreaOperationByMrid 通过mrid与类型获取台区运行状态数据
	AreaOperationByMrid(ctx context.Context, mrid string, typeParam string) (*dataquery_api.RadioAreaTotalVO, error)

	// ElectricityUserByMrid 通过mrid与类型获取用电用户状态数据
	ElectricityUserByMrid(ctx context.Context, mrid string, typeParam string) (*dataquery_api.ElectricityUserVO, error)

	// PowerLineOperationListWell 通过供区mrid获取线路状态数据
	PowerLineOperationListWell(ctx context.Context, mrid string, keyWords string, status string) ([]*dataquery_api.LineOperatingVO, error)

	// GetRadioAreaStatusByMrid 通过子区域mrid与type查询台区状态详情数据
	GetRadioAreaStatusByMrid(ctx context.Context, mrid string, status string, typeParam string) ([]*dataquery_api.RadioAreaInfo, error)

	// GetPowerLineStatusByMrid 通过mrid与type查询馈线状态详情数据
	GetPowerLineStatusByMrid(ctx context.Context, mrid string, status string, typeParam string) ([]*dataquery_api.PowerLineInfo, error)

	// GetOffPowerUserByMrid 通过区域mrid获取用户停电数据详情
	GetOffPowerUserByMrid(ctx context.Context, mrid string, typeParam string) ([]*dataquery_api.OffPowerUserInfo, error)

	// GetFeederQualifiedInfo 通过区域mrid获取线路电压合格率以及详情数据
	GetFeederQualifiedInfo(ctx context.Context, mrid string) (*dataquery_api.QualifiedInfoVO, error)

	// GetTransformerQualifiedInfo 通过区域mrid获取配变电压合格率以及详情数据
	GetTransformerQualifiedInfo(ctx context.Context, mrid string) (*dataquery_api.QualifiedInfoVO, error)
}

// RealtimeDataQueryService 实时数据接口
type RealtimeDataQueryService interface {
	// GetRealTimeData 获取实时数据
	GetRealTimeData(ctx context.Context, typeParam string, mridList string) (interface{}, error)

	GetDtYxPage(ctx context.Context, dto *dataquery_api.YxPageQueryDTO) ([]*dataquery_api.YxPageVo, int, error)

	// GetDtYxPageStatus 分页查询实时遥信数据(多态)
	// 实时态取实时库，研究态取断面数据；结果补充术语、遥信封锁、告警抑制
	GetDtYxPageStatus(ctx context.Context, dto *dataquery_api.YxPageStatusQueryDTO) ([]*dataquery_api.YxPageStatusVo, int, error)

	// GetDtYcPageStatus 分页查询实时遥测数据(多态)
	// 结果补充单位、实时值/质量码、遥测封锁
	GetDtYcPageStatus(ctx context.Context, dto *dataquery_api.YcPageStatusQueryDTO) ([]*dataquery_api.YcPageStatusVo, int, error)

	// GetDtYkPageStatus 分页查询实时遥控数据(多态)
	// 结果补充实时值/质量码、遥控闭锁；研究态走断面服务，Go 侧暂按断面封锁集合为空处理
	GetDtYkPageStatus(ctx context.Context, dto *dataquery_api.YkPageStatusQueryDTO) ([]*dataquery_api.YkPageStatusVo, int, error)

	GetDtYx(ctx context.Context, d *dataquery_api.YxPageQueryDTO) ([]*dataquery_api.YxPageVo, error)
	// GetDtYcPage 分页查询实时遥测数据
	GetDtYcPage(ctx context.Context, page int, rows int, stationMrid string, bayMrids string, equipmentMrids string, types string, keyword string) ([]*dataquery_api.YcPageVO, int, error)

	// GetDtYc 查询实时遥测数据列表
	GetDtYc(ctx context.Context, stationMrid string, bayMrids string, equipmentMrids string, types string, keyword string) ([]*dataquery_api.YcPageVO, error)

	GetDtCalcPage(ctx context.Context, page int, rows int, stationMrid string, bayMrids string, equipmentMrids string, evalTypes string, keyword string) ([]*dataquery_api.CalcPageVO, int, error)
	// GetDtStatPage 分页查询实时统计数据
	GetDtStatPage(ctx context.Context, page int, rows int, stationMrid string, equipmentMrids string, types string, keyword string) ([]*dataquery_api.StatisticsPageVO, int, error)

	// PageDtYm 分页查询遥脉数据
	PageDtYm(ctx context.Context, page int, rows int, equipmentMrid string, keyword string) ([]*dataquery_api.DtYmVO, int, error)

	// GetSCDtYxPage 分页查询数采上送原始实时遥信数据
	GetSCDtYxPage(ctx context.Context, page int, rows int, stationMrid string, bayMrids string, equipmentMrids string, types string, keyword string, sourceType int) ([]*dataquery_api.ScDtYxPageVO, int, error)

	// GetStatisticsData 获取统计数据
	GetStatisticsData(ctx context.Context, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.StatisticsDataVO, error)

	// GetStatisticDataPlus 获取统计数据（增强版）
	GetStatisticDataPlus(ctx context.Context, subregionMrid string, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.StatisticsDataVO, error)

	// GetRangeData 获取范围数据
	GetRangeData(ctx context.Context, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.RangeDataVO, error)

	// GetRangeDataList 批量获取范围数据
	GetRangeDataList(ctx context.Context, radioAreaMrids []string) ([]*dataquery_api.RangeDataVO, error)

	// GetRadioAreaByType 通过类型获取台区信息
	GetRadioAreaByType(ctx context.Context, dto *dataquery_api.RadioAreaDTO) ([]*dataquery_api.RadioAreaAndTransformerVO, error)

	// GetRangeDataFromRedis 从Redis获取范围数据
	GetRangeDataFromRedis(ctx context.Context, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.RangeDataVO, error)
	GetEquipmentFiveValue(c *gin.Context, dto *dataquery_api.FiveValueDateDTO) ([]*dataquery_api.FiveValueDate, int64, error)
}

// ConventionLoadService 常规负荷监视服务接口
type ConventionLoadService interface {
	// GetStaticsData 获取统计数据
	GetStaticsData(ctx context.Context, subregionMrid string) (*dataquery_api.ConventionLoadDTO, error)

	// GetGreenEnergySupply 获取本周绿电供应占比
	GetGreenEnergySupply(ctx context.Context, subregionMrid string) ([]*dataquery_api.GreenPowerBarDTO, error)

	// GetTotalPowerConsumption 获取总用电量占比
	GetTotalPowerConsumption(ctx context.Context, subregionMrid string) (*dataquery_api.TotalPowerDTO, error)

	// GetUserInfoByRadio 获取台区用户负荷详情
	GetUserInfoByRadio(ctx context.Context, radioAreaMrid string) ([]*dataquery_api.UserLoadInfoDTO, error)
}

// ExportDataService 历史数据导出服务接口
type ExportDataService interface {
	// GetPropsByType 查询指定设备类型的属性
	GetPropsByType(ctx context.Context, equipmentType int, equipmentSmallType int) ([]*common.ModelXML, error)
	// QueryHistoryListPage 分页查询历史数据
	QueryHistoryListPage(ctx context.Context, exportDataDTO *dataquery_api.ExportDataDTO) (*dataquery_api.PaginateVO, error)

	// ExportExcel 导出历史遥测数据到excel
	ExportExcel(ctx context.Context, w http.ResponseWriter, exportDataDTO *dataquery_api.ExportDataDTO) error

	//// GetPropsByBigType 查询设置存盘的设备大类及属性
	//// Deprecated
	//GetPropsByBigType(ctx context.Context)
	//
	//// GetPropsBySmallType 查询设置存盘的设备小类及属性
	//// Deprecated
	//GetPropsBySmallType(ctx context.Context)
	//
	//// QueryHistoryListPagePlus 分页查询历史数据Plus
	//// Deprecated
	//QueryHistoryListPagePlus(ctx context.Context, exportDataDTO *dataquery_api.ExportDataDTO)
}

type HistoryService interface {
	GetNoListByTime(ctx context.Context, startTime, endTime string, prop string) ([]string, error)
	GetHistoryDataByCondition(ctx context.Context, mridList []string, startOfDayTimestamp int64, endOfDayTimestamp int64) ([]*dataquery_api.HistoryRecord, error)
	GetHistoryRecordVoList(ctx context.Context, mridList []string, beginTime, endTime string) ([]*dataquery_api.HistoryRecordVo, error)
	GetYxStatisticData(c *gin.Context, ids string, cycle string, beginTime string, endTime string) (*dataquery_api.QueryRespThrift, error)
	GetHisotryYcLine(c *gin.Context, count int64, mrid string, time string, time2 string) ([]*dataquery_api.GwMetaHistoryRecord, error)
}

// StatisticsService 统计数据服务接口
type StatisticsService interface {
	// GetConvergeData 获取台区聚合数据
	GetConvergeData(ctx context.Context, ids []string) ([]*dataquery_api.ConvergeData, error)

	// PhotovoltaicList 通过区域mrid获取光伏数据-配网
	PhotovoltaicList(ctx context.Context, regionMrid string) (*dataquery_api.PhotovoltaicVO, error)

	// PhotovoltaicPage 分页获取光伏数据-配网
	PhotovoltaicPage(ctx context.Context, pageNum int, pageSize int, regionMrid string) (*dataquery_api.PhotovoltaicVO, error)

	// PhotovoltaicStationInfo 查询光伏用户电站运行信息
	PhotovoltaicStationInfo(ctx context.Context, userMrid string) (*dataquery_api.PhotovoltaicStationVO, error)

	// EnergyStorageList 通过区域mrid获取储能数据-配网
	EnergyStorageList(ctx context.Context, regionMrid string) (*dataquery_api.EnergyStorageVO, error)

	// EnergyStoragePage 分页获取储能数据-配网
	EnergyStoragePage(ctx context.Context, pageNum, pageSize int, regionMrid string) (*dataquery_api.EnergyStorageVO, error)

	// EnergyStorageInfo 查询储能用户电站运行信息
	EnergyStorageInfo(ctx context.Context, userMrid string) (*dataquery_api.EnergyStorageUserVO, error)

	// ChargingList 通过用户mrid获取充电桩数据-配网
	ChargingList(ctx context.Context, userMrid string) (*dataquery_api.ChargingVO, error)

	// ChargingPowerLine 充电桩功率曲线查询-配网
	ChargingPowerLine(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordData, error)

	// UserPowerLine 用户功率曲线查询-配网
	UserPowerLine(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordData, error)

	// StoragePowerLine 储能充放电功率曲线查询-配网
	StoragePowerLine(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordData, error)

	// PhotovoltaicLine 光伏功率曲线查询-配网
	PhotovoltaicLine(ctx context.Context, beginTime, endTime, subregionMrid string) ([]*dataquery_api.HistoryRecordData, error)

	// PhotovoltaicRadioLine 光伏台区功率曲线查询-配网
	PhotovoltaicRadioLine(ctx context.Context, beginTime, endTime, subregionMrid string) ([]*dataquery_api.PhotoRadioLineVo, error)

	// TransformerPowerLine 配变功率曲线查询-配网
	TransformerPowerLine(ctx context.Context, beginTime, endTime, lineId string) ([]*dataquery_api.HistoryRecordData, error)

	// PowerLineByCondition 按条件查询功率曲线-配网
	PowerLineByCondition(ctx context.Context, beginTime, endTime, subregionMrid, stationMrid, feederMrid, radioAreaMrid string, equipmentType equipment_type_enum.EquipmentTypeEnum) ([]*dataquery_api.HistoryRecordData, error)

	// GetRealPowerByFeeders 按馈线列表查询聚合实时功率
	GetRealPowerByFeeders(ctx context.Context, feederIds []string) (*dataquery_api.StatisticsDataVO, error)
	//GetHistoryPowerByFeeders 按馈线列表查询聚合历史功率
	GetHistoryPowerByFeeders(ctx context.Context, beginTime, endTime string, feeders []string, typeParam equipment_type_enum.EquipmentTypeEnum) ([]*dataquery_api.HistoryRecordData, error)

	// PowerLineBySubregion 查询区域下聚合功率曲线-配网
	PowerLineBySubregion(ctx context.Context, beginTime, endTime, subregionMrid, stationMrid, feederMrid, radioAreaMrid string) (*dataquery_api.HistoryPowerLineVO, error)

	// BiogasStationInfo 查询沼气用户电站运行信息
	BiogasStationInfo(ctx context.Context, userMrid string) (*dataquery_api.PhotovoltaicStationVO, error)

	// WindStationInfo 查询风机用户电站运行信息
	WindStationInfo(ctx context.Context, userMrid string) (*dataquery_api.PhotovoltaicStationVO, error)

	// GetStateOfCharge 查询剩余电量和运行时间
	GetStateOfCharge(ctx context.Context, feeders []string) (*dataquery_api.ChargeTimeVO, error)

	// GetHomePageParams 查询系统首页新能源参数
	GetHomePageParams(ctx context.Context, subregionMrid string) (*dataquery_api.HomeParamsVO, error)

	// GetConsumeRate 查询台区光伏消纳率
	GetConsumeRate(ctx context.Context, radioAreaMrids []string) ([]*dataquery_api.ConsumeRateVO, error)

	// GetConventionLoadLine 查询区域常规负荷曲线
	GetConventionLoadLine(ctx context.Context, beginTime, endTime, subregionMrid string) ([]*dataquery_api.HistoryRecordData, error)

	// GetStorageAdjustment 查询区域下储能台区的上下调节能力
	GetStorageAdjustment(ctx context.Context, subregionMrid string) ([]*dataquery_api.StorageAdjustmentVO, error)
	// GetCourtsList 查询馈线下光伏或负荷台区列表
	GetCourtsList(ctx context.Context, feederId, typeParam string) ([]*tbaseradioarea.TBaseRadioArea, error)
	// GetCourtsListByType 查询馈线下指定类型设备的台区列表
	GetCourtsListByType(ctx context.Context, feederId, typeParam string) ([]*tbaseradioarea.TBaseRadioArea, error)
}

// RadioAreaMonitorService 台区实时监视服务接口
type RadioAreaMonitorService interface {
	// GetRadioUserList 通过用户mrid获取聚合数据-配网
	GetRadioUserList(ctx context.Context, userIds []string) ([]*dataquery_api.RadioAreaUserVO, error)

	// GetHistoryUserList 通过台区mrid获取历史数据曲线-配网
	GetHistoryUserList(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordVo, error)
	// GetHistoryBreakerList 通过馈线id获取出线侧开关历史数据曲线-配网
	GetHistoryBreakerList(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordVo, error)
	// GetRadioResource 查询台区资源-配网
	GetRadioResource(ctx context.Context, mrid string) (*dataquery_api.RadioResourceVO, error)
}

// FeederMonitoringService 馈线实时监视服务接口
type FeederMonitoringService interface {
	// RadioAreaList 通过馈线mrid获取实时台区数据
	RadioAreaList(ctx *gin.Context, feederMrid string) ([]*dataquery_api.RadioAreaVO, error)

	// LineOperatingByFeederMrid 通过馈线mrid获取线路运行数据
	LineOperatingByFeederMrid(ctx context.Context, feederMrid string) (*dataquery_api.LineOperatingVO, error)

	// AreaOperationByFeederMrid 通过馈线mrid获取台区运行状态数据
	AreaOperationByFeederMrid(ctx context.Context, feederMrid string) (*dataquery_api.RadioAreaTotalVO, error)

	// ElectricityUserByFeederMrid 通过馈线mrid获取用电用户状态数据
	ElectricityUserByFeederMrid(ctx context.Context, feederMrid string) (*dataquery_api.ElectricityUserVO, error)
}

// MicroNetworkService 微网服务接口
type MicroNetworkService interface {
	// GetMonitorData 查询微网监视总览数据
	GetMonitorData(ctx context.Context, powerAreaMrid string) (*dataquery_api.MonitorDataVO, error)
	// GetMonitorHistoryData 查询微网监视功率曲线
	GetMonitorHistoryData(ctx context.Context, beginTime, endTime, powerAreaMrid string) ([]*dataquery_api.HistoryRecordVo, error)
	// GetNetworkHistoryData 查询微网监视并网点监视曲线
	GetNetworkHistoryData(ctx context.Context, beginTime, endTime, powerAreaMrid string) ([]*dataquery_api.HistoryRecordVo, error)
	// GetRunData 查询运行信息-配网
	GetRunData(ctx context.Context, powerAreaMrid string) (*dataquery_api.StatisticsDataVO, error)
	// GetAdjustRange 查询可调能力-配网
	GetAdjustRange(ctx context.Context, powerAreaMrid string) (*dataquery_api.RangeDataVO, error)
	// GetBreakerStatus 查询可控断路器状态
	GetBreakerStatus(ctx context.Context, powerAreaMrid string) (*dataquery_api.YxStatusVO, error)
	// GetRealTimeData 查询微网当前实时数据
	GetRealTimeData(ctx context.Context, powerAreaMrid string) (*dataquery_api.RealTimeDataVO, error)
	// GetNetworkDataVo 查询微电网实时数据-彭家沟
	GetNetworkDataVo(ctx context.Context, powerAreaMrid string) (*dataquery_api.NetworkDataVO, error)
	// GetNetworkEquipment 查询微电网下绑定的设备-彭家沟
	GetNetworkEquipment(ctx context.Context, powerAreaMrid string, equipmentType, smallType *int) ([]*tbaseequipment.TBaseEquipment, error)
	// GetNetworkPower 查询微电网下的用电成本-彭家沟
	GetNetworkPower(ctx context.Context, powerAreaMrid string) (*dataquery_api.MicroPowerVO, error)
	// GetStrategyMonitor 查询策略监视详情
	GetStrategyMonitor(ctx context.Context, powerAreaMrid string) (*dataquery_api.StrategyMonitorVO, error)
}
