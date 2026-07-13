package store

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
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

type AcqYxRepository interface {
	NextPointNo(context *gin.Context, mrid string) (int32, error)
	Add(context *gin.Context, yx tacqyx.TacqYx) (bool, error)
	ListByMrids(context *gin.Context, list []string) ([]*tacqyx.TacqYx, error)
	BatchAdd(context *gin.Context, batch []*tacqyx.TacqYx) (bool, error)
	BatchUpdate(context *gin.Context, batch []*tacqyx.TacqYx) (bool, error)
	Update(context *gin.Context, yx tacqyx.TacqYx) (bool, error)
	GetOneById(context *gin.Context, mrid string) (*tacqyx.TacqYx, error)
	GetOneByRtu(context *gin.Context, rtuMrid string, point int32) (*tacqyx.TacqYx, error)
	BatchUpdateListAcqPointPrefix(context *gin.Context, list []acq.AcqPoint) (bool, error)
	BatchUpdatePrefix(context *gin.Context, list []tacqyx.TacqYx) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqyx.TacqYx) (int, error)
	CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error)
	BatchDeleteByIds(context *gin.Context, list []string) (bool, error)
	GetListLeftLike(context *gin.Context, mrid string) ([]*tacqyx.TacqYx, error)
	Page(context *gin.Context, list []*string, page *int64, rows *int64, keyword string) ([]tacqyx.TacqYx, int64, error)
	ListByRtuId(context *gin.Context, mrid string) ([]tacqyx.TacqYx, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqyx.TacqYx) (string, error)
	ListByRtuIds(context *gin.Context, list []string, keyword string) ([]tacqyx.TacqYx, error)
	GetListByRtu(context *gin.Context, mrid string, no int32) ([]tacqyx.TacqYx, error)
	Count(context *gin.Context) (int64, error)
	NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyx.TacqYx, int64, error)
}

type AcqYcRepository interface {
	NextPointNo(context *gin.Context, mrid string) (int32, error)
	Add(context *gin.Context, yc tacqyc.TacqYc) (bool, error)
	ListByMrids(context *gin.Context, list []string) ([]*tacqyc.TacqYc, error)
	BatchAdd(context *gin.Context, batch []*tacqyc.TacqYc) (bool, error)
	BatchUpdate(context *gin.Context, batch []*tacqyc.TacqYc) (bool, error)
	Update(context *gin.Context, yc tacqyc.TacqYc) (bool, error)
	GetOneById(context *gin.Context, mrid string) (*tacqyc.TacqYc, error)
	BatchUpdateListAcqPointPrefix(context *gin.Context, list []acq.AcqPoint) (bool, error)
	BatchUpdatePrefix(context *gin.Context, list []tacqyc.TacqYc) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqyc.TacqYc) (int, error)
	CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error)
	BatchDeleteByIds(context *gin.Context, list []string) (bool, error)
	GetListLeftLike(context *gin.Context, mrid string) ([]*tacqyc.TacqYc, error)
	Page(context *gin.Context, list []*string, page *int64, rows *int64, keyword string) ([]tacqyc.TacqYc, int64, error)
	ListByRtuIds(context *gin.Context, mrid []*string, keyword string) ([]tacqyc.TacqYc, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqyc.TacqYc) (string, error)
	GetOneByRtu(context *gin.Context, mrid string, no int32) (*tacqyc.TacqYc, error)
	GetListByRtu(context *gin.Context, mrid string, no int32) ([]tacqyc.TacqYc, error)
	Count(context *gin.Context) (int64, error)
	NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyc.TacqYc, int64, error)
}

type AcqYkRepository interface {
	GetOneById(context *gin.Context, mrid string) (*tacqyk.TacqYk, error)
	Update(context *gin.Context, yk tacqyk.TacqYk) (bool, error)
	NextPointNo(context *gin.Context, mrid string) (int32, error)
	Add(context *gin.Context, yk tacqyk.TacqYk) (bool, error)
	ListByMrids(context *gin.Context, list []string) ([]*tacqyk.TacqYk, error)
	BatchAdd(context *gin.Context, batch []*tacqyk.TacqYk) (bool, error)
	BatchUpdate(context *gin.Context, batch []*tacqyk.TacqYk) (bool, error)
	BatchUpdatePrefix(context *gin.Context, list []tacqyk.TacqYk) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqyk.TacqYk) (int, error)
	CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error)
	BatchDeleteByIds(context *gin.Context, list []string) (bool, error)
	GetListLeftLike(context *gin.Context, mrid string) ([]*tacqyk.TacqYk, error)
	Page(context *gin.Context, list []*string, page *int64, rows *int64, keyword string) ([]tacqyk.TacqYk, int64, error)
	ListByRtuIds(context *gin.Context, list []*string, keyword string) ([]tacqyk.TacqYk, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqyk.TacqYk) (string, error)
	GetListByRtu(context *gin.Context, mrid string, no int32) ([]tacqyk.TacqYk, error)
	Count(context *gin.Context) (int64, error)
	NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyk.TacqYk, int64, error)
}

