package srv_interface

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"net/http"
)

// DataQueryService 数据查询服务接口
type DataQueryService interface {
	OperationMonitoringService() OperationMonitoringService
	RealtimeDataQueryService() RealtimeDataQueryService
	ConventionLoadService() ConventionLoadService
	ExportDataService() ExportDataService
	HistoryService() HistoryService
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
	GetHistoryDataByCondition(ctx context.Context, table string, mridList []string, startOfDayTimestamp int64, endOfDayTimestamp int64) ([]*dataquery_api.HistoryRecord, error)
}
