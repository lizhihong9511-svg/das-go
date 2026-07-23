package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqset"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strings"
)

type acqSetService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqSetRepository
}

func newAcqSetService(srv srv_interface.Service) srv_interface.AcqSetService {
	return &acqSetService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqSetRepository(),
	}
}

func (s acqSetService) NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error) {
	res, total, err := s.repo.NoTransmitPage(context, dto)
	if err != nil {
		return common.PageVO{}, err
	}
	return common.PageVO{
		Current: *dto.Page,
		Pages:   total,
		Records: res,
		Size:    *dto.Rows,
		Total:   total,
	}, err
}

func (s acqSetService) CascadeDeleteByRtuId(context *gin.Context, id string) (bool, error) {
	res, err := s.repo.ListByRtuIds(context, []*string{&id}, "")
	if err != nil {
		return false, err
	}
	if len(res) == 0 {
		return true, nil
	}
	var mridList []string
	for _, acqSet := range res {
		mridList = append(mridList, acqSet.Mrid)
	}
	return s.BatchDeleteByIds(context, mridList)
}

func (s acqSetService) UpdateAcqSet(context *gin.Context, point acq.AcqPoint) (bool, error) {
	acqSet := &tacqset.TacqSet{}
	acqHave, _ := s.repo.GetOneById(context, point.Mrid)
	if acqHave == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "点不存在")
	}
	acqSet.Mrid = point.Mrid
	acqSet.Name = point.Name
	acqSet.Description = point.Description
	acqSet.Prefix = &point.Prefix
	acqSet.RtuMrid = acqHave.RtuMrid
	acqSet.PointNo = acqHave.PointNo
	acqSet.TransmitFlag = acqHave.TransmitFlag
	return s.repo.Update(context, *acqSet)

}

func (s acqSetService) BatchUpdatePrefix(context *gin.Context, points []tacqset.TacqSet) (bool, error) {
	return s.repo.BatchUpdatePrefix(context, points)
}

func (s acqSetService) BatchDeleteAcqSet(context *gin.Context, list []string) (bool, error) {
	res, err := s.repo.BatchDeleteAcqSet(context, list)
	if err != nil && res {
		s.dasConfigSrv.AcqService().BaseAcqService().SetSaveOrUpdateTmpRedis(context, list, scada_api.DEL.GetOperation(), acq.AcqSET.Key(), acq.AcqTableSET.TableName())
	}
	return res, err
}
func (s acqSetService) NextPointNo(context *gin.Context, rtuMrid string) (int32, error) {
	res, err := s.repo.NextPointNo(context, rtuMrid)
	if err != nil {
		return 0, err
	}
	return res + 1, nil
}
func (s acqSetService) Add(context *gin.Context, set tacqset.TacqSet) (bool, error) {
	res, err := s.dasConfigSrv.AcqStore().AcqRtuRepository().GetOneById(context, set.RtuMrid)
	if err != nil || res == nil {
		return false, errors.New("rtu不存在")
	}
	//这一步不知道是干嘛的，感觉得注掉
	set.Mrid = set.RtuMrid + "_" + utils.Int32ToString(set.PointNo)
	resAdd, err := s.repo.Add(context, set)
	if err != nil {
		return false, err
	}
	if resAdd {
		s.dasConfigSrv.AcqService().BaseAcqService().SetStringSaveOrUpdateTmpRedis(context, set.Mrid, scada_api.ADD.GetOperation(), acq.AcqSET.Key(), acq.AcqTableSET.TableName())
	}
	return resAdd, err
}
func (s acqSetService) BatchAdd(context *gin.Context, point acq.BatchAcqPoint) (bool, error) {
	if point.AcqPointList == nil || len(point.AcqPointList) == 0 {
		return true, errors.New("点列表为空")
	}
	rtu, err := s.dasConfigSrv.AcqStore().AcqRtuRepository().GetOneById(context, point.RtuMrid)
	if err != nil || rtu == nil {
		return false, errors.New("rtu不存在")
	}

	// 3. 获取下一个可用点序号
	nextPointNo, err := s.NextPointNo(context, point.RtuMrid)
	if err != nil {
		return false, err
	}

	// 4. 提取所有mrid，批量查询已存在数据
	var mridList []string
	for _, p := range point.AcqPointList {
		if p.Mrid != "" {
			mridList = append(mridList, p.Mrid)
		}
	}

	// 构建存在的yxMap
	setMap := make(map[string]*tacqset.TacqSet)
	if len(mridList) > 0 {
		existList, err := s.dasConfigSrv.AcqStore().AcqSetRepository().ListByMrids(context, mridList)
		if err != nil {
			return false, err
		}
		for _, set := range existList {
			setMap[set.Mrid] = set
		}
	}
	for _, exist := range setMap {
		if exist.PointNo >= nextPointNo {
			nextPointNo = exist.PointNo + 1
		}
	}
	// 提取所有传入的PointNo并标记为占用
	for _, ap := range point.AcqPointList {
		if ap.PointNo > 0 {
			if ap.PointNo >= nextPointNo {
				nextPointNo = ap.PointNo + 1
			}
		}
	}
	// 5. 拆分 新增 / 更新
	var toInsert []*tacqset.TacqSet
	var toUpdate []*tacqset.TacqSet

	for _, ap := range point.AcqPointList {
		if ap.Mrid == "" {
			continue
		}

		// 复制属性
		acqSet := &tacqset.TacqSet{}
		acqSet.Mrid = ap.Mrid
		acqSet.RtuMrid = point.RtuMrid
		acqSet.Name = ap.Name
		acqSet.Description = ap.Description
		acqSet.Prefix = &ap.Prefix
		acqSet.TransmitFlag = 1 // 默认1

		// 判断是更新还是新增
		if exist, ok := setMap[ap.Mrid]; ok {
			// 更新：保留原有pointNo
			acqSet.PointNo = exist.PointNo
			toUpdate = append(toUpdate, acqSet)
		} else {
			// 新增：使用传入pointNo 或 自增序号
			if ap.PointNo > 0 {
				acqSet.PointNo = ap.PointNo
			} else {
				acqSet.PointNo = nextPointNo
				nextPointNo++
			}
			toInsert = append(toInsert, acqSet)
		}
	}

	// 6. 分批插入（每批500）
	insertSuccess := 0
	if len(toInsert) > 0 {
		batches := s.splitBatch(toInsert, 500)
		for _, batch := range batches {
			if _, err := s.dasConfigSrv.AcqStore().AcqSetRepository().BatchAdd(context, batch); err == nil {
				insertSuccess += len(batch)
				s.updateRedisCache(context, batch, scada_api.ADD.GetOperation())
			}
		}
	}

	// 7. 分批更新（每批500）
	updateSuccess := 0
	if len(toUpdate) > 0 {
		batches := s.splitBatch(toUpdate, 500)
		for _, batch := range batches {
			if _, err := s.dasConfigSrv.AcqStore().AcqSetRepository().BatchUpdate(context, batch); err == nil {
				updateSuccess += len(batch)
				s.updateRedisCache(context, batch, scada_api.EDIT.GetOperation())
			}
		}
	}

	// 8. 最终校验
	total := insertSuccess + updateSuccess
	if total == len(point.AcqPointList) {
		return true, nil
	}
	return false, errors.New("部分遥测点添加失败")
}

