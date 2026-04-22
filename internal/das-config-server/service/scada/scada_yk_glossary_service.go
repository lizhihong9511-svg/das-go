package scada

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaykglossary"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type scadaYkGlossaryService struct {
	repo store.ScadaYkGlossaryRepository
}

func NewScadaYkGlossaryService(repo store.ScadaYkGlossaryRepository) *scadaYkGlossaryService {
	return &scadaYkGlossaryService{
		repo: repo,
	}
}

type ScadaYkGlossaryService interface {
	CheckAndInsertGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
	ListByType(context *gin.Context, id int32) ([]*tscadaykglossary.TScadaYkGlossary, error)
	DeleteByType(context *gin.Context, id int32) (bool, error)
	CheckAndUpdateGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
	DeleteByTypeBatch(context *gin.Context, ids []int64) (bool, error)
	ListByTypeBatch(context *gin.Context, ids []int64) ([]*tscadaykglossary.TScadaYkGlossary, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
}

func (s *scadaYkGlossaryService) CheckAndInsertGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}

	// 获取类型ID
	typeId := list[0].Type

	// 1. 删除该类型下的所有旧术语
	_, err := s.repo.DeleteByType(context, typeId)
	if err != nil {
		return false, fmt.Errorf("删除旧术语失败: %w", err)
	}

	// 2. 生成新的ID（从数据库获取最大ID+1）
	oneMax, err := s.repo.GetMaxId(context)
	if err != nil {
		return false, fmt.Errorf("获取最大ID失败: %w", err)
	}

	var newId int64
	if oneMax == nil {
		newId = 10001
	} else {
		newId = int64(oneMax.ID) + 1
	}

	// 3. 为每个术语设置ID
	for i, glossary := range list {
		glossary.ID = int32(newId + int64(i))
	}

	// 4. 批量保存
	_, err = s.repo.BatchSave(context, list)
	if err != nil {
		return false, fmt.Errorf("批量保存术语失败: %w", err)
	}

	return true, nil
}

func (s *scadaYkGlossaryService) ListByType(context *gin.Context, id int32) ([]*tscadaykglossary.TScadaYkGlossary, error) {
	return s.repo.ListByType(context, id)
}

func (s *scadaYkGlossaryService) DeleteByType(context *gin.Context, id int32) (bool, error) {
	_, err := s.repo.DeleteByType(context, id)
	if err != nil {
		return false, fmt.Errorf("删除术语失败: %w", err)
	}
	return true, nil
}

func (s *scadaYkGlossaryService) CheckAndUpdateGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}
	_, err := s.repo.BatchUpdate(context, list)
	if err != nil {
		return false, fmt.Errorf("批量更新术语失败: %w", err)
	}
	return true, nil
}

func (s *scadaYkGlossaryService) DeleteByTypeBatch(context *gin.Context, ids []int64) (bool, error) {
	_, err := s.repo.DeleteByTypeBatch(context, ids)
	if err != nil {
		return false, fmt.Errorf("批量删除术语失败: %w", err)
	}
	return true, nil
}

func (s *scadaYkGlossaryService) ListByTypeBatch(context *gin.Context, ids []int64) ([]*tscadaykglossary.TScadaYkGlossary, error) {
	return s.repo.ListByTypeBatch(context, ids)
}

func (s *scadaYkGlossaryService) ImportAndUpdateGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error) {
	return s.repo.ImportAndUpdateGlossary(context, list)
}