type AcqSetRepository interface {
	GetOneById(context *gin.Context, mrid string) (*tacqset.TacqSet, error)
	Update(context *gin.Context, set tacqset.TacqSet) (bool, error)
	BatchUpdatePrefix(context *gin.Context, points []tacqset.TacqSet) (bool, error)
	BatchDeleteAcqSet(context *gin.Context, list []string) (bool, error)
	NextPointNo(context *gin.Context, mrid string) (int32, error)
	Add(context *gin.Context, set tacqset.TacqSet) (bool, error)
	ListByMrids(context *gin.Context, list []string) ([]*tacqset.TacqSet, error)
	BatchAdd(context *gin.Context, batch []*tacqset.TacqSet) (bool, error)
	BatchUpdate(context *gin.Context, batch []*tacqset.TacqSet) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqset.TacqSet) (int, error)
	CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error)
	GetListLeftLike(context *gin.Context, mrid string) ([]*tacqset.TacqSet, error)
	Page(context *gin.Context, list []*string, page *int64, rows *int64, keyword string) ([]tacqset.TacqSet, int64, error)
	ListByRtuIds(context *gin.Context, list []*string, keyword string) ([]tacqset.TacqSet, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqset.TacqSet) (string, error)
	GetListByRtu(context *gin.Context, mrid string, no int32) ([]tacqset.TacqSet, error)
	Count(context *gin.Context) (int64, error)
	NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqset.TacqSet, int64, error)
}

type AcqDdRepository interface {
	GetOneById(context *gin.Context, mrid string) (*tacqdd.TacqDd, error)
	Update(context *gin.Context, dd tacqdd.TacqDd) (bool, error)
	BatchDeleteAcqDd(context *gin.Context, list []string) (bool, error)
	NextPointNo(context *gin.Context, mrid string) (int32, error)
	Add(context *gin.Context, dd tacqdd.TacqDd) (bool, error)
	ListByMrids(context *gin.Context, list []string) ([]*tacqdd.TacqDd, error)
	BatchAdd(context *gin.Context, batch []*tacqdd.TacqDd) (bool, error)
	BatchUpdate(context *gin.Context, batch []*tacqdd.TacqDd) (bool, error)
	BatchUpdatePrefix(context *gin.Context, list []tacqdd.TacqDd) (bool, error)
	UpdatePrefix(context *gin.Context, list []tacqdd.TacqDd) (int, error)
	CascadeDelete(context *gin.Context, mrid string, noInt32 int32) (bool, error)
	GetListLeftLike(context *gin.Context, mrid string) ([]*tacqdd.TacqDd, error)
	Page(context *gin.Context, list []*string, page *int64, rows *int64, keyword string) ([]tacqdd.TacqDd, int64, error)
	ListByRtuIds(context *gin.Context, list []*string, keyword string) ([]tacqdd.TacqDd, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqdd.TacqDd) (string, error)
	GetListByRtu(context *gin.Context, mrid string, noInt32 int32) ([]tacqdd.TacqDd, error)
	Count(context *gin.Context) (int64, error)
	NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqdd.TacqDd, int64, error)
}

