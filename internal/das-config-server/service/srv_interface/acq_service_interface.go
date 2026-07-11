package srv_interface

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqcch"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqdd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqnode"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitchannel"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitdd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitrtu"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityx"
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
	AcqChannelService() AcqChannelService
	AcqProtocolService() AcqProtocolService
	AcqNodeService() AcqNodeService
	AcqSysTableService() AcqSysTableService
	AcqTransmitRtuService() AcqTransmitRtuService
	AcqTransmitCchService() AcqTransmitCchService
	AcqTransmitProtocolService() AcqTransmitProtocolService
	AcqTransmitYxService() AcqTransmitYxService
	AcqTransmitYcService() AcqTransmitYcService
	AcqTransmitYkService() AcqTransmitYkService
	AcqTransmitSetService() AcqTransmitSetService
	AcqTransmitDdService() AcqTransmitDdService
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
	CascadeDeleteByRtuId(context *gin.Context, id string) (bool, error)
	NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error)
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
	CascadeDeleteByRtuId(context *gin.Context, id string) (bool, error)
	NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error)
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
	CascadeDeleteByRtuId(context *gin.Context, id string) (bool, error)
	NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error)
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
	CascadeDeleteByRtuId(context *gin.Context, id string) (bool, error)
	NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error)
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
	CascadeDeleteByRtuId(context *gin.Context, id string) (bool, error)
	NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error)
}

type AcqRtuService interface {
	ListExcept12(context *gin.Context, keyword string) ([]tacqrtu.TacqRtu, error)
	GetRTUGroup(context *gin.Context) ([]*acq.AcqGroupDTO, error)
	AddRtu(context *gin.Context, dto acq.AddRtuDTO) (bool, error)
	BatchAddRtu(context *gin.Context, rtus []*tacqrtu.TacqRtu) (bool, error)
	UpdateRtu(context *gin.Context, dto acq.AddRtuDTO) (bool, error)
	CascadeDelete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	ListExceptChildren(context *gin.Context, keyword string) ([]*tacqrtu.TacqRtu, error)
	Count(context *gin.Context) (int64, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqrtu.TacqRtu) (bool, error)
	CloneRtu(context *gin.Context, id string) (bool, error)
	Page(context *gin.Context, dto acq.AcqRTUPageDTO) ([]*tacqrtu.TacqRtu, int64, error)
	IotRtuList(context *gin.Context) ([]*tacqrtu.TacqRtu, error)
	HasChildrenRtu(context *gin.Context, mrids string) (bool, error)
	ListByIds(context *gin.Context, mrid []string) ([]*tacqrtu.TacqRtu, error)
}

type AcqChannelService interface {
	Add(context *gin.Context, channel tacqcch.TacqCch) (bool, error)
	Update(context *gin.Context, channel tacqcch.TacqCch) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	ListChannelView(context *gin.Context) ([]*acq.ChannelExcelVo, error)
	Count(context *gin.Context) (int64, error)
	Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*acq.ChannelPageVo, int64, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqcch.TacqCch) (bool, error)
	ListByIds(context *gin.Context, mrid []string) ([]*tacqcch.TacqCch, error)
	ListByDb(context *gin.Context, dto acq.AcqDTO) ([]*acq.AcqOnlineVO, error)
	GetCchStatusCount(context *gin.Context) (acq.StatusCount, error)
	PointCount(context *gin.Context) (acq.PointCountVo, error)
}

type AcqProtocolService interface {
	NextId(context *gin.Context) (int32, error)
	Add(context *gin.Context, protocol *tacqprotocol.TacqProtocol) (bool, error)
	Update(context *gin.Context, protocol *tacqprotocol.TacqProtocol) (bool, error)
	Delete(context *gin.Context, id int32) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	QueryById(context *gin.Context, id int32) (*tacqprotocol.TacqProtocol, error)
	List(context *gin.Context) ([]*tacqprotocol.TacqProtocol, error)
	Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*tacqprotocol.TacqProtocol, int64, error)
}

type AcqNodeService interface {
	Add(context *gin.Context, node tacqnode.TacqNode) (bool, error)
	Update(context *gin.Context, node tacqnode.TacqNode) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tacqnode.TacqNode, error)
	Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]*tacqnode.TacqNode, int64, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqnode.TacqNode) (bool, error)
}

type BaseAcqService interface {
	SetSaveOrUpdateTmpRedis(context *gin.Context, mrids []string, operation, key, tableName string)
	SetDelTmpRedis(context *gin.Context, mrids []string, key, tableName string)
	SetStringSaveOrUpdateTmpRedis(context *gin.Context, mrid, operation, key, tableName string)
	SetStringDelTmpRedis(context *gin.Context, mrids, key, tableName string)
}

type AcqSysTableService interface {
	Publish(context *gin.Context) (bool, error)
	Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*tacqsystable.TSysTable, int64, error)
	AssignRelease(context *gin.Context, dto acq.UpdateSysTableDTO) (bool, error)
}

