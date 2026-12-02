package service

import (
	"errors"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	enumtext "git.utapp.cn/das-go/internal/das-config-server/biztext/enums"
	configerr "git.utapp.cn/das-go/internal/das-config-server/errcode"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_intelligent_alarm_rule"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/businesslang"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

type intelligentAlarmRuleService struct {
	repo store.IntelligentAlarmRuleRepository
}

func newIntelligentAlarmRuleService(srv srv_interface.Service) srv_interface.IntelligentAlarmRuleService {
	return &intelligentAlarmRuleService{
		repo: srv.Store().IntelligentAlarmRuleRepository(),
	}
}

// Enabled 启用/禁用规则
// 对应Java方法: @Transactional public Boolean enabled(EnableRuleDTO enableRuleDTO)
func (s *intelligentAlarmRuleService) Enabled(c *gin.Context, dto *api.EnableRuleDTO) error {
	// 1. 查询规则是否存在
	entity, err := s.repo.GetByID(c, dto.ID)
	if err != nil {
		return fmt.Errorf("查询规则失败: %w", err)
	}
	if entity == nil {
		return configerr.Migrate(errors.New("规则不存在"), configerr.AlarmErrRuleNotFound, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true})
	}

	// 2. 更新启用状态
	entity.EnableFlag = dto.EnableFlag
	if err := s.repo.Update(c, entity); err != nil {
		return fmt.Errorf("更新规则失败: %w", err)
	}

	log.Infof("成功更新规则启用状态: ID=%s, EnableFlag=%v", dto.ID, dto.EnableFlag)
	return nil
}

// SaveOrUpdateRule 保存或更新规则
// 对应Java方法: @Transactional public Boolean saveOrUpdateRule(IntelligentAlarmRuleEntity raw)
func (s *intelligentAlarmRuleService) SaveOrUpdateRule(c *gin.Context, rule *t_intelligent_alarm_rule.TIntelligentAlarmRule) error {
	// 1. 验证关联点告警类型
	if rule.RelatedPointAlarmType == "" {
		return configerr.Migrate(errors.New("请选择关联点告警类型"), configerr.AlarmErrRelatedPointAlarmTypeRequired, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true})
	}

	id := rule.Id

	// 2. 查询是否存在相同告警类型和设备类型的规则
	existRules, err := s.repo.ListByAlarmTypeAndDeviceType(c, rule.RelatedPointAlarmType, int(rule.RelatedDeviceType))
	if err != nil {
		return fmt.Errorf("查询规则列表失败: %w", err)
	}

	// 3. 检查是否存在冲突的规则
	if s.checkExist(existRules, rule) {
		return configerr.Migrate(errors.New("规则已经存在，请刷新再试！"), configerr.AlarmErrRuleDuplicate, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true})
	}

	// 4. 如果是更新操作，验证记录是否存在
	if id != "" {
		entityInDb, err := s.repo.GetByID(c, id)
		if err != nil {
			return fmt.Errorf("查询规则失败: %w", err)
		}
		if entityInDb != nil {
			// 记录存在，执行更新
			if err := s.repo.SaveOrUpdate(c, rule); err != nil {
				return fmt.Errorf("更新规则失败: %w", err)
			}
			log.Infof("成功更新规则: ID=%s", id)
			return nil
		}
		// 记录不存在，继续执行创建逻辑
		log.Warnf("规则ID=%s不存在，将创建新规则", id)
	}

	// 5. 创建新规则（生成雪花ID）
	// 如果Id为空，生成新的雪花ID
	if rule.Id == "" {
		rule.Id = utils.GenerateSnowflakeIDStr()
	}
	if err := s.repo.Create(c, rule); err != nil {
		return fmt.Errorf("创建规则失败: %w", err)
	}

	log.Infof("成功创建规则:  AlarmName=%s", rule.AlarmName)
	return nil
}

// PageRule 分页查询规则
// 对应Java方法: public Page<IntelligentAlarmRuleEntity> pageRule(IntelligentAlarmRuleQuery query)
func (s *intelligentAlarmRuleService) PageRule(c *gin.Context, page, rows int64) ([]*t_intelligent_alarm_rule.TIntelligentAlarmRule, int64, error) {
	rules, total, err := s.repo.Page(c, page, rows)
	if err != nil {
		return nil, 0, fmt.Errorf("分页查询规则失败: %w", err)
	}

	// These computed labels follow the business database language; request
	// presentation preferences must not change the underlying enum identity.
	lang := businesslang.Current()
	for _, rule := range rules {
		if rule.RelatedPointAlarmType != "" {
			label, _, err := enumtext.AlarmTypes.Label(rule.RelatedPointAlarmType, lang)
			if err != nil {
				return nil, 0, fmt.Errorf("render alarm type label: %w", err)
			}
			rule.RelatedPointAlarmTypeDesc = label
		}
		if rule.IntervalUnit != "" {
			label, found, err := enumtext.IntervalUnits.Label(rule.IntervalUnit, lang)
			if err != nil {
				return nil, 0, fmt.Errorf("render alarm interval unit label: %w", err)
			}
			if found {
				rule.IntervalUnitDesc = label
			}
		}
	}

	return rules, total, nil
}

// checkExist 检查规则是否存在
// 对应Java方法: private Boolean checkExist(List<IntelligentAlarmRuleEntity> list, IntelligentAlarmRuleEntity raw)
func (s *intelligentAlarmRuleService) checkExist(list []*t_intelligent_alarm_rule.TIntelligentAlarmRule, raw *t_intelligent_alarm_rule.TIntelligentAlarmRule) bool {
	for _, entity := range list {
		// 如果Id不同，但设备类型和告警类型相同，则存在冲突
		if entity.Id != raw.Id &&
			entity.RelatedDeviceType == raw.RelatedDeviceType &&
			entity.RelatedPointAlarmType == raw.RelatedPointAlarmType {
			return true
		}

		// 如果Id相同，且设备类型和告警类型相同，则是同一条规则，不冲突
		if entity.Id == raw.Id &&
			entity.RelatedDeviceType == raw.RelatedDeviceType &&
			entity.RelatedPointAlarmType == raw.RelatedPointAlarmType {
			return false
		}

		// 如果设备类型和告警类型相同，则存在冲突
		if entity.RelatedDeviceType == raw.RelatedDeviceType &&
			entity.RelatedPointAlarmType == raw.RelatedPointAlarmType {
			return true
		}
	}
	return false
}

// Delete 删除规则
func (s *intelligentAlarmRuleService) Delete(c *gin.Context, id string) error {
	if err := s.repo.Delete(c, id); err != nil {
		return fmt.Errorf("删除规则失败: %w", err)
	}
	log.Infof("成功删除规则: ID=%s", id)
	return nil
}

// BatchDelete 批量删除规则
func (s *intelligentAlarmRuleService) BatchDelete(c *gin.Context, ids []string) error {
	if len(ids) == 0 {
		return configerr.Migrate(errors.New("删除ID列表不能为空"), configerr.AlarmErrRuleDeleteIDListRequired, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true})
	}
	if err := s.repo.BatchDelete(c, ids); err != nil {
		return fmt.Errorf("批量删除规则失败: %w", err)
	}
	log.Infof("成功批量删除规则: 数量=%d", len(ids))
	return nil
}
