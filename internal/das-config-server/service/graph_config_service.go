package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type graphConfigService struct {
	srv srv_interface.Service
}

func newGraphConfigService(srv srv_interface.Service) srv_interface.GraphConfigService {
	return &graphConfigService{
		srv: srv,
	}
}

func (g graphConfigService) UpdateGraphId(c *gin.Context, dto api.UpdateGraphIdDTO) (bool, error) {
	if dto.GraphId == "" || dto.Mrid == "" || dto.Type == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "参数错误")
	}
	switch dto.Type {
	case "feeder":
		g.srv.Store().GetGORMDB().WithContext(c).Model(&tbasefeeder.TBaseFeeder{}).Where("mrid = ?", dto.Mrid).Update("monitor_graph", dto.GraphId)
		break
	case "radio":
		g.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("mrid = ?", dto.Mrid).Update("graph_main", dto.GraphId)
		break
	case "electricityUser":
		g.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("mrid = ?", dto.Mrid).Update("graph_main", dto.GraphId)
		break
	default:
		return false, errors.WithCode(code.ErrBusinessCode, "未找到对应类型")
	}
	return true, nil
}
