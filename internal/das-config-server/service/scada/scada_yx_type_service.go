package scada

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxtype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type scadaYxTypeService struct {
	repo                   store.ScadaYxTypeRepository
	scadaYxGlossaryService ScadaYxGlossaryService
}

func NewScadaYxTypeService(repo store.ScadaYxTypeRepository, scadaYxGlossaryService ScadaYxGlossaryService) *scadaYxTypeService {
	return &scadaYxTypeService{
		repo:                   repo,
		scadaYxGlossaryService: scadaYxGlossaryService,
	}
}

type ScadaYxTypeService interface {
	Add(context *gin.Context, t *tscadayxtype.TScadaYxType) (bool, error)
	AddTypeAndGlossary(context *gin.Context, s *scada_api.ScadaYxTypeDto) (bool, error)
	Update(context *gin.Context, t *tscadayxtype.TScadaYxType) (bool, error)
	UpdateTypeAndGlossary(context *gin.Context, s *scada_api.ScadaYxTypeDto) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	SearchGlossary(context *gin.Context, idInt int64) ([]*tscadayxglossary.TScadaYxGlossary, error)
	List(context *gin.Context, keyword string) ([]*tscadayxtype.TScadaYxType, error)
	Page(context *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayxtype.TScadaYxType, int, error)
	SearchGlossaryList(context *gin.Context, ids []int64) ([]*tscadayxglossary.TScadaYxGlossary, interface{})
	ImportAndUpdate(context *gin.Context, list []*tscadayxtype.TScadaYxType) (bool, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error)
}

func (s *scadaYxTypeService) Add(context *gin.Context, t *tscadayxtype.TScadaYxType) (bool, error) {
	maxId, _ := s.repo.MaxId(context)
	var newId int64
	if maxId.ID >= 10001 {
		newId = maxId.ID + 1
	} else {
		newId = 10001
	}
	t.ID = newId
	return s.repo.Add(context, t)
}
func (s *scadaYxTypeService) AddTypeAndGlossary(context *gin.Context, sDto *scada_api.ScadaYxTypeDto) (bool, error) {
	// 校验传输数据是否为空
	if sDto == nil {
		return false, errors.New("新增遥信类型和术语失败！原因：传输数据为空!请检查!")
	}
	// 校验ID：新增时禁止传入ID
	if sDto.ID != nil && *sDto.ID != 0 {
		return false, errors.New("新增遥信类型和术语失败！原因：禁止传入唯一标识!请检查!")
	}
	// 查询数据库中最大的id并加一
	oneMax, err := s.repo.MaxId(context)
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
	if sDto.Name == "" {
		return false, errors.New("新增遥信类型和术语失败！原因：类型名称为空!请检查!")
	}
	// 校验类型说明
	if sDto.Description == "" {
		return false, errors.New("新增遥信类型和术语失败！原因：类型说明为空!请检查!")
	}
	scadaYxType := &tscadayxtype.TScadaYxType{
		ID:          newId,
		Name:        sDto.Name,
		Description: sDto.Description,
	}
	// 保存遥信类型
	_, err = s.repo.Add(context, scadaYxType)
	if err != nil {
		return false, errors.New("新增遥信类型和术语失败！原因：遥信类型保存到数据库失败!")
	}
	// 处理遥信术语表
	if sDto.GlossarySwitch {
		// 生成遥信术语列表
		scadaYxGlossaryList := s.generateScadaYxGlossaryList(newId, sDto)
		// 检查和插入术语
		success, err := s.scadaYxGlossaryService.CheckAndInsertGlossary(context, scadaYxGlossaryList)
		if err != nil || !success {
			return false, errors.New("新增遥信类型和术语失败！原因：遥信术语保存到数据库失败!")
		}
	}
	return true, nil
}

func (s *scadaYxTypeService) generateScadaYxGlossaryList(id int64, sDto *scada_api.ScadaYxTypeDto) []*tscadayxglossary.TScadaYxGlossary {
	var scadaYxGlossaryList []*tscadayxglossary.TScadaYxGlossary
	alarmGlossaryDtoList := sDto.AlarmGlossaryDtoList
	for _, alarmGlossaryDto := range alarmGlossaryDtoList {
		scadaYxGlossary := &tscadayxglossary.TScadaYxGlossary{
			Type:  int32(id),
			Value: int32(alarmGlossaryDto.Value),
			Term:  alarmGlossaryDto.Term,
		}
		scadaYxGlossaryList = append(scadaYxGlossaryList, scadaYxGlossary)
	}
	return scadaYxGlossaryList
}

func (s *scadaYxTypeService) Update(context *gin.Context, t *tscadayxtype.TScadaYxType) (bool, error) {
	return s.repo.Update(context, t)
}