// splitBatch 分批工具函数
func (s *acqSetService) splitBatch(list []*tacqset.TacqSet, batchSize int) [][]*tacqset.TacqSet {
	var batches [][]*tacqset.TacqSet
	for batchSize < len(list) {
		list, batches = list[batchSize:], append(batches, list[0:batchSize:batchSize])
	}
	return append(batches, list)
}

// updateRedisCache 更新Redis缓存（对应Java updateRedisCache）
func (s *acqSetService) updateRedisCache(context *gin.Context, list []*tacqset.TacqSet, op string) {
	// 你自己的Redis缓存逻辑
	// 1. 提取所有 mrid
	var mrids []string
	for _, item := range list {
		mrids = append(mrids, item.Mrid)
	}

	// 2. 异步提交线程池执行（不阻塞主线程）
	go func() {
		defer func() {
			if err := recover(); err != nil {
				log.Warn("遥测点Redis同步异常", zap.Any("error", err))
			}
		}()

		// 3. 调用基础服务更新Redis
		s.dasConfigSrv.AcqService().BaseAcqService().SetSaveOrUpdateTmpRedis(context,
			mrids,
			op,
			acq.AcqSET.Key(),            // 遥信redis前缀
			acq.AcqTableSET.TableName(), // 遥信表名
		)
	}()
}
func (s acqSetService) Update(context *gin.Context, set tacqset.TacqSet) (bool, error) {
	res, err := s.repo.Update(context, set)
	if err != nil {
		return false, err
	}
	if res {
		s.dasConfigSrv.AcqService().BaseAcqService().SetStringSaveOrUpdateTmpRedis(context, set.Mrid, scada_api.EDIT.GetOperation(), acq.AcqSET.Key(), acq.AcqTableSET.TableName())
	}
	return res, nil
}

