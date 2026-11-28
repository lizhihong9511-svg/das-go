package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tsyssetting"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"strings"
)

type sysSettingConfigService struct {
	repo     store.SysSettingConfigRepository
	redisCli *redis.Redis
}

func NewSysSettingConfigService(srv srv_interface.Service) srv_interface.SysSettingConfigService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB4")
	return &sysSettingConfigService{
		repo:     srv.Store().SysSettingConfigRepository(),
		redisCli: redisCli,
	}
}

const key = "t_sys_setting:"

func (s *sysSettingConfigService) Add(context *gin.Context, setting tsyssetting.TSysSetting) (bool, error) {
	if err := setting.FillDefaultGroup(); err != nil {
		return false, err
	}
	res, err := s.repo.Add(context, setting)
	if err != nil {
		return false, err
	}
	s.redisCli.Client.HSet(context, key+setting.Code, setting)
	return res, nil
}

func (s *sysSettingConfigService) Update(context *gin.Context, setting tsyssetting.TSysSetting) (bool, error) {
	if err := setting.FillDefaultGroup(); err != nil {
		return false, err
	}
	res, err := s.repo.Update(context, setting)
	if err != nil {
		return false, err
	}
	s.redisCli.Client.HSet(context, key+setting.Code, setting)
	return res, nil
}

func (s *sysSettingConfigService) Delete(context *gin.Context, dto common_config.SettingDeleteByIdDTO) (bool, error) {
	res, err := s.repo.Delete(context, dto.Code)
	if err != nil {
		return false, err
	}
	s.redisCli.Client.HDel(context, key+dto.Code)
	return res, nil
}

func (s *sysSettingConfigService) BatchDelete(context *gin.Context, dto common_config.SettingDeleteByIdDTO) (bool, error) {
	codeStr := dto.Codes

	// 1. 切割逗号分隔的id列表（和Java逻辑完全一致）
	var idList []string
	if codeStr != "" {
		// 按逗号切割
		idList = strings.Split(codeStr, ",")
	}
	// 原生去空
	var validIdList []string
	for _, id := range idList {
		if id = strings.TrimSpace(id); id != "" {
			validIdList = append(validIdList, id)
		}
	}
	idList = validIdList

	// 2. 批量删除
	if len(idList) > 0 {
		_, err := s.repo.BatchDelete(context, idList)
		if err != nil {
			return false, err
		}
		for _, id := range idList {
			s.redisCli.Client.HDel(context, key+id)
		}
	}

	return true, nil
}

func (s *sysSettingConfigService) Page(context *gin.Context, dto common_config.SettingPageDTO) ([]*tsyssetting.TSysSetting, int, error) {
	return s.repo.Page(context, dto)
}

func (s *sysSettingConfigService) ListGroups(context *gin.Context) ([]*string, error) {
	result := make([]*string, 0)
	res, err := s.repo.ListGroups(context)
	if err != nil {
		return nil, err
	}
	for _, item := range res {
		result = append(result, &item.Groups)
	}
	return result, nil
}
