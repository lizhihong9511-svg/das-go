package scada

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxglossary"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type scadaYxGlossaryService struct {
	repo store.ScadaYxGlossaryRepository
}

func NewScadaYxGlossaryService(repo store.ScadaYxGlossaryRepository) *scadaYxGlossaryService {
	return &scadaYxGlossaryService{
		repo: repo,
	}
}

type ScadaYxGlossaryService interface {
	CheckAndInsertGlossary(context *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error)
	DeleteByType(context *gin.Context, i int32) (bool, error)
	DeleteByTypeBatch(context *gin.Context, ids []int64) (bool, error)
	ListByType(context *gin.Context, idInt int64) ([]*tscadayxglossary.TScadaYxGlossary, error)
	ListByTypeBatch(context *gin.Context, ids []int64) ([]*tscadayxglossary.TScadaYxGlossary, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error)
}

func (s *scadaYxGlossaryService) CheckAndInsertGlossary(context *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error) {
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

func (s *scadaYxGlossaryService) DeleteByType(context *gin.Context, i int32) (bool, error) {
	_, err := s.repo.DeleteByType(context, i)
	if err != nil {
		return false, fmt.Errorf("删除术语失败: %w", err)
	}
	return true, nil
}

func (s *scadaYxGlossaryService) DeleteByTypeBatch(context *gin.Context, ids []int64) (bool, error) {
	return s.repo.DeleteByTypeBatch(context, ids)
}

func (s *scadaYxGlossaryService) ListByType(context *gin.Context, idInt int64) ([]*tscadayxglossary.TScadaYxGlossary, error) {
	return s.repo.ListByType(context, idInt)
}

func (s *scadaYxGlossaryService) ListByTypeBatch(context *gin.Context, ids []int64) ([]*tscadayxglossary.TScadaYxGlossary, error) {
	return s.repo.ListByTypeBatch(context, ids)
}

func (s *scadaYxGlossaryService) ImportAndUpdateGlossary(context *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error) {
	return s.repo.ImportAndUpdateGlossary(context, list)
}
