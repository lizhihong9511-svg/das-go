package service

/**
 * @author lizhihong
 * @version 1.0
 * Create by 2026/5/26
 * @description: 故障处理功能配置（线路）服务
 */

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"gorm.io/gorm"
)

// FaultLineConfigService 故障处理功能配置（线路）服务接口
type FaultLineConfigService interface {
	SaveLineCfg(ctx context.Context, dto *api.FaultConfigDTO) error
	QueryPage(ctx context.Context, dto *api.FaultConfigPageDTO, regionID, tenantID, tokenID string) (*PageResult[*api.FaultConfigVO], error)
	GetByKey(ctx context.Context, id string) (*api.FaultConfigVO, error)
	GetByFeedID(ctx context.Context, feedIDs []string) ([]string, error)
	UpdateLineCfg(ctx context.Context, dto *api.FaultConfigDTO) error
	DelLineCfg(ctx context.Context, configID string) error
	GetLineCfg(ctx context.Context, dto *api.FaultConfigParamDTO) (*api.FaultConfigVO, error)
	GetLineTree(ctx context.Context, tenantID, regionID, tokenID string) ([]*api.DataTreeNode, error)
}

// PageResult 通用分页结果
type PageResult[T any] struct {
	List      []T   `json:"rows"`
	Total     int64 `json:"total"`
	Page      int64 `json:"pageIndex"`
	PageSize  int64 `json:"pageSize"`
	PageCount int64 `json:"pageCount"`
}

// 外部服务依赖接口（待后续对接实现）

type deviceFeignService interface {
	GetSubsLineTree(tenantID string) ([]*api.DataTreeNode, error)
}

type treeBaseDubbo interface {
	GetRouteByMrid(mrid, objType string) (*RouteVO, error)
}

type baseFeederDubbo interface {
	Update(dto *BaseFeederDTO, state string) error
}

type faultTopologyService interface {
	QueryAdjacentFaGraphAndFeederTopology(feedID, state string) (map[string]string, error)
}

// RouteVO 线路路由信息
type RouteVO struct {
	SubregionAreaMrid string `json:"subregionAreaMrid"`
}

// BaseFeederDTO 馈线基础信息 DTO
type BaseFeederDTO struct {
	Mrid                    string `json:"mrid"`
	Name                    string `json:"name"`
	FeederAutomationFlag    int    `json:"feederAutomationFlag"`
	FeederAutomationPattern string `json:"feederAutomationPattern"`
}

type faultLineConfigService struct {
	faultConfigRepo   store.FaultConfigRepository
	deviceService     deviceFeignService
	treeBaseService   treeBaseDubbo
	baseFeederService baseFeederDubbo
	faultTopoService  faultTopologyService
}

func newFaultLineConfigService(
	faultConfigRepo store.FaultConfigRepository,
	deviceService deviceFeignService,
	treeBaseService treeBaseDubbo,
	baseFeederService baseFeederDubbo,
	faultTopoService faultTopologyService,
) *faultLineConfigService {
	return &faultLineConfigService{
		faultConfigRepo:   faultConfigRepo,
		deviceService:     deviceService,
		treeBaseService:   treeBaseService,
		baseFeederService: baseFeederService,
		faultTopoService:  faultTopoService,
	}
}