type AcqRtuRepository interface {
	GetOneById(context *gin.Context, mrid string) (*tacqrtu.TacqRtu, error)
	List(context *gin.Context) ([]*tacqrtu.TacqRtu, error)
	ListExcept12(context *gin.Context, list []string, keyword string) ([]tacqrtu.TacqRtu, error)
	AddRtu(c *gin.Context, rtu *tacqrtu.TacqRtu) (bool, error)
	GetRTUGroup(context *gin.Context) ([]*acq.AcqGroupDTO, error)
	BatchAddRtu(context *gin.Context, rtus []*tacqrtu.TacqRtu) (bool, error)
	UpdateRtu(context *gin.Context, t *tacqrtu.TacqRtu) (bool, error)
	RemoveById(context *gin.Context, id string) (bool, error)
	ListExceptChildren(context *gin.Context, list []int32, keyword string) ([]*tacqrtu.TacqRtu, error)
	Count(context *gin.Context) (int64, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqrtu.TacqRtu) (bool, error)
	Page(context *gin.Context, dto acq.AcqRTUPageDTO) ([]*tacqrtu.TacqRtu, int64, error)
	ListByType(context *gin.Context, typeTmp int32) ([]*tacqrtu.TacqRtu, error)
	ListByParentIds(context *gin.Context, list []string) ([]*tacqrtu.TacqRtu, error)
	ListByIds(context *gin.Context, list []string) ([]*tacqrtu.TacqRtu, error)
	CountByMaster(context *gin.Context, id string) (int64, error)
}
type AcqProtocolRepository interface {
	GetOneById(c *gin.Context, temp string) (*tacqprotocol.TacqProtocol, error)
	NextId(context *gin.Context) (int32, error)
	Add(context *gin.Context, protocol *tacqprotocol.TacqProtocol) (bool, error)
	Update(context *gin.Context, protocol *tacqprotocol.TacqProtocol) (bool, error)
	Delete(context *gin.Context, id int32) (bool, error)
	QueryById(context *gin.Context, id int32) (*tacqprotocol.TacqProtocol, error)
	List(context *gin.Context) ([]*tacqprotocol.TacqProtocol, error)
	Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*tacqprotocol.TacqProtocol, int64, error)
}

type AcqNodeRepository interface {
	Add(context *gin.Context, node tacqnode.TacqNode) (bool, error)
	Update(context *gin.Context, node tacqnode.TacqNode) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tacqnode.TacqNode, error)
	Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]*tacqnode.TacqNode, int64, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqnode.TacqNode) (bool, error)
}
type AcqCchRepository interface {
	AddChannel(c *gin.Context, channel *tacqcch.TacqCch) (bool, error)
	Add(context *gin.Context, channel tacqcch.TacqCch) (bool, error)
	Update(context *gin.Context, channel tacqcch.TacqCch) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	ListChannelView(context *gin.Context) ([]*acq.ChannelExcelVo, error)
	Count(context *gin.Context) (int64, error)
	Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*acq.ChannelPageVo, int64, error)
	ListByIds(context *gin.Context, mrid []string) ([]*tacqcch.TacqCch, error)
	BatchCreateOrUpdate(context *gin.Context, list []tacqcch.TacqCch) (bool, error)
	NoPageAcqInfo(context *gin.Context, dto acq.AcqDTO) ([]*acq.AcqOnlineVO, error)
	ListAll(context *gin.Context) ([]*tacqcch.TacqCch, error)
}
type AcqSysTableRepository interface {
	GetById(context *gin.Context, name string) (*tacqsystable.TSysTable, error)
	Publish(context *gin.Context, name string) error
	PublishAll(context *gin.Context) (bool, error)
	Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*tacqsystable.TSysTable, int64, error)
	AssignRelease(context *gin.Context, names []string) (bool, error)
}

type AcqTransmitRtuRepository interface {
	Add(context *gin.Context, rtu tacqtransmitrtu.TAcqTransmitRtu) (bool, error)
	Update(context *gin.Context, dto acq.UpdateTransmitRtuDTO) (bool, error)
	List(context *gin.Context) ([]*tacqtransmitrtu.TAcqTransmitRtu, error)
	Count(context *gin.Context) (int64, error)
	Page(context *gin.Context, dto acq.AcqRTUPageDTO) ([]*tacqtransmitrtu.TAcqTransmitRtu, int64, error)
	Delete(context *gin.Context, mrid string, master string) (bool, error)
}

type AcqTransmitCchRepository interface {
	Add(context *gin.Context, channel tacqtransmitchannel.TTransmitCch) (bool, error)
	Update(context *gin.Context, channel tacqtransmitchannel.TTransmitCch) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	FindByMrid(context *gin.Context, mrid string) (*tacqtransmitchannel.TTransmitCch, error)
	ListChannelView(context *gin.Context) ([]*acq.ChannelExcelVO, error)
	Count(context *gin.Context) (int64, error)
	UnConnectList(context *gin.Context, mrid string, keyword string) ([]*tacqtransmitchannel.TTransmitCch, error)
	Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*acq.ChannelPageVo, int64, error)
}