type AcqTransmitRtuService interface {
	Add(context *gin.Context, rtu tacqtransmitrtu.TAcqTransmitRtu) (bool, error)
	Update(context *gin.Context, dto acq.UpdateTransmitRtuDTO) (bool, error)
	Delete(context *gin.Context, mrid string, master string) (bool, error)
	BatchDelete(context *gin.Context, list []acq.TransmitRtuKeyDTO) (bool, error)
	List(context *gin.Context) ([]*tacqtransmitrtu.TAcqTransmitRtu, error)
	Count(context *gin.Context) (int64, error)
	Page(context *gin.Context, dto acq.AcqRTUPageDTO) (common.PageVO, error)
}
type AcqTransmitCchService interface {
	Add(context *gin.Context, channel tacqtransmitchannel.TTransmitCch) (bool, error)
	Update(context *gin.Context, channel tacqtransmitchannel.TTransmitCch) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	FindByMrid(context *gin.Context, mrid string) (*tacqtransmitchannel.TTransmitCch, error)
	ListChannelView(context *gin.Context) ([]*acq.ChannelExcelVO, error)
	Count(context *gin.Context) (int64, error)
	UnConnectList(context *gin.Context, transmitRtuMrid string, keyword string) ([]*tacqtransmitchannel.TTransmitCch, error)
	Page(context *gin.Context, dto acq.AcqCchPageDTO) (common.PageVO, error)
}

type AcqTransmitProtocolService interface {
	NextId(context *gin.Context) (int, error)
	Add(context *gin.Context, protocol tacqtransmitprotocol.TTransmitProtocol) (bool, error)
	Update(context *gin.Context, protocol tacqtransmitprotocol.TTransmitProtocol) (bool, error)
	Delete(context *gin.Context, idInt int) (bool, error)
	BatchDelete(context *gin.Context, listInt []int) (bool, error)
	QueryById(context *gin.Context, idInt int) (*tacqtransmitprotocol.TTransmitProtocol, error)
	List(context *gin.Context) ([]*tacqtransmitprotocol.TTransmitProtocol, error)
	Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error)
}

type AcqTransmitYxService interface {
	SaveTransmitByRtuList(context *gin.Context, dto *acq.AddTransmitPointDTO) (bool, error)
	Update(context *gin.Context, t *tacqtransmityx.TAcqTransmitYx) (bool, error)
	Delete(context *gin.Context, a *acq.DeleteTransmitByIdDTO) (bool, error)
	BatchDelete(context *gin.Context, i *[]acq.DeleteTransmitByIdDTO) (bool, error)
	Page(context *gin.Context, a *acq.TransmitPointPageDTO) (common.PageVO, error)
	GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error)
	ExcelIncImport(context *gin.Context, list []acq.TransmitExportVo) (bool, error)
}

type AcqTransmitYcService interface {
	SaveTransmitByRtuList(context *gin.Context, dto *acq.AddTransmitPointDTO) (bool, error)
	Update(context *gin.Context, t *tacqtransmityc.TAcqTransmitYc) (bool, error)
	Delete(context *gin.Context, a *acq.DeleteTransmitByIdDTO) (bool, error)
	BatchDelete(context *gin.Context, i *[]acq.DeleteTransmitByIdDTO) (bool, error)
	Page(context *gin.Context, a *acq.TransmitPointPageDTO) (common.PageVO, error)
	GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error)
	ExcelIncImport(context *gin.Context, list []acq.TransmitExportVo) (bool, error)
}
type AcqTransmitYkService interface {
	SaveTransmitByRtuList(context *gin.Context, dto *acq.AddTransmitPointDTO) (bool, error)
	Update(context *gin.Context, t *tacqtransmityk.TAcqTransmitYk) (bool, error)
	Delete(context *gin.Context, a *acq.DeleteTransmitByIdDTO) (bool, error)
	BatchDelete(context *gin.Context, i *[]acq.DeleteTransmitByIdDTO) (bool, error)
	Page(context *gin.Context, a *acq.TransmitPointPageDTO) (common.PageVO, error)
	GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error)
	ExcelIncImport(context *gin.Context, list []acq.TransmitExportVo) (bool, error)
}
type AcqTransmitSetService interface {
	SaveTransmitByRtuList(context *gin.Context, dto *acq.AddTransmitPointDTO) (bool, error)
	Update(context *gin.Context, t *tacqtransmitset.TAcqTransmitSet) (bool, error)
	Delete(context *gin.Context, a *acq.DeleteTransmitByIdDTO) (bool, error)
	BatchDelete(context *gin.Context, i *[]acq.DeleteTransmitByIdDTO) (bool, error)
	Page(context *gin.Context, a *acq.TransmitPointPageDTO) (common.PageVO, error)
	GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error)
	ExcelIncImport(context *gin.Context, list []acq.TransmitExportVo) (bool, error)
}
type AcqTransmitDdService interface {
	SaveTransmitByRtuList(context *gin.Context, dto *acq.AddTransmitPointDTO) (bool, error)
	Update(context *gin.Context, t *tacqtransmitdd.TAcqTransmitDd) (bool, error)
	Delete(context *gin.Context, a *acq.DeleteTransmitByIdDTO) (bool, error)
	BatchDelete(context *gin.Context, i *[]acq.DeleteTransmitByIdDTO) (bool, error)
	Page(context *gin.Context, a *acq.TransmitPointPageDTO) (common.PageVO, error)
	GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error)
	ExcelIncImport(context *gin.Context, list []acq.TransmitExportVo) (bool, error)
}