// SaveLineCfg 保存功能配置（线路）
func (s *faultLineConfigService) SaveLineCfg(ctx context.Context, dto *api.FaultConfigDTO) error {
	faStart, _ := json.Marshal(dto.FaStartDTO)
	faPosition, _ := json.Marshal(dto.FaPositionDTO)
	faIsolate, _ := json.Marshal(dto.FaIsolateDTO)
	faUpRecovery, _ := json.Marshal(dto.FaUpRecoveryDTO)
	faDownRecovery, _ := json.Marshal(dto.FaDownRecoveryDTO)
	autoProcess, _ := json.Marshal(dto.AutoProcessDTO)
	faultFeedConfig, _ := json.Marshal(dto.FaultFeedConfigDTO)

	for _, lineDTO := range dto.LineDTOs {
		subregionID := ""
		if s.treeBaseService != nil {
			routeData, err := s.treeBaseService.GetRouteByMrid(lineDTO.LineID, "Feeder")
			if err != nil {
				log.Warnf("获取线路 %s 所属区域信息失败: %v", lineDTO.LineID, err)
			} else if routeData != nil {
				subregionID = routeData.SubregionAreaMrid
			}
		}

		count, err := s.faultConfigRepo.CountByLineID(ctx, lineDTO.LineID)
		if err != nil {
			return fmt.Errorf("查询线路配置失败: %w", err)
		}
		if count > 0 {
			return fmt.Errorf("线路【%s】已有配置，请选择其他线路", lineDTO.LineName)
		}

		faultConfig := &api.FaultConfig{
			ID:                  utils.NewUUID(),
			FaStage:             dto.FaStage,
			FaStartJSON:         string(faStart),
			FaPositionJSON:      string(faPosition),
			FaIsolateJSON:       string(faIsolate),
			FaUpRecoveryJSON:    string(faUpRecovery),
			FaDownRecoveryJSON:  string(faDownRecovery),
			AutoProcessJSON:     string(autoProcess),
			FaultFeedConfigJSON: string(faultFeedConfig),
			LineID:              lineDTO.LineID,
			LineName:            lineDTO.LineName,
			SubstationID:        lineDTO.SubstationID,
			SubstationName:      lineDTO.SubstationName,
			SubregionID:         subregionID,
			Status:              1,
			CreateTime:          time.Now(),
			UpdateTime:          time.Now(),
			CreateBy:            "System",
			UpdateBy:            "System",
		}
		if err := s.faultConfigRepo.Save(ctx, faultConfig); err != nil {
			return fmt.Errorf("保存配置失败: %w", err)
		}

		if s.baseFeederService != nil && dto.FaultFeedConfigDTO != nil {
			baseFeederDTO := &BaseFeederDTO{
				Mrid:                    lineDTO.LineID,
				Name:                    lineDTO.LineName,
				FeederAutomationFlag:    dto.FaultFeedConfigDTO.FeederAutomationFlag,
				FeederAutomationPattern: fmt.Sprintf("%v", dto.FaultFeedConfigDTO.FeederAutomationPattern),
			}
			if err := s.baseFeederService.Update(baseFeederDTO, "REAL_TIME_STATE"); err != nil {
				log.Warnf("更新馈线基础信息失败: %v", err)
			}
		}
	}
	return nil
}

// QueryPage 分页获取馈线自动化线路配置列表
func (s *faultLineConfigService) QueryPage(ctx context.Context, dto *api.FaultConfigPageDTO, regionID, tenantID, tokenID string) (*PageResult[*api.FaultConfigVO], error) {
	conds := make([]func(*gorm.DB) *gorm.DB, 0)
	if dto.ExecuteMethodEnum != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("fa_isolate_json LIKE ?", "%"+string(dto.ExecuteMethodEnum)+"%")
		})
	}
	if dto.FeederID != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("line_id = ?", dto.FeederID)
		})
	}
	if dto.StationID != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("substation_id = ?", dto.StationID)
		})
	}
	if regionID != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("subregion_id = ?", regionID)
		})
	}
	if dto.StartConditionEnum != "" {
		conds = append(conds, func(db *gorm.DB) *gorm.DB {
			return db.Where("fa_start_json LIKE ?", "%"+string(dto.StartConditionEnum)+"%")
		})
	}

	list, total, err := s.faultConfigRepo.Page(ctx, dto.PageIndex, dto.PageSize, conds...)
	if err != nil {
		return nil, fmt.Errorf("分页查询配置失败: %w", err)
	}

	voList := make([]*api.FaultConfigVO, 0, len(list))
	for _, cfg := range list {
		voList = append(voList, s.toVO(cfg))
	}

	// 计算总页数 PageCount
	var pageCount int64
	pageSize := int64(dto.PageSize)
	if pageSize <= 0 {
		pageCount = 0
	} else {
		// 向上取整：(总数 + 每页条数 - 1) / 每页条数
		pageCount = (total + pageSize - 1) / pageSize
	}

	return &PageResult[*api.FaultConfigVO]{
		List:      voList,
		Total:     total,
		Page:      int64(dto.PageIndex),
		PageSize:  pageSize,
		PageCount: pageCount,
	}, nil
}

// GetByKey 根据主键id获取配置
func (s *faultLineConfigService) GetByKey(ctx context.Context, id string) (*api.FaultConfigVO, error) {
	cfg, err := s.faultConfigRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("查询配置失败: %w", err)
	}
	if cfg == nil {
		return nil, nil
	}
	return s.toVO(cfg), nil
}

