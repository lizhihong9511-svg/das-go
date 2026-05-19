package srv_interface

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqdd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyx"
	"github.com/gin-gonic/gin"
)

type AcqService interface {
	AcqYxService() AcqYxService
	AcqYcService() AcqYcService
	AcqYkService() AcqYkService
	AcqSetService() AcqSetService
	AcqDdService() AcqDdService
	AcqRtuService() AcqRtuService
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
	CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error)
	BatchDelete(context *gin.Context, dtos []acq.AcqPointKeyDTO) (bool, error)
	BatchDeleteByIds(context *gin.Context, list []string) (bool, error)
	BatchDeleteByEquipment(context *gin.Context, mrid string) (bool, error)
	Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyx.TacqYx, int64, error)
	PageDt(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]acq.AcqVO, int64, error)
	ListByRtuId(context *gin.Context, mrid string) ([]tacqyx.TacqYx, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqyx.TacqYx) (string, error)
	ListByRtuIds(context *gin.Context, mrids string, keyword string) ([]acq.AcqVO, error)
	ListByRtuList(context *gin.Context, mrids []string) ([]tacqyx.TacqYx, error)
	ReplacePrefixAndName(context *gin.Context, list []acq.ReplaceAcqDTO) (int, error)
}

type AcqYcService interface {
	NextPointNo(context *gin.Context, mrid string) (int32, error)
	Add(context *gin.Context, yx tacqyc.TacqYc) (bool, error)
	BatchAdd(context *gin.Context, point acq.BatchAcqPoint) (bool, error)
	Update(context *gin.Context, yc tacqyc.TacqYc) (bool, error)
	UpdateAcqYc(context *gin.Context, point acq.AcqPoint) (bool, error)
	BatchUpdateListAcqPointPrefix(context *gin.Context, list []acq.AcqPoint) (bool, error)
	BatchUpdatePrefix(context *gin.Context, list []tacqyc.TacqYc) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqyc.TacqYc) (int, error)
	CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error)
	BatchDelete(context *gin.Context, dtos []acq.AcqPointKeyDTO) (bool, error)
	BatchDeleteByIds(context *gin.Context, list []string) (bool, error)
	BatchDeleteByEquipment(context *gin.Context, mrid string) (bool, error)
	Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyc.TacqYc, int64, error)
	PageDt(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]acq.AcqVO, int64, error)
	ListByRtuIds(context *gin.Context, mrid []string, keyword string) ([]tacqyc.TacqYc, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqyc.TacqYc) (string, error)
	ListDtByRtuIds(context *gin.Context, list []string, keyword string) ([]acq.AcqVO, error)
	ReplacePrefixAndName(context *gin.Context, list []acq.ReplaceAcqDTO) (int, error)
}

type AcqYkService interface {
	UpdateAcqYk(context *gin.Context, point acq.AcqPoint) (bool, error)
	NextPointNo(context *gin.Context, rtuMrid string) (int32, error)
	Add(context *gin.Context, yk tacqyk.TacqYk) (bool, error)
	BatchAdd(context *gin.Context, point acq.BatchAcqPoint) (bool, error)
	Update(context *gin.Context, yk tacqyk.TacqYk) (bool, error)
	BatchUpdatePrefix(context *gin.Context, list []tacqyk.TacqYk) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqyk.TacqYk) (int, error)
	ReplacePrefixAndName(context *gin.Context, list []acq.ReplaceAcqDTO) (int, error)
	CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error)
	BatchDelete(context *gin.Context, dtos []acq.AcqPointKeyDTO) (bool, error)
	BatchDeleteByIds(context *gin.Context, list []string) (bool, error)
	BatchDeleteByEquipment(context *gin.Context, mrid string) (bool, error)
	Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyk.TacqYk, int64, error)
	ListByRtuIds(context *gin.Context, mrid []string, s string) ([]tacqyk.TacqYk, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqyk.TacqYk) (string, error)
}

type AcqSetService interface {
	UpdateAcqSet(context *gin.Context, point acq.AcqPoint) (bool, error)
	BatchUpdatePrefix(context *gin.Context, points []tacqset.TacqSet) (bool, error)
	BatchDeleteAcqSet(context *gin.Context, list []string) (bool, error)
	NextPointNo(context *gin.Context, mrid string) (int32, error)
	Add(context *gin.Context, set tacqset.TacqSet) (bool, error)
	BatchAdd(context *gin.Context, point acq.BatchAcqPoint) (bool, error)
	Update(context *gin.Context, set tacqset.TacqSet) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqset.TacqSet) (int, error)
	ReplacePrefixAndName(context *gin.Context, list []acq.ReplaceAcqDTO) (int, error)
	CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error)
	BatchDelete(context *gin.Context, dtos []acq.AcqPointKeyDTO) (bool, error)
	BatchDeleteByIds(context *gin.Context, list []string) (bool, error)
	BatchDeleteByEquipment(context *gin.Context, mrid string) (bool, error)
	Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqset.TacqSet, int64, error)
	ListByRtuIds(context *gin.Context, mrid []string, s string) ([]tacqset.TacqSet, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqset.TacqSet) (string, error)
}

type AcqDdService interface {
	UpdateAcqDd(context *gin.Context, point acq.AcqPoint) (bool, error)
	BatchDeleteAcqDd(context *gin.Context, list []string) (bool, error)
	NextPointNo(context *gin.Context, mrid string) (int32, error)
	Add(context *gin.Context, dd tacqdd.TacqDd) (bool, error)
	BatchAdd(context *gin.Context, point acq.BatchAcqPoint) (bool, error)
	Update(context *gin.Context, dd tacqdd.TacqDd) (bool, error)
	BatchUpdatePrefix(context *gin.Context, list []tacqdd.TacqDd) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqdd.TacqDd) (int, error)
	ReplacePrefixAndName(context *gin.Context, list []acq.ReplaceAcqDTO) (int, error)
	CascadeDelete(context *gin.Context, mrid string, noInt32 int32) (bool, error)
	BatchDelete(context *gin.Context, dtos []acq.AcqPointKeyDTO) (bool, error)
	BatchDeleteByIds(context *gin.Context, list []string) (bool, error)
	BatchDeleteByEquipment(context *gin.Context, mrid string) (bool, error)
	Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqdd.TacqDd, int64, error)
	ListByRtuIds(context *gin.Context, mrid []string, keyword string) ([]tacqdd.TacqDd, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqdd.TacqDd) (string, error)
}

type AcqRtuService interface {
	ListExcept12(context *gin.Context, keyword string) ([]tacqrtu.TacqRtu, error)
	GetRTUGroup(context *gin.Context) ([]*acq.AcqGroupDTO, error)
}

type BaseAcqService interface {
	SetSaveOrUpdateTmpRedis(context *gin.Context, mrids []string, operation, key, tableName string)
	SetDelTmpRedis(context *gin.Context, mrids []string, key, tableName string)
	SetStringSaveOrUpdateTmpRedis(context *gin.Context, mrid, operation, key, tableName string)
	SetStringDelTmpRedis(context *gin.Context, mrids, key, tableName string)
}
