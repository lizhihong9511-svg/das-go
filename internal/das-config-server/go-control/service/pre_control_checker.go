package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	"log"
)

// PreControlChecker 遥控前检查器
type PreControlChecker struct {
	redisUtil *redis.Client
}

// NewPreControlChecker 创建新的遥控前检查器
func NewPreControlChecker(redisUtil *redis.Client) *PreControlChecker {
	return &PreControlChecker{
		redisUtil: redisUtil,
	}
}

// CheckParameters 检查遥控参数
func (pcc *PreControlChecker) CheckParameters(taskInfo *model.YKTaskInfo) bool {
	if taskInfo == nil {
		log.Println("TaskInfo is nil")
		return false
	}

	if taskInfo.YKData.MRID == "" {
		log.Println("MRID is empty")
		return false
	}

	if taskInfo.Timeout <= 0 {
		log.Println("Timeout is invalid")
		return false
	}

	return true
}

// CheckTagRights 检查挂牌权限
func (pcc *PreControlChecker) CheckTagRights(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	// TODO: 实现挂牌权限检查逻辑
	// 检查是否挂牌且牌禁止控制操作，因为挂了禁止控制的牌不能遥控，应提示："已被挂牌禁止控制"
	log.Printf("Checking tag rights for device: %s", ykCfg.Description)
}

// OffOnAllowCheck 控0、控1允许操作条件校验
func (pcc *PreControlChecker) OffOnAllowCheck(ykCfg *model.TScadaYk, taskInfo *model.YKTaskInfo, resultReason *model.YKResultReason) bool {
	log.Printf("Checking off/on allow for device: %s", ykCfg.Description)

	offAllow := ykCfg.OffAllow
	onAllow := ykCfg.OnAllow
	if offAllow == "" && onAllow == "" {
		return true
	}

	log.Printf("开始【控0/控1】允许操作条件校验。【控0】允许操作条件:%s, 【控1】允许操作条件:%s", offAllow, onAllow)

	ctrlData := taskInfo.YKData
	if int(ctrlData.Value) == 0 { // Off - 控0(分)
		if offAllow != "" {
			log.Println("开始【控0(分)】允许操作条件校验。")
			// TODO: 解析表达式 mridType:mrid=value 并校验
			return true
		}
	} else { // On - 控1(合)
		if onAllow != "" {
			log.Println("开始【控1(合)】允许操作条件校验。")
			// TODO: 解析表达式 mridType:mrid=value 并校验
			return true
		}
	}

	return true
}

// CheckTwoYk 检测该点是否为双遥控点
func (pcc *PreControlChecker) CheckTwoYk(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) *model.TScadaYk {
	// TODO: 实现双遥控点检测逻辑
	// 检测遥控点是否为双遥控点，并返回相应的配置信息
	log.Printf("Checking if device is dual control: %s", ykCfg.Description)
	return ykCfg
}

// CheckFangweiCheck 防误校验检查
func (pcc *PreControlChecker) CheckFangweiCheck(ykCfg *model.TScadaYk, taskInfo *model.YKTaskInfo, resultReason *model.YKResultReason) bool {
	// 检查是否需要防误校验
	if ykCfg.FwFlag != 1 {
		log.Println("Fangwei check not required")
		return true
	}

	// 获取关联设备
	equipment, err := pcc.redisUtil.GetTBaseEquipment(ykCfg.EquipmentMrid)
	if err != nil || equipment == nil {
		log.Printf("Failed to get equipment for fangwei check: %v", err)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "获取关联设备失败，无法进行防误校验"
		return false
	}

	// TODO: 实现具体的防误校验逻辑
	log.Printf("Performing fangwei check for device: %s", ykCfg.Description)
	return true
}

// CheckAssociatePoint 检查关联点状态
func (pcc *PreControlChecker) CheckAssociatePoint(ykCfg *model.TScadaYk, taskInfo *model.YKTaskInfo, resultReason *model.YKResultReason) bool {
	// 检查是否有关联点
	if ykCfg.AssociateMrid == "" {
		log.Println("No associate point to check")
		return true
	}

	// 获取关联点的实时数据
	var dtData interface{}
	var err error

	switch ykCfg.AssociateMridType {
	case 1: // 遥信
		dtData, err = pcc.redisUtil.GetTDtYx(ykCfg.AssociateMrid)
	case 2: // 遥测
		// TODO: 实现遥测数据获取
		log.Println("遥测关联点检查待实现")
		return true
	default:
		log.Printf("Unknown associate mrid type: %d", ykCfg.AssociateMridType)
		return true
	}

	if err != nil {
		log.Printf("Failed to get associate point data: %v", err)
		// 这里可以选择继续执行或失败，取决于业务要求
		return true
	}

	if dtData == nil {
		log.Printf("Associate point data is nil for mrid: %s", ykCfg.AssociateMrid)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "关联点数据不存在"
		return false
	}

	log.Printf("Checked associate point: %s", ykCfg.AssociateMrid)
	return true
}

// ValidateCtrlData 验证遥控数据
func (pcc *PreControlChecker) ValidateCtrlData(data *model.CtrlReqData) bool {
	if data.MRID == "" {
		log.Println("MRID is empty in control data")
		return false
	}

	// 验证类型是否有效
	switch data.Type {
	case 0, 1, 2, 3: // 取消、预置、执行、直接控制
		return true
	default:
		log.Printf("Invalid control type: %d", data.Type)
		return false
	}
}