type AcqTransmitProtocolRepository interface {
	NextId(context *gin.Context) (int, error)
	Add(context *gin.Context, protocol tacqtransmitprotocol.TTransmitProtocol) (bool, error)
	Update(context *gin.Context, protocol tacqtransmitprotocol.TTransmitProtocol) (bool, error)
	Delete(context *gin.Context, idInt int) (bool, error)
	BatchDelete(context *gin.Context, listInt []int) (bool, error)
	QueryById(context *gin.Context, idInt int) (*tacqtransmitprotocol.TTransmitProtocol, error)
	List(context *gin.Context) ([]*tacqtransmitprotocol.TTransmitProtocol, error)
	Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]*tacqtransmitprotocol.TTransmitProtocol, int64, error)
}

type AcqTransmitYxRepository interface {
	BatchInsert(context *gin.Context, list []*tacqtransmityx.TAcqTransmitYx) (bool, error)
	Update(context *gin.Context, t *tacqtransmityx.TAcqTransmitYx) (bool, error)
	Delete(context *gin.Context, dto *acq.DeleteTransmitByIdDTO) (bool, error)
	Page(context *gin.Context, dto *acq.TransmitPointPageDTO) ([]*acq.PointPageVo, int64, error)
	GetMaxPointNoByRtuId(context *gin.Context, mrid string) (int, error)
	GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error)
	BatchInsertOrSave(context *gin.Context, list []*tacqtransmityx.TAcqTransmitYx) (bool, error)
}
type AcqTransmitYkRepository interface {
	BatchInsert(context *gin.Context, list []*tacqtransmityk.TAcqTransmitYk) (bool, error)
	Update(context *gin.Context, t *tacqtransmityk.TAcqTransmitYk) (bool, error)
	Delete(context *gin.Context, dto *acq.DeleteTransmitByIdDTO) (bool, error)
	Page(context *gin.Context, dto *acq.TransmitPointPageDTO) ([]*acq.PointPageVo, int64, error)
	GetMaxPointNoByRtuId(context *gin.Context, mrid string) (int, error)
	GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error)
	BatchInsertOrSave(context *gin.Context, list []*tacqtransmityk.TAcqTransmitYk) (bool, error)
}
type AcqTransmitYcRepository interface {
	BatchInsert(context *gin.Context, list []*tacqtransmityc.TAcqTransmitYc) (bool, error)
	Update(context *gin.Context, t *tacqtransmityc.TAcqTransmitYc) (bool, error)
	Delete(context *gin.Context, dto *acq.DeleteTransmitByIdDTO) (bool, error)
	Page(context *gin.Context, dto *acq.TransmitPointPageDTO) ([]*acq.PointPageVo, int64, error)
	GetMaxPointNoByRtuId(context *gin.Context, mrid string) (int, error)
	GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error)
	BatchInsertOrSave(context *gin.Context, list []*tacqtransmityc.TAcqTransmitYc) (bool, error)
}
type AcqTransmitSetRepository interface {
	BatchInsert(context *gin.Context, list []*tacqtransmitset.TAcqTransmitSet) (bool, error)
	Update(context *gin.Context, t *tacqtransmitset.TAcqTransmitSet) (bool, error)
	Delete(context *gin.Context, dto *acq.DeleteTransmitByIdDTO) (bool, error)
	Page(context *gin.Context, dto *acq.TransmitPointPageDTO) ([]*acq.PointPageVo, int64, error)
	GetMaxPointNoByRtuId(context *gin.Context, mrid string) (int, error)
	GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error)
	BatchInsertOrSave(context *gin.Context, list []*tacqtransmitset.TAcqTransmitSet) (bool, error)
}
type AcqTransmitDdRepository interface {
	BatchInsert(context *gin.Context, list []*tacqtransmitdd.TAcqTransmitDd) (bool, error)
	Update(context *gin.Context, t *tacqtransmitdd.TAcqTransmitDd) (bool, error)
	Delete(context *gin.Context, dto *acq.DeleteTransmitByIdDTO) (bool, error)
	Page(context *gin.Context, dto *acq.TransmitPointPageDTO) ([]*acq.PointPageVo, int64, error)
	GetMaxPointNoByRtuId(context *gin.Context, mrid string) (int, error)
	GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error)
	BatchInsertOrSave(context *gin.Context, list []*tacqtransmitdd.TAcqTransmitDd) (bool, error)
}
