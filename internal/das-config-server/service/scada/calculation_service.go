package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strings"
)

type calculationService struct {
	repo store.CalculationRepository
	srv  srv_interface.Service
}

func NewCalculationService(srv srv_interface.Service) srv_interface.CalculationService {
	return &calculationService{
		repo: srv.Store().CalculationRepository(),
		srv:  srv,
	}
}

func (s *calculationService) GetByMrids(set []string) ([]*tcalculation.TCalculation, error) {
	return s.repo.GetByMrids(set)
}

func (s *calculationService) SaveOrUpdateBatch(list []*tcalculation.TCalculation) (bool, error) {
	return s.repo.SaveOrUpdateBatch(list)
}

func (s *calculationService) SelectDigitalPage(context *gin.Context, dto scada_api.CalculationPageDTO) ([]*scada_api.CalculationPageVO, int, error) {
	var equipmentMridList []string
	if dto.EquipmentMrids != "" {
		equipmentMridList = strings.Split(dto.EquipmentMrids, ",")
		dto.EquipmentMridList = equipmentMridList
	}
	return s.repo.SelectDigitalPage(context, dto)
}

func (s *calculationService) GetOneById(context *gin.Context, mrid string) (*tcalculation.TCalculation, error) {
	return s.repo.GetOneById(context, mrid)
}

func (s *calculationService) Check(context *gin.Context, dto scada_api.CheckExpressionDTO) (bool, error) {
	var check bool
	expression := dto.Expression

	// 检查表达式中是否包含if或else关键字
	if strings.Contains(strings.ToLower(expression), "if") || strings.Contains(strings.ToLower(expression), "else") {
		// 检查if-else表达式
		check = utils.CheckIfExpression(expression)
	} else {
		// 处理普通表达式
		// 提取方括号中的参数
		paramList := utils.GetParamListFromExpressionBySquareBrackets(expression, true)
		if len(paramList) > 0 {
			// 替换表达式中的参数为数值，以便进行语法检查
			for _, param := range paramList {
				expression = strings.Replace(expression, param, "1.0", -1)
			}
		}

		// 验证表达式中的括号是否匹配
		if utils.CheckBrackets(expression) {
			// 这里我们可以尝试简单计算表达式来验证，但目前只检查语法
			check = true
		} else {
			check = false
		}
	}
	return check, nil
}

func (s *calculationService) Add(context *gin.Context, calculation tcalculation.TCalculation) (bool, error) {
	res, err := s.repo.Add(context, calculation)
	if err != nil {
		return false, err
	}
	if res {
		_, _ = s.srv.Store().SysTableRepository().Publish("t_calculation")
		return res, nil
	}
	return res, nil
}

