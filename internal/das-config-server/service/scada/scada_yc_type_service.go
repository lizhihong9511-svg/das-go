package scada

import (
	"errors"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayctype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"strconv"
)

type scadaYcTypeService struct {
	repo                   store.ScadaYcTypeRepository
	scadaYcGlossaryService ScadaYcGlossaryService
}

func NewScadaYcTypeService(repo store.ScadaYcTypeRepository, scadaYcGlossaryService ScadaYcGlossaryService) *scadaYcTypeService {
	return &scadaYcTypeService{
		repo:                   repo,
		scadaYcGlossaryService: scadaYcGlossaryService,
	}
}

type ScadaYcTypeService interface {
	Add(context *gin.Context, t *tscadayctype.TScadaYcType) (bool, error)
	AddTypeAndGlossary(context *gin.Context, dto *scada_api.ScadaYcTypeDTO) (bool, error)
	Update(context *gin.Context, t *tscadayctype.TScadaYcType) (bool, error)
	UpdateTypeAndGlossary(context *gin.Context, s *scada_api.ScadaYcTypeDTO) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	SearchGlossary(context *gin.Context, idInt int64) ([]*tscadaycglossary.TScadaYcGlossary, error)
	List(context *gin.Context, keyword string) ([]*tscadayctype.TScadaYcType, error)
	Page(context *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayctype.TScadaYcType, int, error)
	SearchGlossaryList(context *gin.Context, ids []int64) ([]*tscadaycglossary.TScadaYcGlossary, error)
	ImportAndUpdate(context *gin.Context, list []*tscadayctype.TScadaYcType) (bool, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
}

func (s *scadaYcTypeService) Add(context *gin.Context, t *tscadayctype.TScadaYcType) (bool, error) {
	return s.repo.Add(context, t)
}

func (s *scadaYcTypeService) AddTypeAndGlossary(context *gin.Context, dto *scada_api.ScadaYcTypeDTO) (bool, error) {
	// 校验传输数据是否为空
	if dto == nil {
		return false, errors.New("新增遥测类型和术语失败！原因：传输数据为空!请检查!")
	}
	// 校验ID：新增时禁止传入ID
	if dto.ID != nil && *dto.ID != 0 {
		return false, errors.New("新增遥信类型和术语失败！原因：禁止传入唯一标识!请检查!")
	}
	// 查询数据库中最大的id并加一
	oneMax, err := s.repo.GetMaxId(context)
	if err != nil {
		return false, fmt.Errorf("查询最大ID失败: %w", err)
	}
	var newId int64
	if oneMax.ID >= 10001 {
		newId = oneMax.ID + 1
	} else {
		newId = 10001
	}
	// 校验类型名称
	if dto.Name == "" {
		return false, errors.New("新增遥测类型和术语失败！原因：类型名称为空!请检查!")
	}
	// 校验类型说明
	if dto.Description == "" {
		return false, errors.New("新增遥测类型和术语失败！原因：类型说明为空!请检查!")
	}
	// 构建实体对象
	scadaYcType := &tscadayctype.TScadaYcType{
		ID:          newId,
		Name:        dto.Name,
		Description: dto.Description,
	}
	// 保存遥测类型
	saveRes, err := s.repo.Add(context, scadaYcType)
	if err != nil {
		return false, errors.New("新增遥测类型和术语失败！原因：遥测类型保存到数据库失败!")
	}
	// 处理遥测术语表
	if dto.GlossarySwitch {
		// 根据名称查询刚保存的类型
		if !saveRes {
			return false, errors.New("新增遥测类型和术语失败！原因：遥测类型保存到数据库失败!")
		}
		// 生成遥测术语列表
		scadaYcGlossaryList := s.generateScadaYcGlossaryList(newId, dto)
		_, err = s.scadaYcGlossaryService.CheckAndInsertGlossary(context, scadaYcGlossaryList)
		if err != nil {
			return false, errors.New("新增遥测类型和术语失败！原因：遥测术语保存到数据库失败!")
		}
	}
	return true, nil
}

// generateScadaYcGlossaryList 生成遥测术语列表
func (s *scadaYcTypeService) generateScadaYcGlossaryList(typeId int64, dto *scada_api.ScadaYcTypeDTO) []*tscadaycglossary.TScadaYcGlossary {
	var scadaYcGlossaryList []*tscadaycglossary.TScadaYcGlossary

	if dto.Over1High != "" {
		scadaYcGlossaryList = append(scadaYcGlossaryList, s.createScadaYcGlossary(typeId, 1, dto.Over1High))
	}
	if dto.Over1Low != "" {
		scadaYcGlossaryList = append(scadaYcGlossaryList, s.createScadaYcGlossary(typeId, 2, dto.Over1Low))
	}
	if dto.Over2High != "" {
		scadaYcGlossaryList = append(scadaYcGlossaryList, s.createScadaYcGlossary(typeId, 3, dto.Over2High))
	}
	if dto.Over2Low != "" {
		scadaYcGlossaryList = append(scadaYcGlossaryList, s.createScadaYcGlossary(typeId, 4, dto.Over2Low))
	}
	if dto.Over3High != "" {
		scadaYcGlossaryList = append(scadaYcGlossaryList, s.createScadaYcGlossary(typeId, 5, dto.Over3High))
	}
	if dto.Over3Low != "" {
		scadaYcGlossaryList = append(scadaYcGlossaryList, s.createScadaYcGlossary(typeId, 6, dto.Over3Low))
	}
	if dto.OverHighInReason != "" {
		scadaYcGlossaryList = append(scadaYcGlossaryList, s.createScadaYcGlossary(typeId, 7, dto.OverHighInReason))
	}
	if dto.OverLowInReason != "" {
		scadaYcGlossaryList = append(scadaYcGlossaryList, s.createScadaYcGlossary(typeId, 8, dto.OverLowInReason))
	}
	if dto.OverRateOfChange != "" {
		scadaYcGlossaryList = append(scadaYcGlossaryList, s.createScadaYcGlossary(typeId, 9, dto.OverRateOfChange))
	}

	return scadaYcGlossaryList
}

// createScadaYcGlossary 创建遥测术语对象
func (s *scadaYcTypeService) createScadaYcGlossary(typeId int64, almType int, term string) *tscadaycglossary.TScadaYcGlossary {
	return &tscadaycglossary.TScadaYcGlossary{
		Type:    typeId,
		Almtype: int64(almType),
		Term:    term,
	}
}

func (s *scadaYcTypeService) Update(context *gin.Context, t *tscadayctype.TScadaYcType) (bool, error) {
	return s.repo.Update(context, t)
}

func (s *scadaYcTypeService) UpdateTypeAndGlossary(context *gin.Context, dto *scada_api.ScadaYcTypeDTO) (bool, error) {
	// 校验传输数据是否为空
	if dto == nil {
		return false, errors.New("修改遥测类型和术语失败！原因：传输数据为空!请检查!")
	}

	// 校验ID
	if dto.ID == nil || *dto.ID == 0 {
		return false, errors.New("修改遥测类型和术语失败！原因：唯一标识为空!请检查!")
	}

	// 更新遥测类型
	var scadaYcType = &tscadayctype.TScadaYcType{
		ID:          *dto.ID,
		Name:        dto.Name,
		Description: dto.Description,
	}
	_, err := s.repo.Update(context, scadaYcType)
	if err != nil {
		return false, errors.New("修改遥测类型和术语失败！原因：遥测类型更新到数据库失败!")
	}
	// 查询该类型下的所有术语
	typeId := *dto.ID
	scadaYcGlossaryList, err := s.scadaYcGlossaryService.ListByType(context, typeId)
	if err != nil {
		return false, fmt.Errorf("查询遥测术语失败: %w", err)
	}

	// 更新术语值
	for _, glossary := range scadaYcGlossaryList {
		switch glossary.Almtype {
		case 1:
			glossary.Term = dto.Over1High
		case 2:
			glossary.Term = dto.Over1Low
		case 3:
			glossary.Term = dto.Over2High
		case 4:
			glossary.Term = dto.Over2Low
		case 5:
			glossary.Term = dto.Over3High
		case 6:
			glossary.Term = dto.Over3Low
		case 7:
			glossary.Term = dto.OverHighInReason
		case 8:
			glossary.Term = dto.OverLowInReason
		case 9:
			glossary.Term = dto.OverRateOfChange
		default:
			log.Error("遥测类型术语表中出现非法告警类型", log.Int("almtype", int(glossary.Almtype)))
		}
	}

	// 处理遥测术语表
	if dto.GlossarySwitch {
		if len(scadaYcGlossaryList) == 0 {
			// 新增术语
			newGlossaryList := s.generateScadaYcGlossaryList(typeId, dto)
			if _, err := s.scadaYcGlossaryService.CheckAndInsertGlossary(context, newGlossaryList); err != nil {
				return false, errors.New("修改遥测类型和术语失败！原因：遥测术语保存到数据库失败! 请检查!")
			}
		} else {
			// 更新术语
			if _, err := s.scadaYcGlossaryService.BatchUpdate(context, scadaYcGlossaryList); err != nil {
				return false, errors.New("修改遥测类型和术语失败！原因：遥测术语更新到数据库失败! 请检查!")
			}
		}
	} else {
		// 删除术语
		if len(scadaYcGlossaryList) > 0 {
			if _, err := s.scadaYcGlossaryService.DeleteByType(context, typeId); err != nil {
				return false, errors.New("修改遥测类型和术语失败！原因：遥测术语清空失败! 请检查!")
			}
		}
	}
	return true, nil
}

func (s *scadaYcTypeService) Delete(context *gin.Context, id string) (bool, error) {
	var typeId int64
	typeId, _ = strconv.ParseInt(id, 10, 64)
	if typeId < 10000 {
		return false, errors.New("唯一编号(id)必须大于1万")
	}
	_, err := s.scadaYcGlossaryService.DeleteByType(context, typeId)
	if err != nil {
		return false, errors.New("删除遥测类型和术语失败！原因：遥测术语清空失败! 请检查!")
	}
	_, err = s.repo.Delete(context, typeId)
	if err != nil {
		return false, errors.New("删除遥测类型和术语失败！原因：遥测类型删除失败! 请检查!")
	}
	return true, nil
}

func (s *scadaYcTypeService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	var typeIds []int64
	for _, id := range list {
		typeId, _ := strconv.ParseInt(id, 10, 64)
		if typeId < 10000 {
			return false, errors.New("唯一编号(id)必须大于1万")
		}
		typeIds = append(typeIds, typeId)
	}
	if _, err := s.scadaYcGlossaryService.DeleteByTypeBatch(context, typeIds); err != nil {
		return false, errors.New("删除遥测类型和术语失败！原因：遥测术语清空失败! 请检查!")
	}
	if _, err := s.repo.BatchDelete(context, typeIds); err != nil {
		return false, errors.New("删除遥测类型和术语失败！原因：遥测类型删除失败! 请检查!")
	}
	return true, nil
}

func (s *scadaYcTypeService) SearchGlossary(context *gin.Context, idInt int64) ([]*tscadaycglossary.TScadaYcGlossary, error) {
	return s.scadaYcGlossaryService.ListByType(context, idInt)
}

func (s *scadaYcTypeService) List(context *gin.Context, keyword string) ([]*tscadayctype.TScadaYcType, error) {
	return s.repo.List(context, keyword)
}

func (s *scadaYcTypeService) Page(context *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayctype.TScadaYcType, int, error) {
	return s.repo.Page(context, dto)
}

func (s *scadaYcTypeService) SearchGlossaryList(context *gin.Context, ids []int64) ([]*tscadaycglossary.TScadaYcGlossary, error) {
	return s.scadaYcGlossaryService.ListByTypeBatch(context, ids)
}

func (s *scadaYcTypeService) ImportAndUpdate(context *gin.Context, list []*tscadayctype.TScadaYcType) (bool, error) {
	return s.repo.ImportAndUpdate(context, list)
}

func (s *scadaYcTypeService) ImportAndUpdateGlossary(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error) {
	return s.scadaYcGlossaryService.ImportAndUpdateGlossary(context, list)
}
