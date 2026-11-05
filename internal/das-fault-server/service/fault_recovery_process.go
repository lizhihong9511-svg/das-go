package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/12 14:26
 * @desc
 * @version 1.0
 */

// FaultRecoveryProcessService 故障处理业务接口
type FaultRecoveryProcessService interface {
	FaultRecoveryProcessRun(ctx context.Context, faultInfoDto *api.FaultInfoDTO) (bool, error)
}

// faultRecoveryProcessService 业务实现
type faultRecoveryProcessService struct {
	faLoadTransferService      FaLoadTransferService
	faultProcessRecordService  FaultProcessRecordService
	faultLineConfigService     FaultLineConfigService
	faultProcessService        FaultProcessService
	faultRecoveryRecordService FaultRecoveryRecordService
	faultSectionJudgeService   FaultSectionJudgeService
	faultRecoveryRecordRepo    store.FaultRecoveryRecordRepository
	operationRepo              store.OperationRepository
	redisClientDB1             *redis.Client
	faBasicFunction            *FaBasicFunction
}

func newFaultRecoveryProcessService(
	faLoadTransferService FaLoadTransferService,
	faultProcessRecordService FaultProcessRecordService,
	faultLineConfigService FaultLineConfigService,
	faultProcessService FaultProcessService,
	faultRecoveryRecordService FaultRecoveryRecordService,
	faultSectionJudgeService FaultSectionJudgeService,
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	operationRepo store.OperationRepository,
	faBasicFunction *FaBasicFunction,
) (*faultRecoveryProcessService, error) {

	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "init redis db1 failed: %v", err)
	}
	return &faultRecoveryProcessService{
		faLoadTransferService:      faLoadTransferService,
		faultProcessRecordService:  faultProcessRecordService,
		faultLineConfigService:     faultLineConfigService,
		faultProcessService:        faultProcessService,
		faultRecoveryRecordService: faultRecoveryRecordService,
		faultSectionJudgeService:   faultSectionJudgeService,
		faultRecoveryRecordRepo:    faultRecoveryRecordRepo,
		operationRepo:              operationRepo,
		redisClientDB1:             redisDB1,
		faBasicFunction:            faBasicFunction,
	}, nil
}