// GetByFeedID 根据feedid获取关联feedid的配置
func (s *faultLineConfigService) GetByFeedID(ctx context.Context, feedIDs []string) ([]string, error) {
	feedIDSet := make(map[string]struct{})
	for _, feedID := range feedIDs {
		if s.faultTopoService != nil {
			adjacentFeeds, err := s.faultTopoService.QueryAdjacentFaGraphAndFeederTopology(feedID, "REAL_TIME_STATE")
			if err != nil {
				log.Warnf("查询相邻拓扑失败: %v", err)
				continue
			}
			for _, v := range adjacentFeeds {
				feedIDSet[v] = struct{}{}
			}
		}
	}
	result := make([]string, 0, len(feedIDSet))
	for k := range feedIDSet {
		result = append(result, k)
	}
	return result, nil
}

// UpdateLineCfg 修改配置
func (s *faultLineConfigService) UpdateLineCfg(ctx context.Context, dto *api.FaultConfigDTO) error {
	updates := make(map[string]interface{})
	if dto.FaStage != "" {
		updates["fa_stage"] = dto.FaStage
	}
	if dto.FaStartDTO != nil {
		data, _ := json.Marshal(dto.FaStartDTO)
		updates["fa_start_json"] = string(data)
	}
	if dto.FaPositionDTO != nil {
		data, _ := json.Marshal(dto.FaPositionDTO)
		updates["fa_position_json"] = string(data)
	}
	if dto.FaIsolateDTO != nil {
		data, _ := json.Marshal(dto.FaIsolateDTO)
		updates["fa_isolate_json"] = string(data)
	}
	if dto.FaUpRecoveryDTO != nil {
		data, _ := json.Marshal(dto.FaUpRecoveryDTO)
		updates["fa_up_recovery_json"] = string(data)
	}
	if dto.FaDownRecoveryDTO != nil {
		data, _ := json.Marshal(dto.FaDownRecoveryDTO)
		updates["fa_down_recovery_json"] = string(data)
	}
	if dto.AutoProcessDTO != nil {
		data, _ := json.Marshal(dto.AutoProcessDTO)
		updates["auto_process_json"] = string(data)
	}
	if dto.FaultFeedConfigDTO != nil {
		data, _ := json.Marshal(dto.FaultFeedConfigDTO)
		updates["fault_feed_config_json"] = string(data)
	}

	cfg := &api.FaultConfig{ID: dto.ID}
	return s.faultConfigRepo.Update(ctx, cfg)
}

// DelLineCfg 删除馈线自动化线路配置（逻辑删除）
func (s *faultLineConfigService) DelLineCfg(ctx context.Context, configID string) error {
	if strings.TrimSpace(configID) == "" {
		return fmt.Errorf("配置id不能为空")
	}
	return s.faultConfigRepo.Delete(ctx, configID)
}

// GetLineCfg 根据线路id或名称，获取配置
func (s *faultLineConfigService) GetLineCfg(ctx context.Context, dto *api.FaultConfigParamDTO) (*api.FaultConfigVO, error) {
	if strings.TrimSpace(dto.LineID) == "" && strings.TrimSpace(dto.LineName) == "" {
		return nil, fmt.Errorf("线路id或名称不能都为空")
	}

	// 默认配置
	defaultCfg := &api.FaultConfigVO{
		FaStage: enums.FaultStageOpen,
		FaStartDTO: &api.FaStartDTO{
			StartCondition:    enums.StartConditionTripProtect,
			ContinueFaultTime: 60,
			ProtectTripTime:   60,
			TowTripRangeTime:  30,
			TripProtectTime:   30,
		},
		FaPositionDTO: &api.FaPositionDTO{
			CurrentFaultIntervalJudgeTime: 30,
		},
		FaIsolateDTO: &api.FaIsolateDTO{
			ExecuteMethod: enums.ExecuteMethodManual,
		},
		FaUpRecoveryDTO: &api.FaUpRecoveryDTO{
			FaultExecWaitTime: 30,
		},
		FaDownRecoveryDTO: &api.FaDownRecoveryDTO{
			IsolateFailStrategy:  enums.IsolateFailStrategyExpandIsolateRange,
			LoadRejectStrategy:   enums.LoadRejectStrategyMinLoadReject,
			TransferDeviceOpt:    enums.TransferDeviceOptAutomation,
			TransferFailStrategy: enums.TransferFailStrategyChooseOtherRoute,
			TransferStrategy:     enums.TransferStrategyPriority,
		},
		AutoProcessDTO: &api.AutoProcessDTO{
			DevRemoteControlTimes:   3,
			DevRemoteControlTimeOut: 35,
		},
		FaultFeedConfigDTO: &api.FaultFeedConfigDTO{
			FeederAutomationFlag:    1,
			FeederAutomationPattern: enums.FeedStageCurrent,
			IsClosedLoop:            false,
			IsMissingInformation:    false,
		},
	}

	var cfg *api.FaultConfig
	var err error
	if strings.TrimSpace(dto.LineID) != "" {
		cfg, err = s.faultConfigRepo.GetByLineID(ctx, dto.LineID)
	} else {
		cfg, err = s.faultConfigRepo.GetByLineName(ctx, dto.LineName)
	}
	if err != nil {
		return nil, fmt.Errorf("查询配置失败: %w", err)
	}
	if cfg == nil {
		return defaultCfg, nil
	}
	return s.toVO(cfg), nil
}

