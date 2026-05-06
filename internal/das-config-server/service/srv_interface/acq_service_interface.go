package srv_interface

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyx"
	"github.com/gin-gonic/gin"
)

type AcqService interface {
	AcqYxService() AcqYxService
	BaseAcqService() BaseAcqService
}

type AcqYxService interface {
	NextPointNo(context *gin.Context, mrid string) (int32, error)
	Add(context *gin.Context, yx tacqyx.TacqYx) (bool, error)
	BatchAdd(context *gin.Context, point acq.BatchAcqPoint) (bool, error)
	Update(context *gin.Context, yx tacqyx.TacqYx) (bool, error)
	UpdateAcqYx(context *gin.Context, point acq.AcqPoint) (bool, error)
	BatchUpdateListAcqPointPrefix(context *gin.Context, list []acq.AcqPoint) (bool, error)
	BatchUpdatePrefix(context *gin.Context, list []tacqyx.TacqYx) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqyx.TacqYx) (int, error)
	CascadeDelete(context *gin.Context, mrid string, no string) (bool, error)
	BatchDelete(context *gin.Context, dtos []acq.AcqPointKeyDTO) (bool, error)
	BatchDeleteByIds(context *gin.Context, list []string) (bool, error)
	BatchDeleteByEquipment(context *gin.Context, mrid string) (bool, error)
	Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyx.TacqYx, int64, error)
	PageDt(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]acq.AcqVO, int64, error)
}

type BaseAcqService interface {
	SetSaveOrUpdateTmpRedis(context *gin.Context, mrids []string, operation, key, tableName string)
	SetDelTmpRedis(context *gin.Context, mrids []string, key, tableName string)
	SetStringSaveOrUpdateTmpRedis(context *gin.Context, mrid, operation, key, tableName string)
	SetStringDelTmpRedis(context *gin.Context, mrids, key, tableName string)
}
