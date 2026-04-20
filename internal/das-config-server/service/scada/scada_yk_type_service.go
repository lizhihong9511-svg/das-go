package scada

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaykglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayktype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type scadaYkTypeService struct {
	repo                   store.ScadaYkTypeRepository
	scadaYkGlossaryService ScadaYkGlossaryService
}

func NewScadaYkTypeService(repo store.ScadaYkTypeRepository, scadaYkGlossaryService ScadaYkGlossaryService) *scadaYkTypeService {
	return &scadaYkTypeService{
		repo:                   repo,
		scadaYkGlossaryService: scadaYkGlossaryService,
	}
}

type ScadaYkTypeService interface {
	Add(context *gin.Context, t *tscadayktype.TScadaYkType) (bool, error)
	AddTypeAndGlossary(context *gin.Context, s *scada_api.ScadaYkTypeDto) (bool, error)
	Update(context *gin.Context, t *tscadayktype.TScadaYkType) (bool, error)
	UpdateAndGlossary(context *gin.Context, s *scada_api.ScadaYkTypeDto) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	SearchGlossary(context *gin.Context, idInt int64) ([]*tscadaykglossary.TScadaYkGlossary, error)
	List(context *gin.Context, keyword string) ([]*tscadayktype.TScadaYkType, error)
	Page(context *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayktype.TScadaYkType, int, error)
	SearchGlossaryList(context *gin.Context, ids []int64) ([]*tscadaykglossary.TScadaYkGlossary, error)
	ImportAndUpdate(context *gin.Context, list []*tscadayktype.TScadaYkType) (bool, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
}

func (s *scadaYkTypeService) Add(context *gin.Context, t *tscadayktype.TScadaYkType) (bool, error) {
	maxId, _ := s.repo.MaxId(context)
	var newId int32
	if maxId.ID >= 10001 {
		newId = maxId.ID + 1
	} else {
		newId = 10001
	}
	t.ID = newId
	return s.repo.Add(context, t)
}

func (s *scadaYkTypeService) AddTypeAndGlossary(context *gin.Context, dto *scada_api.ScadaYkTypeDto) (bool, error) {
	// 校验传输数据是否为空
	if dto == nil {
		return false, errors.New("新增遥控类型和术语失败！原因：传输数据为空!请检查!")
	}
	// 校验ID：新增时禁止传入ID
	if dto.ID != nil && *dto.ID != 0 {
		return false, errors.New("新增遥控类型和术语失败！原因：禁止传入唯一标识!请检查!")
	}
	// 查询数据库中最大的id并加一
	oneMax, err := s.repo.MaxId(context)
	if err != nil {
		return false, fmt.Errorf("查询最大ID失败: %w", err)
	}
	var newId int32
	if oneMax != nil && oneMax.ID >= 10001 {
		newId = oneMax.ID + 1
	} else {
		newId = 10001
	}
	// 校验类型名称
	if dto.Name == "" {
		return false, errors.New("新增遥控类型和术语失败！原因：类型名称为空!请检查!")
	}
	name := dto.Name
	// 校验类型说明
	if dto.Description == "" {
		return false, errors.New("新增遥控类型和术语失败！原因：类型说明为空!请检查!")
	}
	description := dto.Description

	scadaYkType := &tscadayktype.TScadaYkType{
		ID:          newId,
		Name:        name,
		Description: description,
	}
	// 保存遥控类型
	_, err = s.repo.Add(context, scadaYkType)
	if err != nil {
		return false, errors.New("新增遥控类型和术语失败！原因：遥控类型保存到数据库失败!")
	}

	// 处理遥控术语表
	if dto.GlossarySwitch {
		// 根据类型名称查询刚保存的记录
		// 生成遥控术语列表
		scadaYkGlossaryList := s.generateScadaYkGlossaryList(newId, dto)

		// 检查和插入术语
		success, err := s.scadaYkGlossaryService.CheckAndInsertGlossary(context, scadaYkGlossaryList)
		if err != nil || !success {
			return false, errors.New("新增遥控类型和术语失败！原因：遥控术语保存到数据库失败!")
		}
	}

	return true, nil
}

func (s *scadaYkTypeService) generateScadaYkGlossaryList(id int32, dto *scada_api.ScadaYkTypeDto) []*tscadaykglossary.TScadaYkGlossary {
	var scadaYkGlossaryList []*tscadaykglossary.TScadaYkGlossary

	// 点值0的术语
	if dto.PointValue0 != "" {
		scadaYkGlossary0 := &tscadaykglossary.TScadaYkGlossary{
			Type:  id,
			Value: 0,
			Term:  dto.PointValue0,
		}
		scadaYkGlossaryList = append(scadaYkGlossaryList, scadaYkGlossary0)
	}

	// 点值1的术语
	if dto.PointValue1 != "" {
		scadaYkGlossary1 := &tscadaykglossary.TScadaYkGlossary{
			Type:  id,
			Value: 1,
			Term:  dto.PointValue1,
		}
		scadaYkGlossaryList = append(scadaYkGlossaryList, scadaYkGlossary1)
	}

	return scadaYkGlossaryList
}

func (s *scadaYkTypeService) Update(context *gin.Context, t *tscadayktype.TScadaYkType) (bool, error) {
	return s.repo.Update(context, t)
}

func (s *scadaYkTypeService) UpdateAndGlossary(context *gin.Context, dto *scada_api.ScadaYkTypeDto) (bool, error) {
	// 校验传输数据是否为空
	if dto == nil {
		return false, errors.New("修改遥控类型和术语失败！原因：传输数据为空!请检查!")
	}
	// 校验ID：修改时必须传入ID
	if dto.ID == nil || *dto.ID == 0 {
		return false, errors.New("修改遥控类型和术语失败！原因：唯一标识为空!请检查!")
	}

	typeId := int32(*dto.ID)

	// 构建更新对象，只更新非空字段
	updateData := &tscadayktype.TScadaYkType{
		ID: typeId,
	}
	hasUpdate := false

	if dto.Name != "" {
		updateData.Name = dto.Name
		hasUpdate = true
	}
	if dto.Description != "" {
		updateData.Description = dto.Description
		hasUpdate = true
	}

	// 如果有字段需要更新，则执行更新
	if hasUpdate {
		_, err := s.repo.Update(context, updateData)
		if err != nil {
			return false, errors.New("修改遥控类型和术语失败！原因：传输字段出错!请检查!")
		}
	}

	// 查询该类型下的现有术语
	scadaYkGlossaryList, err := s.scadaYkGlossaryService.ListByType(context, typeId)
	if err != nil {
		return false, fmt.Errorf("查询遥控术语失败: %w", err)
	}

	// 更新现有术语的 term 值
	for _, glossary := range scadaYkGlossaryList {
		switch glossary.Value {
		case 0:
			glossary.Term = dto.PointValue0
		case 1:
			glossary.Term = dto.PointValue1
		default:
			// 非法点值，记录错误但继续处理
			fmt.Printf("遥控类型术语表中出现非法点值: %d\n", glossary.Value)
		}
	}

	// 处理遥控术语表
	if dto.GlossarySwitch {
		if len(scadaYkGlossaryList) == 0 {
			// 没有现有术语，新增
			scadaYkGlossaryList = s.generateScadaYkGlossaryList(typeId, dto)
			success, err := s.scadaYkGlossaryService.CheckAndInsertGlossary(context, scadaYkGlossaryList)
			if err != nil || !success {
				return false, errors.New("修改遥控类型和术语失败！原因：遥控术语保存到数据库失败! 请检查！")
			}
		} else {
			// 有现有术语，更新
			success, err := s.scadaYkGlossaryService.CheckAndUpdateGlossary(context, scadaYkGlossaryList)
			if err != nil || !success {
				return false, errors.New("修改遥控类型和术语失败！原因：遥控术语更新到数据库失败! 请检查!")
			}
		}
	} else {
		// 关闭开关，删除所有术语
		_, err := s.scadaYkGlossaryService.DeleteByType(context, typeId)
		if err != nil {
			return false, errors.New("修改遥控类型和术语失败！原因：遥控术语清空失败! 请检查!")
		}
	}

	return true, nil
}

func (s *scadaYkTypeService) Delete(context *gin.Context, id string) (bool, error) {
	var typeId int64
	typeId, _ = strconv.ParseInt(id, 10, 64)
	if typeId < 10000 {
		return false, errors.New("唯一编号(id)必须大于1万")
	}
	_, err := s.scadaYkGlossaryService.DeleteByType(context, int32(typeId))
	if err != nil {
		return false, errors.New("删除遥测类型和术语失败！原因：遥测术语清空失败! 请检查!")
	}
	_, err = s.repo.Delete(context, typeId)
	if err != nil {
		return false, errors.New("删除遥测类型和术语失败！原因：遥测类型删除失败! 请检查!")
	}
	return true, nil
}

func (s *scadaYkTypeService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	var typeIds []int64
	for _, id := range list {
		typeId, _ := strconv.ParseInt(id, 10, 64)
		if typeId < 10000 {
			return false, errors.New("唯一编号(id)必须大于1万")
		}
		typeIds = append(typeIds, typeId)
	}
	if _, err := s.scadaYkGlossaryService.DeleteByTypeBatch(context, typeIds); err != nil {
		return false, errors.New("删除遥测类型和术语失败！原因：遥测术语清空失败! 请检查!")
	}
	if _, err := s.repo.BatchDelete(context, typeIds); err != nil {
		return false, errors.New("删除遥测类型和术语失败！原因：遥测类型删除失败! 请检查!")
	}
	return true, nil
}

func (s *scadaYkTypeService) SearchGlossary(context *gin.Context, idInt int64) ([]*tscadaykglossary.TScadaYkGlossary, error) {
	return s.scadaYkGlossaryService.ListByType(context, int32(idInt))
}

func (s *scadaYkTypeService) List(context *gin.Context, keyword string) ([]*tscadayktype.TScadaYkType, error) {
	return s.repo.List(context, keyword)
}

func (s *scadaYkTypeService) Page(context *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayktype.TScadaYkType, int, error) {
	return s.repo.Page(context, dto)
}

func (s *scadaYkTypeService) SearchGlossaryList(context *gin.Context, ids []int64) ([]*tscadaykglossary.TScadaYkGlossary, error) {
	return s.scadaYkGlossaryService.ListByTypeBatch(context, ids)
}

func (s *scadaYkTypeService) ImportAndUpdate(context *gin.Context, list []*tscadayktype.TScadaYkType) (bool, error) {
	return s.repo.ImportAndUpdate(context, list)
}

func (s *scadaYkTypeService) ImportAndUpdateGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error) {
	return s.scadaYkGlossaryService.ImportAndUpdateGlossary(context, list)
}