func (s *scadaYxTypeService) UpdateTypeAndGlossary(context *gin.Context, sDto *scada_api.ScadaYxTypeDto) (bool, error) {
	// 校验传输数据是否为空
	if sDto == nil {
		return false, errors.New("修改遥信类型和术语失败！原因：传输数据为空!请检查!")
	}
	// 校验ID：修改时必须传入ID
	if sDto.ID == nil || *sDto.ID == 0 {
		return false, errors.New("修改遥信类型和术语失败！原因：唯一标识为空!请检查!")
	}

	typeId := *sDto.ID

	// 构建更新对象，只更新非空字段
	updateData := &tscadayxtype.TScadaYxType{
		ID: typeId,
	}
	hasUpdate := false

	if sDto.Name != "" {
		updateData.Name = sDto.Name
		hasUpdate = true
	}
	if sDto.Description != "" {
		updateData.Description = sDto.Description
		hasUpdate = true
	}

	// 如果有字段需要更新，则执行更新
	if hasUpdate {
		_, err := s.repo.Update(context, updateData)
		if err != nil {
			return false, errors.New("修改遥信类型和术语失败！原因：传输字段出错!请检查!")
		}
	}

	// 清空该类型下的所有旧术语
	_, err := s.scadaYxGlossaryService.DeleteByType(context, int32(typeId))
	if err != nil {
		return false, errors.New("修改遥信类型和术语失败！原因：遥信术语清空失败! 请检查!")
	}

	// 处理遥信术语表修改
	if sDto.GlossarySwitch {
		// 检查是否有重复的点值
		valueMap := make(map[int32]bool)
		for _, glossaryDto := range sDto.AlarmGlossaryDtoList {
			value := int32(glossaryDto.Value)
			if valueMap[value] {
				return false, errors.New("修改遥信类型和术语失败！原因：遥信术语中出现了重复的点值! 请检查!")
			}
			valueMap[value] = true
		}

		// 生成并保存新的术语列表
		scadaYxGlossaryList := s.generateScadaYxGlossaryList(typeId, sDto)
		success, err := s.scadaYxGlossaryService.CheckAndInsertGlossary(context, scadaYxGlossaryList)
		if err != nil || !success {
			return false, errors.New("修改遥信类型和术语失败！原因：遥信术语保存到数据库失败! 请检查!")
		}
	}

	return true, nil
}

func (s *scadaYxTypeService) Delete(context *gin.Context, id string) (bool, error) {
	var typeId int64
	typeId, _ = strconv.ParseInt(id, 10, 64)
	if typeId < 10000 {
		return false, errors.New("唯一编号(id)必须大于1万")
	}
	_, err := s.scadaYxGlossaryService.DeleteByType(context, int32(typeId))
	if err != nil {
		return false, errors.New("删除遥测类型和术语失败！原因：遥测术语清空失败! 请检查!")
	}
	_, err = s.repo.Delete(context, typeId)
	if err != nil {
		return false, errors.New("删除遥测类型和术语失败！原因：遥测类型删除失败! 请检查!")
	}
	return true, nil
}

func (s *scadaYxTypeService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	var typeIds []int64
	for _, id := range list {
		typeId, _ := strconv.ParseInt(id, 10, 64)
		if typeId < 10000 {
			return false, errors.New("唯一编号(id)必须大于1万")
		}
		typeIds = append(typeIds, typeId)
	}
	if _, err := s.scadaYxGlossaryService.DeleteByTypeBatch(context, typeIds); err != nil {
		return false, errors.New("删除遥信类型和术语失败！原因：遥信术语清空失败! 请检查!")
	}
	if _, err := s.repo.BatchDelete(context, typeIds); err != nil {
		return false, errors.New("删除遥信类型和术语失败！原因：遥信类型删除失败! 请检查!")
	}
	return true, nil
}

func (s *scadaYxTypeService) SearchGlossary(context *gin.Context, idInt int64) ([]*tscadayxglossary.TScadaYxGlossary, error) {
	return s.scadaYxGlossaryService.ListByType(context, idInt)
}

func (s *scadaYxTypeService) List(context *gin.Context, keyword string) ([]*tscadayxtype.TScadaYxType, error) {
	return s.repo.List(context, keyword)
}

func (s *scadaYxTypeService) Page(context *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayxtype.TScadaYxType, int, error) {
	return s.repo.Page(context, dto)
}

func (s *scadaYxTypeService) SearchGlossaryList(context *gin.Context, ids []int64) ([]*tscadayxglossary.TScadaYxGlossary, interface{}) {
	return s.scadaYxGlossaryService.ListByTypeBatch(context, ids)
}

func (s *scadaYxTypeService) ImportAndUpdate(context *gin.Context, list []*tscadayxtype.TScadaYxType) (bool, error) {
	return s.repo.ImportAndUpdate(context, list)
}

func (s *scadaYxTypeService) ImportAndUpdateGlossary(context *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error) {
	return s.scadaYxGlossaryService.ImportAndUpdateGlossary(context, list)
}
