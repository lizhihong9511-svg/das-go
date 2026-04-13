package utils

//
//import (
//	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
//	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
//	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
//	"git.utapp.cn/das-go/internal/das-config-server/service"
//	"log"
//	"strings"
//
//	"git.utapp.cn/das-go/internal/das-config-server/common"
//)
//
//// CalculationConstant 常量定义
//const (
//	MRID_TYPE_DIGITAL  = 0 // 数字量
//	MRID_TYPE_ANALOGUE = 1 // 模拟量
//)
//
//// ModelDataTypeEnum 数据类型枚举
//type ModelDataTypeEnum struct {
//	Code string
//}
//
//var (
//	ModelDataTypeInt = &ModelDataTypeEnum{Code: "int"}
//)
//
//// PointUtils 点工具类
//type PointUtils struct {
//	calculationService        service.CalculationService
//	calculationYcAlarmService service.CalculationYcAlarmService
//	calculationYxAlarmService service.CalculationYxAlarmService
//}
//
//// NewPointUtils 创建新的 PointUtils 实例
//func NewPointUtils(calcService service.CalculationService, ycAlarmService service.CalculationYcAlarmService, yxAlarmService service.CalculationYxAlarmService) *PointUtils {
//	return &PointUtils{
//		calculationService:        calcService,
//		calculationYcAlarmService: ycAlarmService,
//		calculationYxAlarmService: yxAlarmService,
//	}
//}
//
//// AddCalcPoint 添加计算点信息到系统中
//func (u *PointUtils) AddCalcPoint(equipmentMrid, equipmentName, stationMrid string, objectModelCalculate []*common.ModelXML) {
//	if len(objectModelCalculate) == 0 {
//		return
//	}
//
//	// 过滤并创建计算模板列表
//	var logicCalculationTemplateList []*common.LogicCalculationTemplate
//	for _, modelXML := range objectModelCalculate {
//		if u.isValidModelXML(modelXML) {
//			template := u.createCalculation(equipmentMrid, equipmentName, stationMrid, modelXML)
//			logicCalculationTemplateList = append(logicCalculationTemplateList, template)
//		}
//	}
//
//	// 提取各类计算对象
//	var calculationList []*tcalculation.TCalculation
//	var calculationYcAlarmList []*tcalculationycalarm.TCalculationYcAlarm
//	var calculationYxAlarmList []*tcalculationyxalarm.TCalculationYxAlarm
//
//	for _, template := range logicCalculationTemplateList {
//		if template.Calculation != nil {
//			calculationList = append(calculationList, template.Calculation)
//		}
//		if template.CalculationYcAlarm != nil {
//			calculationYcAlarmList = append(calculationYcAlarmList, template.CalculationYcAlarm)
//		}
//		if template.CalculationYxAlarm != nil {
//			calculationYxAlarmList = append(calculationYxAlarmList, template.CalculationYxAlarm)
//		}
//	}
//
//	// 移除 nil 元素
//	calculationYcAlarmList = removeNil(calculationYcAlarmList)
//	calculationYxAlarmList = removeNilYx(calculationYxAlarmList)
//
//	if len(calculationList) == 0 {
//		return
//	}
//
//	// 优化数据库查询 - 检查已存在的记录
//	mridSet := make(map[string]struct{})
//	for _, calc := range calculationList {
//		mridSet[calc.Mrid] = struct{}{}
//	}
//	// 将map转换为[]string
//	mridList := make([]string, 0, len(mridSet))
//	for mrid := range mridSet {
//		mridList = append(mridList, mrid)
//	}
//	// 查询数据库中已存在的记录
//	existingCalculations, _ := u.calculationService.GetByMrids(mridList)
//	mridSetFromDB := make(map[string]struct{})
//	for _, existing := range existingCalculations {
//		mridSetFromDB[existing.Mrid] = struct{}{}
//	}
//
//	// 移除已存在的记录
//	if len(mridSetFromDB) > 0 {
//		calculationList = filterCalculations(calculationList, mridSetFromDB)
//		calculationYcAlarmList = filterYcAlarms(calculationYcAlarmList, mridSetFromDB)
//		calculationYxAlarmList = filterYxAlarms(calculationYxAlarmList, mridSetFromDB)
//	}
//
//	// 保存或更新告警配置
//	if len(calculationYcAlarmList) > 0 {
//		_, _ = u.calculationYcAlarmService.SaveOrUpdateBatch(calculationYcAlarmList)
//	}
//	if len(calculationYxAlarmList) > 0 {
//		_, _ = u.calculationYxAlarmService.SaveOrUpdateBatch(calculationYxAlarmList)
//	}
//
//	// 保存计算点
//	if len(calculationList) > 0 {
//		_, _ = u.calculationService.SaveOrUpdateBatch(calculationList)
//		log.Printf("厂站:%s,设备:%s(%s),同步添加逻辑计算点成功,数量:%d", stationMrid, equipmentName, equipmentMrid, len(calculationList))
//	}
//}
//
//// isValidModelXML 验证 ModelXML 是否有效
//func (u *PointUtils) isValidModelXML(modelXML *common.ModelXML) bool {
//	return modelXML != nil && modelXML.Name != ""
//}
//
//// createCalculation 根据模型信息创建计算点对象
//func (u *PointUtils) createCalculation(equipmentMrid, equipmentName, stationMrid string, modelXML *common.ModelXML) *common.LogicCalculationTemplate {
//	template := &common.LogicCalculationTemplate{}
//
//	var logicCalculation *tcalculation.TCalculation
//	var calculationYcAlarm *tcalculationycalarm.TCalculationYcAlarm
//	var calculationYxAlarm *tcalculationyxalarm.TCalculationYxAlarm
//
//	if modelXML.LogicCalculationTemplate != nil {
//		logicCalculation = modelXML.LogicCalculationTemplate.Calculation
//		calculationYcAlarm = modelXML.LogicCalculationTemplate.CalculationYcAlarm
//		calculationYxAlarm = modelXML.LogicCalculationTemplate.CalculationYxAlarm
//	}
//
//	// 创建新的计算点
//	calculation := &tcalculation.TCalculation{}
//	if logicCalculation != nil {
//		// 复制属性
//		u.copyCalculationProperties(logicCalculation, calculation)
//	}
//
//	mrid := equipmentMrid + ":" + modelXML.Name
//	name := u.constructCalculationName(equipmentName, modelXML.Desc, modelXML.DataType)
//
//	calculation.Mrid = mrid
//	calculation.StationMrid = &stationMrid
//	calculation.EquipmentMrid = &equipmentMrid
//	calculation.Name = name
//
//	// 设置 MRID 类型
//	if modelXML.DataType == ModelDataTypeInt.Code {
//		calculation.MridType = MRID_TYPE_DIGITAL
//	} else {
//		calculation.MridType = MRID_TYPE_ANALOGUE
//	}
//
//	// 设置其他属性
//	calculation.Description = name
//	if calculation.EvalType == 0 {
//		calculation.EvalType = 0
//	}
//	if calculation.Expr == "" {
//		calculation.Expr = "1"
//	} else {
//		// 替换表达式中的 ## 为设备 MRID
//		calculation.Expr = strings.ReplaceAll(calculation.Expr, "##", equipmentMrid)
//	}
//	if calculation.Period == 0 {
//		calculation.Period = 15
//	}
//	if calculation.EnableFlag == 0 {
//		calculation.EnableFlag = 0
//	}
//	if calculation.Type == 0 {
//		calculation.Type = 0
//	}
//
//	template.Calculation = calculation
//
//	// 设置遥测告警
//	if calculationYcAlarm != nil {
//		calculationYcAlarm.Mrid = mrid
//		template.CalculationYcAlarm = calculationYcAlarm
//	}
//
//	// 设置遥信告警
//	if calculationYxAlarm != nil {
//		calculationYxAlarm.Mrid = mrid
//		template.CalculationYxAlarm = calculationYxAlarm
//	}
//
//	return template
//}
//
//// copyCalculationProperties 复制计算点属性
//func (u *PointUtils) copyCalculationProperties(src, dest *tcalculation.TCalculation) {
//	// 根据实际情况复制字段
//	dest.EvalType = src.EvalType
//	dest.Expr = src.Expr
//	dest.Period = src.Period
//	dest.EnableFlag = src.EnableFlag
//	dest.Type = src.Type
//	// ... 其他需要复制的字段
//}
//
//// constructCalculationName 构造计算点名称
//func (u *PointUtils) constructCalculationName(equipmentName, desc, dataType string) string {
//	typeSuffix := "_模拟量"
//	if dataType == ModelDataTypeInt.Code {
//		typeSuffix = "_数字量"
//	}
//	return equipmentName + "_" + desc + typeSuffix
//}
//
//// ==================== 辅助函数 ====================
//
//// removeNil 移除切片中的 nil 元素（遥测告警）
//func removeNil(list []*tcalculationycalarm.TCalculationYcAlarm) []*tcalculationycalarm.TCalculationYcAlarm {
//	result := make([]*tcalculationycalarm.TCalculationYcAlarm, 0, len(list))
//	for _, item := range list {
//		if item != nil {
//			result = append(result, item)
//		}
//	}
//	return result
//}
//
//// removeNilYx 移除切片中的 nil 元素（遥信告警）
//func removeNilYx(list []*tcalculationyxalarm.TCalculationYxAlarm) []*tcalculationyxalarm.TCalculationYxAlarm {
//	result := make([]*tcalculationyxalarm.TCalculationYxAlarm, 0, len(list))
//	for _, item := range list {
//		if item != nil {
//			result = append(result, item)
//		}
//	}
//	return result
//}
//
//// filterCalculations 过滤已存在的计算点
//func filterCalculations(list []*tcalculation.TCalculation, existing map[string]struct{}) []*tcalculation.TCalculation {
//	result := make([]*tcalculation.TCalculation, 0, len(list))
//	for _, item := range list {
//		if _, exists := existing[item.Mrid]; !exists {
//			result = append(result, item)
//		}
//	}
//	return result
//}
//
//// filterYcAlarms 过滤已存在的遥测告警
//func filterYcAlarms(list []*tcalculationycalarm.TCalculationYcAlarm, existing map[string]struct{}) []*tcalculationycalarm.TCalculationYcAlarm {
//	result := make([]*tcalculationycalarm.TCalculationYcAlarm, 0, len(list))
//	for _, item := range list {
//		if _, exists := existing[item.Mrid]; !exists {
//			result = append(result, item)
//		}
//	}
//	return result
//}
//
//// filterYxAlarms 过滤已存在的遥信告警
//func filterYxAlarms(list []*tcalculationyxalarm.TCalculationYxAlarm, existing map[string]struct{}) []*tcalculationyxalarm.TCalculationYxAlarm {
//	result := make([]*tcalculationyxalarm.TCalculationYxAlarm, 0, len(list))
//	for _, item := range list {
//		if _, exists := existing[item.Mrid]; !exists {
//			result = append(result, item)
//		}
//	}
//	return result
//}
