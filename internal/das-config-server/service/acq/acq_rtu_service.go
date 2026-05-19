package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
)

type acqRtuService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqRtuRepository
	redisCli     *redis.Redis
}

func newAcqRtuService(srv srv_interface.Service) srv_interface.AcqRtuService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB4")
	return &acqRtuService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqRtuRepository(),
		redisCli:     redisCli,
	}
}

func (a acqRtuService) ListExcept12(context *gin.Context, keyword string) ([]tacqrtu.TacqRtu, error) {
	var idList []string
	idList = append(idList, "1", "2")
	return a.repo.ListExcept12(context, idList, keyword)
}

func (a acqRtuService) GetRTUGroup(context *gin.Context) ([]*acq.AcqGroupDTO, error) {
	return a.repo.GetRTUGroup(context)
}