func (s *calculationService) Update(context *gin.Context, calculation tcalculation.TCalculation) (bool, error) {
	res, err := s.repo.GetOneById(context, calculation.Mrid)
	if err != nil {
		return false, err
	}
	if res == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "新的配置，mrid不存在，请先新增！")
	}
	if res.MridType != calculation.MridType {
		if res.MridType == 1 {
			s.srv.CalculationYxAlarmService().RemoveById(context, calculation.Mrid)
		} else {
			s.srv.CalculationYcAlarmService().RemoveById(context, calculation.Mrid)
		}
	}
	updateRes, err := s.repo.Update(context, calculation)
	if err != nil {
		return false, err
	}
	if updateRes {
		_, _ = s.srv.Store().SysTableRepository().Publish("t_calculation")
		return updateRes, nil
	}
	return updateRes, nil
}
func (s *calculationService) Delete(context *gin.Context, mrid string) (bool, error) {
	res, err := s.repo.Delete(context, mrid)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.CalculationYxAlarmService().RemoveById(context, mrid)
		s.srv.CalculationYcAlarmService().RemoveById(context, mrid)
		_, _ = s.srv.Store().SysTableRepository().Publish("t_calculation")
		return res, nil
	}
	return res, nil
}
func (s *calculationService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
	if mrids == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "mrids不能为空")
	}
	var mridList []string
	mridList = strings.Split(mrids, ",")
	res, err := s.repo.BatchDelete(context, mridList)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.CalculationYxAlarmService().RemoveBatchByIds(context, mridList)
		s.srv.CalculationYcAlarmService().RemoveBatchByIds(context, mridList)
		_, _ = s.srv.Store().SysTableRepository().Publish("t_calculation")
		return res, nil
	}
	return res, nil
}
func (s *calculationService) Page(context *gin.Context, dto scada_api.CalculationPageQueryDTO) ([]*scada_api.CalculationPageVO, int, error) {
	var equipmentMridList []string
	var evalTypes []int32
	if dto.EquipmentMrids != "" {
		equipmentMridList = strings.Split(dto.EquipmentMrids, ",")
		dto.EquipmentMridList = equipmentMridList
	}
	if dto.EvalType != nil {
		if *dto.EvalType == 0 {
			evalTypes = append(evalTypes, 3, 4)
		}
		evalTypes = append(evalTypes, *dto.EvalType)
	}
	dto.EvalTypes = evalTypes
	return s.repo.Page(context, dto)
}
func (s *calculationService) SelectPointPage(context *gin.Context, dto scada_api.CalculationPageDTO) ([]*scada_api.CalculationPageVO, int, error) {
	var equipmentMridList []string
	if dto.EquipmentMrid != "" {
		equipmentMridList = append(equipmentMridList, dto.EquipmentMrid)
	} else {
		if dto.EquipmentMrids != "" {
			equipmentMridList = strings.Split(dto.EquipmentMrids, ",")
			dto.EquipmentMridList = equipmentMridList
		}
	}
	queryDto := scada_api.CalculationPageQueryDTO{
		EquipmentMridList: dto.EquipmentMridList,
		Page:              dto.Page,
		Rows:              dto.Rows,
		StationMrid:       dto.StationMrid,
		Keyword:           dto.Keyword,
	}
	return s.repo.Page(context, queryDto)
}
func (s *calculationService) GetExprDesc(context *gin.Context, processedExpr string) (string, error) {
	if processedExpr == "" {
		return processedExpr, nil
	}
	varList := utils.SplitLogicalExpr(processedExpr)
	var yxMridList []string
	var ycMridList []string
	var logicalMridList []string
	var ddMridList []string
	for _, varItem := range varList {
		if varItem == "" {
			continue
		}
		varArr := strings.Split(varItem, ":")
		if len(varArr) == 2 {
			if varArr[0] == "t_dt_yx" {
				yxMridList = append(yxMridList, varArr[1])
			} else if varArr[0] == "t_dt_yc" {
				ycMridList = append(ycMridList, varArr[1])
			} else if varArr[0] == "t_dt_calc" {
				logicalMridList = append(logicalMridList, varArr[1])
			} else if varArr[0] == "t_dt_dd" {
				ddMridList = append(ddMridList, varArr[1])
			}
		}
	}
	// 替换遥信点描述
	if len(yxMridList) > 0 {
		yxList, _ := s.srv.ScadaYxService().ListByIds(context, yxMridList)
		for _, yx := range yxList {
			if yx != nil && yx.Description != "" {
				processedExpr = strings.ReplaceAll(processedExpr, "t_dt_yx:"+yx.Mrid, yx.Description)
			}
		}
	}

	// 替换遥测点描述
	if len(ycMridList) > 0 {
		ycList, _ := s.srv.ScadaYcService().ListByIds(context, ycMridList)
		for _, yc := range ycList {
			if yc != nil && yc.Description != "" {
				processedExpr = strings.ReplaceAll(processedExpr, "t_dt_yc:"+yc.Mrid, yc.Description)
			}
		}
	}

	// 替换逻辑计算点描述
	if len(logicalMridList) > 0 {
		calcList, _ := s.GetByMrids(logicalMridList)
		for _, calc := range calcList {
			if calc != nil && calc.Description != "" {
				processedExpr = strings.ReplaceAll(processedExpr, "t_dt_calc:"+calc.Mrid, calc.Description)
			}
		}
	}

	// 替换定值描述
	if len(ddMridList) > 0 {
		ddList, _ := s.srv.ScadaDdService().ListByIds(context, ddMridList)
		for _, dd := range ddList {
			if dd != nil && dd.Description != "" {
				processedExpr = strings.ReplaceAll(processedExpr, "t_dt_dd:"+dd.Mrid, dd.Description)
			}
		}
	}

	return processedExpr, nil
}
func (s *calculationService) FindByMrid(context *gin.Context, mrid string) (*scada_api.CalculationPageVO, error) {
	return s.repo.FindByMrid(context, mrid)
}
