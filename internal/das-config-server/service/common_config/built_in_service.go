package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseprofessiontype"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"github.com/gin-gonic/gin"
)

type builtInService struct {
	srv srv_interface.Service
}

func NewBuiltInService(srv srv_interface.Service) srv_interface.BuiltInService {
	return &builtInService{
		srv: srv,
	}
}

func (b builtInService) List(c *gin.Context, name string) ([]*tbaseprofessiontype.TBaseProfessionType, error) {
	var list []*tbaseprofessiontype.TBaseProfessionType
	query := b.srv.Store().GetGORMDB().WithContext(c).Model(&tbaseprofessiontype.TBaseProfessionType{})
	if name != "" {
		query = query.Where("name like ?", "%"+name+"%")
	}
	query.Find(&list)
	return list, query.Error
}
