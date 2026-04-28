package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/trolemap"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/trolesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
)

type roleSubregionService struct {
	repo store.RoleSubregionRepository
}

func NewRoleSubregionService(srv srv_interface.Service) srv_interface.RoleSubregionService {
	return &roleSubregionService{
		repo: srv.Store().RoleSubregionRepository(),
	}
}

func (s *roleSubregionService) Add(context *gin.Context, dto common_config.RoleSubregionDTO) (bool, error) {
	if dto.RoleId == 0 {
		return false, errors.New("未选择角色！")
	}
	roleSubregions := make([]*trolesubregion.TRoleSubregion, 0)
	if len(dto.SubregionDTOList) > 0 {
		for _, subregionDTO := range dto.SubregionDTOList {
			roleSubregion := &trolesubregion.TRoleSubregion{
				RoleID:        dto.RoleId,
				RoleName:      dto.RoleName,
				SubregionMrid: subregionDTO.SubregionMrid,
				SubregionName: subregionDTO.SubregionName,
				RegionMrid:    subregionDTO.RegionMrid,
				RegionName:    subregionDTO.RegionName,
				CreateUser:    dto.CreateName,
			}
			roleSubregions = append(roleSubregions, roleSubregion)
		}
	}
	_, err := s.repo.DeleteByRoleId(context, dto.RoleId)
	if err != nil {
		return false, err
	}

	if len(roleSubregions) > 0 {
		_, err = s.repo.BatchCreate(context, roleSubregions)
		if err != nil {
			return false, err
		}
	}
	return true, nil
}

func (s *roleSubregionService) List(context *gin.Context, id string) ([]*trolesubregion.TRoleSubregion, error) {
	var roleId int64
	roleId, _ = strconv.ParseInt(id, 10, 64)
	return s.repo.List(context, roleId)
}

func (s *roleSubregionService) SubregionByRoleIds(context *gin.Context, dto common_config.RolesDTO) (common_config.RoleSubregionVO, error) {
	//todo 需要调用用户中心的接口
	return common_config.RoleSubregionVO{}, nil
}

func (s *roleSubregionService) GetRoleList(context *gin.Context, dto common_config.RolesDTO) ([]*int64, error) {
	if len(dto.RoleIds) == 0 {
		return nil, errors.New("未选择角色！")
	}
	if dto.SubregionMrid == "" {
		return nil, errors.New("未选择子区域！")
	}
	roleIds := dto.RoleIds
	subregionMrid := dto.SubregionMrid
	return s.repo.GetRoleList(context, roleIds, subregionMrid)
}

func (s *roleSubregionService) AddRoleMap(context *gin.Context, dto common_config.RoleMapDTO) (bool, error) {
	roleId := dto.RoleId
	if roleId == 0 {
		return false, errors.New("未选择角色！")
	}
	_, err := s.repo.DeleteMapByRoleId(context, roleId)
	if err != nil {
		return false, err
	}
	roleMap := trolemap.TRoleMap{
		Adcode:     dto.Adcode,
		Adname:     dto.Adname,
		RoleID:     roleId,
		RoleName:   dto.RoleName,
		CreateUser: dto.CreateUser,
	}
	roleMap.CreateTime = time.Now()
	res, err := s.repo.CreateMap(context, &roleMap)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *roleSubregionService) GetRoleMapList(context *gin.Context, dto common_config.RolesDTO) ([]*trolemap.TRoleMap, error) {
	roles := dto.RoleIds
	if len(roles) == 0 {
		return nil, errors.New("未选择角色！")
	}
	return s.repo.GetRoleMapList(context, roles)
}
