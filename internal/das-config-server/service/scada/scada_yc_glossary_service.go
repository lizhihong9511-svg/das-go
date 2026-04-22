package scada

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycglossary"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type scadaYcGlossaryService struct {
	repo store.ScadaYcGlossaryRepository
}

func NewScadaYcGlossaryService(repo store.ScadaYcGlossaryRepository) *scadaYcGlossaryService {
	return &scadaYcGlossaryService{
		repo: repo,
	}
}

type ScadaYcGlossaryService interface {
	CheckAndInsertGlossary(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
	ListByType(context *gin.Context, id int64) ([]*tscadaycglossary.TScadaYcGlossary, error)
	BatchUpdate(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
	DeleteByType(context *gin.Context, id int64) (bool, error)
	DeleteByTypeBatch(context *gin.Context, ids []int64) (bool, error)
	ListByTypeBatch(context *gin.Context, ids []int64) ([]*tscadaycglossary.TScadaYcGlossary, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
	Add(context *gin.Context, t *tscadaycglossary.TScadaYcGlossary) (bool, error)
	Update(context *gin.Context, t *tscadaycglossary.TScadaYcGlossary) (bool, error)
	Delete(context *gin.Context, idInt int64) (bool, error)
}

func (s *scadaYcGlossaryService) Add(context *gin.Context, t *tscadaycglossary.TScadaYcGlossary) (bool, error) {
	maxId, err := s.repo.GetMaxId(context)
	if err != nil {
		return false, fmt.Errorf("获取最大ID失败: %w", err)
	}
	t.ID = maxId.ID + 1
	return s.repo.Add(context, t)
}

func (s *scadaYcGlossaryService) Update(context *gin.Context, t *tscadaycglossary.TScadaYcGlossary) (bool, error) {
	return s.repo.Update(context, t)
}

func (s *scadaYcGlossaryService) Delete(context *gin.Context, idInt int64) (bool, error) {
	return s.repo.Delete(context, idInt)
}

func (s *scadaYcGlossaryService) CheckAndInsertGlossary(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error) {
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
		newId = oneMax.ID + 1
	}
	// 3. 为每个术语设置ID并校验
	for i, glossary := range list {
		glossary.ID = newId + int64(i)
		// 校验告警类型
		if glossary.Almtype < 1 || glossary.Almtype > 9 {
			return false, fmt.Errorf("无效的告警类型: %d", glossary.Almtype)
		}
	}
	// 4. 批量保存
	_, err = s.repo.BatchSave(context, list)
	if err != nil {
		return false, fmt.Errorf("批量保存术语失败: %w", err)
	}
	return true, nil
}

func (s *scadaYcGlossaryService) ListByType(context *gin.Context, id int64) ([]*tscadaycglossary.TScadaYcGlossary, error) {
	return s.repo.ListByType(context, id)
}

func (s *scadaYcGlossaryService) BatchUpdate(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error) {
	_, err := s.repo.BatchUpdate(context, list)
	if err != nil {
		return false, fmt.Errorf("批量更新术语失败: %w", err)
	}
	return true, nil
}

func (s *scadaYcGlossaryService) DeleteByType(context *gin.Context, id int64) (bool, error) {
	return s.repo.DeleteByType(context, id)
}

func (s *scadaYcGlossaryService) DeleteByTypeBatch(context *gin.Context, ids []int64) (bool, error) {
	return s.repo.DeleteByTypeBatch(context, ids)
}

func (s *scadaYcGlossaryService) ListByTypeBatch(context *gin.Context, ids []int64) ([]*tscadaycglossary.TScadaYcGlossary, error) {
	return s.repo.ListByTypeBatch(context, ids)
}

func (s *scadaYcGlossaryService) ImportAndUpdateGlossary(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error) {
	return s.repo.ImportAndUpdateGlossary(context, list)
}
