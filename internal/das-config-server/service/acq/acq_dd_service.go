package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqdd"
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

type acqDdService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqDdRepository
}

func newAcqDdService(srv srv_interface.Service) srv_interface.AcqDdService {
	return &acqDdService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqDdRepository(),
	}
}

func (s acqDdService) NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error) {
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

func (s acqDdService) CascadeDeleteByRtuId(context *gin.Context, id string) (bool, error) {
	res, err := s.repo.ListByRtuIds(context, []*string{&id}, "")
	if err != nil {
		return false, err
	}
	if len(res) == 0 {
		return true, nil
	}
	var mridList []string
	for _, acqDd := range res {
		mridList = append(mridList, acqDd.Mrid)
	}
	return s.BatchDeleteByIds(context, mridList)
}

func (s acqDdService) UpdateAcqDd(context *gin.Context, point acq.AcqPoint) (bool, error) {
	acqDd := &tacqdd.TacqDd{}
	acqHave, _ := s.repo.GetOneById(context, point.Mrid)
	if acqHave == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "点不存在")
	}
	acqDd.Mrid = point.Mrid
	acqDd.Name = point.Name
	acqDd.Description = point.Description
	acqDd.Prefix = &point.Prefix
	acqDd.RtuMrid = acqHave.RtuMrid
	acqDd.PointNo = acqHave.PointNo
	acqDd.TransmitFlag = acqHave.TransmitFlag
	return s.repo.Update(context, *acqDd)
}

func (s acqDdService) BatchDeleteAcqDd(context *gin.Context, list []string) (bool, error) {
	res, err := s.repo.BatchDeleteAcqDd(context, list)
	if err != nil && res {
		s.dasConfigSrv.AcqService().BaseAcqService().SetSaveOrUpdateTmpRedis(context, list, scada_api.DEL.GetOperation(), acq.AcqDD.Key(), acq.AcqTableDD.TableName())
	}
	return res, err
}

func (s acqDdService) NextPointNo(context *gin.Context, mrid string) (int32, error) {
	res, err := s.repo.NextPointNo(context, mrid)
	if err != nil {
		return 0, err
	}
	return res + 1, nil
}

func (s acqDdService) Add(context *gin.Context, dd tacqdd.TacqDd) (bool, error) {
	res, err := s.dasConfigSrv.AcqStore().AcqRtuRepository().GetOneById(context, dd.RtuMrid)
	if err != nil || res == nil {
		return false, errors.New("rtu不存在")
	}
	//这一步不知道是干嘛的，感觉得注掉
	dd.Mrid = dd.RtuMrid + "_" + utils.Int32ToString(dd.PointNo)
	resAdd, err := s.repo.Add(context, dd)
	if err != nil {
		return false, err
	}
	if resAdd {
		s.dasConfigSrv.AcqService().BaseAcqService().SetStringSaveOrUpdateTmpRedis(context, dd.Mrid, scada_api.ADD.GetOperation(), acq.AcqDD.Key(), acq.AcqTableDD.TableName())
	}
	return resAdd, err
}