func (s *faultRecoveryProcessService) FaultRecoveryProcessRun(ctx context.Context, faultInfoDto *api.FaultInfoDTO) (bool, error) {
	faultId := faultInfoDto.FaultID
	if strings.TrimSpace(faultId) == "" {
		log.Error("faultId为空")
		return false, errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}
	if faultInfoDto.GraphID == 0 {
		log.Error("graphId为空")
		return false, errors.WithCode(code.ErrBusinessCode, "graphId为空")
	}
	graphId := strconv.FormatInt(faultInfoDto.GraphID, 10)
	redisClient := s.redisClientDB1
	faultRecordTable, recErr := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	if recErr != nil {
		faultRecordTable = nil
	}
	if faultRecordTable == nil {
		log.Error("无故障记录", zap.String("faultId", faultId))
		return false, errors.WithCode(code.ErrBusinessCode, "无故障记录")
	}

	// 获取线路配置文件
	faultConfigParamDTO := &api.FaultConfigParamDTO{LineID: faultRecordTable.FeederID}
	lineCfg, err := s.faultLineConfigService.GetLineCfg(ctx, faultConfigParamDTO)
	if err != nil {
		log.Error("获取线路配置失败",
			zap.Error(err),
			zap.String("feederMrid", faultRecordTable.FeederID),
			zap.String("faultId", faultId))
		return false, err
	}
	if lineCfg == nil {
		log.Error("线路配置为空",
			zap.String("feederMrid", faultRecordTable.FeederID),
			zap.String("faultId", faultId))
		return false, errors.WithCode(code.ErrBusinessCode, "线路配置为空")
	}

	log.Info("线路配置信息",
		zap.String("线路名", lineCfg.LineName),
		zap.String("FA阶段", lineCfg.FaStage.String()),
		zap.String("启动条件", lineCfg.FaStartDTO.StartCondition.String()))

	if lineCfg.FaStage == enums.FaultStageClose {
		return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("%s配置为%s", lineCfg.LineName, enums.FaultStageClose.String()))
	}
	log.Info("故障自愈流程开始", zap.String("faultId", faultId), zap.Any("faultInfoDto", faultInfoDto))

	tripEquipId := faultRecordTable.TripEquipID

	// 写入故障发生数据
	strValue := fmt.Sprintf("%s %s %s “%s断路器跳闸”+%s故障发生",
		faultRecordTable.HappenTime,
		faultRecordTable.StationName,
		faultRecordTable.FeederName,
		faultRecordTable.TripEquipmentName,
		faultRecordTable.Protype)
	err = s.faultProcessService.WriteFaultOccurrenceData(ctx, faultId, strValue)
	if err != nil {
		log.Error("写入故障发生数据失败", zap.Error(err))
		return false, errors.WithCode(code.ErrBusinessCode, "写入故障发生数据失败:%v", err)
	}

	//推送事件告警
	tm := time.Now().UnixMilli()
	if len(faultInfoDto.FaultList) > 0 && faultInfoDto.FaultList[0].Datetime != "" {
		t, err := faultInfoDto.FaultList[0].GetLocalDatetime()
		if err == nil {
			tm = t.UnixMilli()
		}
	}
	// TODO 推送事件告警
	log.Info("推送事件告警 ", zap.Any("告警内容", strValue), zap.Any("time", tm))

	// 根据过流信号进行故障定位，获取故障区间
	faultSection, err := s.faultSectionJudgeService.CurFaultSectionJudge(faultId)
	if err != nil {
		log.Error("获取故障区间失败", zap.Error(err))
		return false, errors.WithCode(code.ErrBusinessCode, "获取故障区间失败:%v", err)
	}
	faultRecordTable, recErr2 := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	if recErr2 != nil {
		faultRecordTable = nil
	}
	if faultRecordTable == nil {
		log.Error("无故障记录", zap.String("faultId", faultId))
		return false, errors.WithCode(code.ErrBusinessCode, "无故障记录")
	}

	faultTypeEnum := enums.FaultTypeTrip
	if faultRecordTable.KeepClose == 1 {
		faultTypeEnum = enums.FaultTypeTransient
	}
	// 更新故障自愈记录：与 Java 一致，无论瞬时/永久故障均执行更新
	now := time.Now()
	err = s.faultRecoveryRecordRepo.Update(ctx, &api.FaultRecoveryRecord{
		FaultId:       faultId,
		SnapName:      faultRecordTable.AreaDescribe,
		FaultTypeEnum: faultTypeEnum,
		BaseModel: api.BaseModel{
			UpdateBy:   "System",
			UpdateTime: &now,
		},
	})
	if err != nil {
		log.Error("更新故障自愈记录失败", zap.String("faultId", faultId), zap.Error(err))
	}

	if faultRecordTable.KeepClose == 1 {
		log.Info("瞬时故障", zap.String("faultId", faultId))
		return true, nil
	}

	if faultSection == nil || len(faultSection) == 0 {
		log.Error("调用CurFaultSectionJudge获取故障区间为空", zap.String("faultId", faultId))
		return false, errors.WithCode(code.ErrBusinessCode, "调用CurFaultSectionJudge获取故障区间为空")
	}

	switch lineCfg.FaStage {
	case enums.FaultStageOpen:
		log.Info("该馈线设置为故障启动自愈（启动FA）,无隔离转供方案，之后转人工模式",
			zap.String("faultId", faultId),
			zap.String("feederName", lineCfg.LineName),
			zap.String("faStage", lineCfg.FaStage.String()))
		return true, nil

	case enums.FaultStagePosition:
		log.Info("该馈线设置为只到故障定位(自动定位),生成未执行隔离转供方案，之后转人工模式",
			zap.String("faultId", faultId),
			zap.String("feederName", lineCfg.LineName),
			zap.String("faStage", lineCfg.FaStage.String()))
		isAutos := 0
		if lineCfg.FaIsolateDTO.ExecuteMethod == enums.ExecuteMethodManual {
			isAutos = 1
			redisKey := constant.FA_RECORD + faultId
			if err := redisClient.HSet(ctx, redisKey, "isautos", isAutos).Err(); err != nil {
				log.Error("设置isautos失败", zap.Error(err))
			}
		}

		faLoadTransferDto := &api.FaLoadTransferDTO{
			NService:        1,
			NReqKind:        4,
			FaultId:         faultId,
			FeederID:        faultInfoDto.FeederID,
			FeederName:      faultRecordTable.FeederName,
			StationName:     faultRecordTable.StationName,
			GraphID:         graphId,
			TripDevID:       tripEquipId,
			StrDelAreaID:    "",
			StrTransferList: "",
			StrDelEquip:     "",
			IsAutos:         isAutos,
		}

		if err := s.faLoadTransferService.MainLoadTransfer(ctx, faLoadTransferDto); err != nil {
			log.Error("故障负荷转供执行失败", zap.String("faultId", faultId), zap.Error(err))
		} else {
			log.Info("故障负荷转供方案生成成功", zap.String("faultId", faultId))
		}
		return true, nil

	case enums.FaultStageIsolate:
		log.Info("该馈线设置为只到隔离方案，之后转人工模式",
			zap.String("faultId", faultId),
			zap.String("feederName", lineCfg.LineName),
			zap.String("faStage", lineCfg.FaStage.String()))
		isAutos := 0
		if lineCfg.FaIsolateDTO.ExecuteMethod == enums.ExecuteMethodManual {
			isAutos = 1
			redisKey := constant.FA_RECORD + faultId
			if err := redisClient.HSet(ctx, redisKey, "isautos", isAutos).Err(); err != nil {
				log.Error("设置isautos失败", zap.Error(err))
			}
		}

		faLoadTransferDto := &api.FaLoadTransferDTO{
			NService:        1,
			NReqKind:        1,
			FaultId:         faultId,
			FeederID:        faultInfoDto.FeederID,
			FeederName:      faultRecordTable.FeederName,
			StationName:     faultRecordTable.StationName,
			GraphID:         graphId,
			TripDevID:       tripEquipId,
			StrDelAreaID:    "",
			StrTransferList: "",
			StrDelEquip:     "",
			IsAutos:         isAutos,
		}

		if err := s.faLoadTransferService.MainLoadTransfer(ctx, faLoadTransferDto); err != nil {
			log.Error("故障负荷转供执行失败", zap.String("faultId", faultId), zap.Error(err))
		} else {
			log.Info("故障负荷转供方案生成成功", zap.String("faultId", faultId))
		}

		if lineCfg.FaIsolateDTO.ExecuteMethod == enums.ExecuteMethodManual {
			redisKey := constant.FA_RECORD + faultId
			if err := redisClient.HSet(ctx, redisKey, "isautos", 1).Err(); err != nil {
				log.Error("设置isautos失败", zap.Error(err))
			}
		} else if lineCfg.FaIsolateDTO.ExecuteMethod == enums.ExecuteMethodAutomatic {
			res, err := s.faultProcessRecordService.ExecuteScheme(ctx, faultId, 2)
			if err != nil {
				log.Error("执行方案失败", zap.Error(err))
			}
			log.Info("执行方案成功", zap.String("faultId", faultId), zap.Any("res", res))
		}
		return true, nil

	case enums.FaultStageIsolateUpRecovery, enums.FaultStageIsolateUpDownRecovery, enums.FaultStageIsolateDownRecovery:
		log.Info("该馈线设置为自动模式",
			zap.String("faultId", faultId),
			zap.String("feederName", lineCfg.LineName),
			zap.String("faStage", lineCfg.FaStage.String()))
		isAutos := 0

		faLoadTransferDto := &api.FaLoadTransferDTO{
			NService:        1,
			NReqKind:        4,
			FaultId:         faultId,
			FeederID:        faultInfoDto.FeederID,
			FeederName:      faultRecordTable.FeederName,
			StationName:     faultRecordTable.StationName,
			GraphID:         graphId,
			TripDevID:       tripEquipId,
			StrDelAreaID:    "",
			StrTransferList: "",
			StrDelEquip:     "",
			IsAutos:         isAutos,
		}

		if err := s.faLoadTransferService.MainLoadTransfer(ctx, faLoadTransferDto); err != nil {
			log.Error("故障负荷转供执行失败", zap.String("faultId", faultId), zap.Error(err))
		} else {
			log.Info("故障负荷转供方案生成成功", zap.String("faultId", faultId))
		}

		if lineCfg.FaIsolateDTO.ExecuteMethod == enums.ExecuteMethodManual {
			redisKey := constant.FA_RECORD + faultId
			if err := redisClient.HSet(ctx, redisKey, "isautos", 1).Err(); err != nil {
				log.Error("设置isautos失败", zap.Error(err))
			}
		} else if lineCfg.FaIsolateDTO.ExecuteMethod == enums.ExecuteMethodAutomatic {
			res, err := s.faultProcessRecordService.ExecuteScheme(ctx, faultId, 2)
			if err != nil {
				log.Error("执行方案失败", zap.Error(err))
			}
			log.Info("执行方案成功", zap.String("faultId", faultId), zap.Any("res", res))
		}
		return true, nil
	}
	log.Info("故障自愈流程方案生成结束", zap.String("faultId", faultId))
	return true, nil
}