// GetLineTree 获取变电站-线路树形结构信息
func (s *faultLineConfigService) GetLineTree(ctx context.Context, tenantID, regionID, tokenID string) ([]*api.DataTreeNode, error) {
	if s.deviceService == nil {
		return nil, fmt.Errorf("设备服务未初始化")
	}
	subsLineTree, err := s.deviceService.GetSubsLineTree(tenantID)
	if err != nil {
		return nil, fmt.Errorf("获取变电站-线路树失败: %w", err)
	}

	lineIDs, err := s.faultConfigRepo.ListLineIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取已配置线路失败: %w", err)
	}
	lineIDSet := make(map[string]struct{}, len(lineIDs))
	for _, id := range lineIDs {
		lineIDSet[id] = struct{}{}
	}

	for _, subs := range subsLineTree {
		subs.OtherInfo = false
		if subs.Children != nil {
			for _, line := range subs.Children {
				if _, exists := lineIDSet[line.ID]; exists {
					line.OtherInfo = false
				} else {
					line.OtherInfo = true
				}
			}
		}
	}
	return subsLineTree, nil
}

// toVO 将 Model 转换为 VO
func (s *faultLineConfigService) toVO(cfg *api.FaultConfig) *api.FaultConfigVO {
	vo := &api.FaultConfigVO{
		ID:             cfg.ID,
		LineID:         cfg.LineID,
		LineName:       cfg.LineName,
		SubstationID:   cfg.SubstationID,
		SubstationName: cfg.SubstationName,
		FaStage:        cfg.FaStage,
	}
	if cfg.FaStartJSON != "" {
		var dto api.FaStartDTO
		_ = json.Unmarshal([]byte(cfg.FaStartJSON), &dto)
		vo.FaStartDTO = &dto
	}
	if cfg.FaPositionJSON != "" {
		var dto api.FaPositionDTO
		_ = json.Unmarshal([]byte(cfg.FaPositionJSON), &dto)
		vo.FaPositionDTO = &dto
	}
	if cfg.FaIsolateJSON != "" {
		var dto api.FaIsolateDTO
		_ = json.Unmarshal([]byte(cfg.FaIsolateJSON), &dto)
		vo.FaIsolateDTO = &dto
	}
	if cfg.FaUpRecoveryJSON != "" {
		var dto api.FaUpRecoveryDTO
		_ = json.Unmarshal([]byte(cfg.FaUpRecoveryJSON), &dto)
		vo.FaUpRecoveryDTO = &dto
	}
	if cfg.FaDownRecoveryJSON != "" {
		var dto api.FaDownRecoveryDTO
		_ = json.Unmarshal([]byte(cfg.FaDownRecoveryJSON), &dto)
		vo.FaDownRecoveryDTO = &dto
	}
	if cfg.AutoProcessJSON != "" {
		var dto api.AutoProcessDTO
		_ = json.Unmarshal([]byte(cfg.AutoProcessJSON), &dto)
		vo.AutoProcessDTO = &dto
	}
	if cfg.FaultFeedConfigJSON != "" {
		var dto api.FaultFeedConfigDTO
		_ = json.Unmarshal([]byte(cfg.FaultFeedConfigJSON), &dto)
		vo.FaultFeedConfigDTO = &dto
	}
	return vo
}