func (s acqSetService) UpdatePrefix(context *gin.Context, list []tacqset.TacqSet) (int, error) {
	return s.repo.UpdatePrefix(context, list)
}
func (s acqSetService) ReplacePrefixAndName(context *gin.Context, list []acq.ReplaceAcqDTO) (int, error) {
	if len(list) == 0 {
		return 0, nil
	}

	var acqList []*tacqset.TacqSet

	for _, dto := range list {
		acq, err := s.repo.GetOneById(context, dto.Mrid)
		if err != nil {
			continue
		}
		if dto.ReplaceType {
			// 替换模式 - 替换字段中的特定文本
			if dto.PrefixBefore != "" || dto.PrefixAfter != "" {
				// 处理 *string 类型的 Prefix 字段
				if acq.Prefix != nil {
					newPrefix := strings.Replace(*acq.Prefix, dto.PrefixBefore, dto.PrefixAfter, -1)
					acq.Prefix = &newPrefix
				}
			}
			if dto.NameBefore != "" || dto.NameAfter != "" {
				acq.Name = strings.Replace(acq.Name, dto.NameBefore, dto.NameAfter, -1)
			}
			if dto.DescriptionBefore != "" || dto.DescriptionAfter != "" {
				acq.Description = strings.Replace(acq.Description, dto.DescriptionBefore, dto.DescriptionAfter, -1)
			}
		} else {
			// 覆盖模式 - 当字段值匹配时才替换
			if dto.PrefixBefore != "" && dto.PrefixAfter != "" && acq.Prefix != nil && *acq.Prefix == dto.PrefixBefore {
				acq.Prefix = &dto.PrefixAfter
			}
			if dto.NameBefore != "" && dto.NameAfter != "" && acq.Name == dto.NameBefore {
				acq.Name = dto.NameAfter
			}
			if dto.DescriptionBefore != "" && dto.DescriptionAfter != "" && acq.Description == dto.DescriptionBefore {
				acq.Description = dto.DescriptionAfter
			}
		}

		acqList = append(acqList, acq)
	}

	if len(acqList) > 0 {
		// 批量更新
		_, err := s.repo.BatchUpdate(context, acqList)
		if err != nil {
			return 0, err
		}
	}

	return len(acqList), nil
}
func (s acqSetService) CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error) {
	res, err := s.repo.GetListByRtu(context, mrid, no)
	if err != nil {
		return false, err
	}
	if len(res) == 0 {
		return true, nil
	}
	var mridList []string
	for _, acqSet := range res {
		mridList = append(mridList, acqSet.Mrid)
	}
	deleteRes, err := s.BatchDeleteByIds(context, mridList)
	if err != nil {
		return false, err
	}
	return deleteRes, nil
}
func (s acqSetService) BatchDelete(context *gin.Context, dtos []acq.AcqPointKeyDTO) (bool, error) {
	for _, dto := range dtos {
		res, err := s.CascadeDelete(context, dto.RtuMrid, dto.PointNo)
		if err != nil || !res {
			return false, err
		}
	}
	return true, nil
}

func (s acqSetService) BatchDeleteByIds(context *gin.Context, list []string) (bool, error) {
	return s.repo.BatchDeleteAcqSet(context, list)
}
func (s acqSetService) BatchDeleteByEquipment(context *gin.Context, mrid string) (bool, error) {
	acqSets, _ := s.repo.GetListLeftLike(context, mrid)
	if len(acqSets) == 0 {
		return true, nil
	}
	mridList := make([]string, 0, len(acqSets))
	for _, acqSet := range acqSets {
		mridList = append(mridList, acqSet.Mrid)
	}
	res, err := s.BatchDeleteByIds(context, mridList)
	if err != nil {
		return false, err
	}
	if res {
		s.dasConfigSrv.AcqService().BaseAcqService().SetSaveOrUpdateTmpRedis(context, mridList, scada_api.DEL.GetOperation(), acq.AcqSET.Key(), acq.AcqTableSET.TableName())
	}
	return res, nil
}
func (s acqSetService) Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqset.TacqSet, int64, error) {
	// 分割成字符串数组
	var idList []*string
	if dto.RtuMrids != "" {
		idLists := strings.Split(dto.RtuMrids, ",")
		idList = make([]*string, len(idLists))
		for i, id := range idLists {
			idList[i] = &id
		}
	}
	return s.repo.Page(context, idList, dto.Page, dto.Rows, dto.Keyword)
}
func (s acqSetService) ListByRtuIds(context *gin.Context, mrid []string, keyword string) ([]tacqset.TacqSet, error) {
	if len(mrid) == 0 {
		return []tacqset.TacqSet{}, errors.New("参数为空")
	}
	mridList := make([]*string, len(mrid))
	for i, m := range mrid {
		mridList[i] = &m
	}
	return s.repo.ListByRtuIds(context, mridList, keyword)
}
func (s acqSetService) BatchCreateOrUpdate(context *gin.Context, list []tacqset.TacqSet) (string, error) {
	if len(list) == 0 {
		return "表格列表为空！", nil
	}
	res, err := s.repo.BatchCreateOrUpdate(context, list)
	if err != nil {
		return "批量导入失败！", err
	}
	var mrids []string
	for _, item := range list {
		mrids = append(mrids, item.Mrid)
	}
	s.dasConfigSrv.AcqService().BaseAcqService().SetSaveOrUpdateTmpRedis(context, mrids, scada_api.EDIT.GetOperation(), acq.AcqSET.Key(), acq.AcqTableSET.TableName())
	return res, nil
}