func (s acqDdService) BatchAdd(context *gin.Context, point acq.BatchAcqPoint) (bool, error) {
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
	// 提取所有传入的PointNo并标记为占用
	for _, ap := range point.AcqPointList {
		if ap.PointNo > 0 {
			if ap.PointNo >= nextPointNo {
				nextPointNo = ap.PointNo + 1
			}
		}
	}
	// 构建存在的yxMap
	setMap := make(map[string]*tacqdd.TacqDd)
	if len(mridList) > 0 {
		existList, err := s.dasConfigSrv.AcqStore().AcqDdRepository().ListByMrids(context, mridList)
		if err != nil {
			return false, err
		}
		for _, dd := range existList {
			setMap[dd.Mrid] = dd
		}
	}
	// 5. 先收集所有传入的PointNo，避免后续被自增序列占用
	// 保证自增种子是最大的，避免重复
	// 提取所有传入的PointNo并标记为占用
	for _, ap := range point.AcqPointList {
		if ap.PointNo > 0 {
			if ap.PointNo >= nextPointNo {
				nextPointNo = ap.PointNo + 1
			}
		}
	}
	// 5. 拆分 新增 / 更新
	var toInsert []*tacqdd.TacqDd
	var toUpdate []*tacqdd.TacqDd

	for _, ap := range point.AcqPointList {
		if ap.Mrid == "" {
			continue
		}

		// 复制属性
		acqDd := &tacqdd.TacqDd{}
		acqDd.Mrid = ap.Mrid
		acqDd.RtuMrid = point.RtuMrid
		acqDd.Name = ap.Name
		acqDd.Description = ap.Description
		acqDd.Prefix = &ap.Prefix
		acqDd.TransmitFlag = 1 // 默认1

		// 判断是更新还是新增
		if exist, ok := setMap[ap.Mrid]; ok {
			// 更新：保留原有pointNo
			acqDd.PointNo = exist.PointNo
			toUpdate = append(toUpdate, acqDd)
		} else {
			// 新增：使用传入pointNo 或 自增序号
			if ap.PointNo > 0 {
				acqDd.PointNo = ap.PointNo
			} else {
				acqDd.PointNo = nextPointNo
				nextPointNo++
			}
			toInsert = append(toInsert, acqDd)
		}
	}

	// 6. 分批插入（每批500）
	insertSuccess := 0
	if len(toInsert) > 0 {
		batches := s.splitBatch(toInsert, 500)
		for _, batch := range batches {
			if _, err := s.dasConfigSrv.AcqStore().AcqDdRepository().BatchAdd(context, batch); err == nil {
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
			if _, err := s.dasConfigSrv.AcqStore().AcqDdRepository().BatchUpdate(context, batch); err == nil {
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
func (s *acqDdService) splitBatch(list []*tacqdd.TacqDd, batchSize int) [][]*tacqdd.TacqDd {
	var batches [][]*tacqdd.TacqDd
	for batchSize < len(list) {
		list, batches = list[batchSize:], append(batches, list[0:batchSize:batchSize])
	}
	return append(batches, list)
}

// updateRedisCache 更新Redis缓存（对应Java updateRedisCache）
func (s *acqDdService) updateRedisCache(context *gin.Context, list []*tacqdd.TacqDd, op string) {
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
			acq.AcqDD.Key(),            // 遥信redis前缀
			acq.AcqTableDD.TableName(), // 遥信表名
		)
	}()
}

func (s acqDdService) Update(context *gin.Context, dd tacqdd.TacqDd) (bool, error) {
	res, err := s.repo.Update(context, dd)
	if err != nil {
		return false, err
	}
	if res {
		s.dasConfigSrv.AcqService().BaseAcqService().SetStringSaveOrUpdateTmpRedis(context, dd.Mrid, scada_api.EDIT.GetOperation(), acq.AcqDD.Key(), acq.AcqTableDD.TableName())
	}
	return res, nil
}

func (s acqDdService) BatchUpdatePrefix(context *gin.Context, list []tacqdd.TacqDd) (bool, error) {
	return s.repo.BatchUpdatePrefix(context, list)
}

func (s acqDdService) UpdatePrefix(context *gin.Context, list []tacqdd.TacqDd) (int, error) {
	return s.repo.UpdatePrefix(context, list)
}

func (s acqDdService) ReplacePrefixAndName(context *gin.Context, list []acq.ReplaceAcqDTO) (int, error) {
	if len(list) == 0 {
		return 0, nil
	}

	var acqList []*tacqdd.TacqDd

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

func (s acqDdService) CascadeDelete(context *gin.Context, mrid string, noInt32 int32) (bool, error) {
	res, err := s.repo.GetListByRtu(context, mrid, noInt32)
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

func (s acqDdService) BatchDelete(context *gin.Context, dtos []acq.AcqPointKeyDTO) (bool, error) {
	for _, dto := range dtos {
		res, err := s.CascadeDelete(context, dto.RtuMrid, dto.PointNo)
		if err != nil || !res {
			return false, err
		}
	}
	return true, nil
}

func (s acqDdService) BatchDeleteByIds(context *gin.Context, list []string) (bool, error) {
	return s.repo.BatchDeleteAcqDd(context, list)
}

func (s acqDdService) BatchDeleteByEquipment(context *gin.Context, mrid string) (bool, error) {
	acqDds, _ := s.repo.GetListLeftLike(context, mrid)
	if len(acqDds) == 0 {
		return true, nil
	}
	mridList := make([]string, 0, len(acqDds))
	for _, acqDd := range acqDds {
		mridList = append(mridList, acqDd.Mrid)
	}
	res, err := s.BatchDeleteByIds(context, mridList)
	if err != nil {
		return false, err
	}
	if res {
		s.dasConfigSrv.AcqService().BaseAcqService().SetSaveOrUpdateTmpRedis(context, mridList, scada_api.DEL.GetOperation(), acq.AcqDD.Key(), acq.AcqTableDD.TableName())
	}
	return res, nil
}
func (s acqDdService) Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqdd.TacqDd, int64, error) {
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
func (s acqDdService) ListByRtuIds(context *gin.Context, mrid []string, keyword string) ([]tacqdd.TacqDd, error) {
	if len(mrid) == 0 {
		return []tacqdd.TacqDd{}, errors.New("参数为空")
	}
	mridList := make([]*string, len(mrid))
	for i, m := range mrid {
		mridList[i] = &m
	}
	return s.repo.ListByRtuIds(context, mridList, keyword)
}
func (s acqDdService) BatchCreateOrUpdate(context *gin.Context, list []tacqdd.TacqDd) (string, error) {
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
	s.dasConfigSrv.AcqService().BaseAcqService().SetSaveOrUpdateTmpRedis(context, mrids, scada_api.EDIT.GetOperation(), acq.AcqDD.Key(), acq.AcqTableDD.TableName())
	return res, nil
}
