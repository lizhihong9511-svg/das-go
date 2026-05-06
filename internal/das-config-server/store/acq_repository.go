package store

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyx"
	"github.com/gin-gonic/gin"
)

type AcqYxRepository interface {
	NextPointNo(context *gin.Context, mrid string) (int32, error)
	Add(context *gin.Context, yx tacqyx.TacqYx) (bool, error)
	ListByMrids(context *gin.Context, list []string) ([]*tacqyx.TacqYx, error)
	BatchAdd(context *gin.Context, batch []*tacqyx.TacqYx) (bool, error)
	BatchUpdate(context *gin.Context, batch []*tacqyx.TacqYx) (bool, error)
	Update(context *gin.Context, yx tacqyx.TacqYx) (bool, error)
	GetOneById(context *gin.Context, mrid string) (*tacqyx.TacqYx, error)
	BatchUpdateListAcqPointPrefix(context *gin.Context, list []acq.AcqPoint) (bool, error)
	BatchUpdatePrefix(context *gin.Context, list []tacqyx.TacqYx) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqyx.TacqYx) (int, error)
	CascadeDelete(context *gin.Context, mrid string, no string) (bool, error)
	BatchDeleteByIds(context *gin.Context, list []string) (bool, error)
	GetListLeftLike(context *gin.Context, mrid string) ([]*tacqyx.TacqYx, error)
	Page(context *gin.Context, list []string, page *int64, rows *int64, keyword string) ([]tacqyx.TacqYx, int64, error)
}

type AcqRtuRepository interface {
	GetOneById(context *gin.Context, mrid string) (*tacqrtu.TacqRtu, error)
	List(context *gin.Context) ([]*tacqrtu.TacqRtu, error)
}

type AcqSysTableRepository interface {
	GetById(context *gin.Context, name string) (*tacqsystable.TSysTable, error)
	Publish(context *gin.Context, name string) error
}
