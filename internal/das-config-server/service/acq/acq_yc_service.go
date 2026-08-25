package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyc"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strconv"
	"strings"
)

type acqYcService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqYcRepository
	redisCli     *redis.Redis
}

func newAcqYcService(srv srv_interface.Service) srv_interface.AcqYcService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB4")
	return &acqYcService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqYcRepository(),
		redisCli:     redisCli,
	}
}

func (s acqYcService) NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error) {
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

func (s acqYcService) CascadeDeleteByRtuId(context *gin.Context, id string) (bool, error) {
	res, err := s.repo.ListByRtuIds(context, []*string{&id}, "")
	if err != nil {
		return false, err
	}
	if len(res) == 0 {
		return true, nil
	}
	var mridList []string
	for _, acqYc := range res {
		mridList = append(mridList, acqYc.Mrid)
	}
	return s.BatchDeleteByIds(context, mridList)
}

func (s acqYcService) NextPointNo(context *gin.Context, mrid string) (int32, error) {
	res, err := s.repo.NextPointNo(context, mrid)
	if err != nil {
		return 0, err
	}
	return res + 1, nil
}

func (s acqYcService) Add(context *gin.Context, yc tacqyc.TacqYc) (bool, error) {
	res, err := s.dasConfigSrv.AcqStore().AcqRtuRepository().GetOneById(context, yc.RtuMrid)
	if err != nil || res == nil {
		return false, errors.New("rtu不存在")
	}
	//这一步不知道是干嘛的，感觉得注掉
	yc.Mrid = yc.RtuMrid + "_" + utils.Int32ToString(yc.PointNo)
	resAdd, err := s.repo.Add(context, yc)
	if err != nil {
		return false, err
	}
	if resAdd {
		s.dasConfigSrv.AcqService().BaseAcqService().SetStringSaveOrUpdateTmpRedis(context, yc.Mrid, scada_api.ADD.GetOperation(), acq.AcqYC.Key(), acq.AcqTableYC.TableName())
	}
	return resAdd, err
}

func (s acqYcService) BatchAdd(context *gin.Context, point acq.BatchAcqPoint) (bool, error) {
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
	ycMap := make(map[string]*tacqyc.TacqYc)
	if len(mridList) > 0 {
		existList, err := s.dasConfigSrv.AcqStore().AcqYcRepository().ListByMrids(context, mridList)
		if err != nil {
			return false, err
		}
		for _, yc := range existList {
			ycMap[yc.Mrid] = yc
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
	var toInsert []*tacqyc.TacqYc
	var toUpdate []*tacqyc.TacqYc
	// 提取所有传入的PointNo并标记为占用
	for _, ap := range point.AcqPointList {
		if ap.PointNo > 0 {
			if ap.PointNo >= nextPointNo {
				nextPointNo = ap.PointNo + 1
			}
		}
	}
	for _, ap := range point.AcqPointList {
		if ap.Mrid == "" {
			continue
		}

		// 复制属性
		acqYc := &tacqyc.TacqYc{}
		acqYc.Mrid = ap.Mrid
		acqYc.RtuMrid = point.RtuMrid
		acqYc.Name = ap.Name
		acqYc.Description = ap.Description
		acqYc.Prefix = &ap.Prefix
		acqYc.TransmitFlag = 1 // 默认1

		// 判断是更新还是新增
		if exist, ok := ycMap[ap.Mrid]; ok {
			// 更新：保留原有pointNo
			acqYc.PointNo = exist.PointNo
			toUpdate = append(toUpdate, acqYc)
		} else {
			// 新增：优先使用传入的pointNo
			if ap.PointNo > 0 {
				// 使用传入的PointNo
				acqYc.PointNo = ap.PointNo
			} else {
				// 使用自增序号
				acqYc.PointNo = nextPointNo
				// 更新nextPointNo，确保下次使用下一个序号
				nextPointNo++
			}
			toInsert = append(toInsert, acqYc)
		}
	}

	// 6. 分批插入（每批500）
	insertSuccess := 0
	if len(toInsert) > 0 {
		batches := s.splitBatch(toInsert, 500)
		for _, batch := range batches {
			if _, err := s.dasConfigSrv.AcqStore().AcqYcRepository().BatchAdd(context, batch); err == nil {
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
			if _, err := s.dasConfigSrv.AcqStore().AcqYcRepository().BatchUpdate(context, batch); err == nil {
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
func (s *acqYcService) splitBatch(list []*tacqyc.TacqYc, batchSize int) [][]*tacqyc.TacqYc {
	var batches [][]*tacqyc.TacqYc
	for batchSize < len(list) {
		list, batches = list[batchSize:], append(batches, list[0:batchSize:batchSize])
	}
	return append(batches, list)
}

// updateRedisCache 更新Redis缓存（对应Java updateRedisCache）
func (s *acqYcService) updateRedisCache(context *gin.Context, list []*tacqyc.TacqYc, op string) {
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
			acq.AcqYC.Key(),            // 遥信redis前缀
			acq.AcqTableYC.TableName(), // 遥信表名
		)
	}()
}

func (s acqYcService) Update(context *gin.Context, yc tacqyc.TacqYc) (bool, error) {
	res, err := s.repo.Update(context, yc)
	if err != nil {
		return false, err
	}
	if res {
		s.dasConfigSrv.AcqService().BaseAcqService().SetStringSaveOrUpdateTmpRedis(context, yc.Mrid, scada_api.EDIT.GetOperation(), acq.AcqYC.Key(), acq.AcqTableYC.TableName())
	}
	return res, nil
}
func (s acqYcService) UpdateAcqYc(context *gin.Context, point acq.AcqPoint) (bool, error) {
	acqYc := &tacqyc.TacqYc{}
	acqHave, _ := s.repo.GetOneById(context, point.Mrid)
	if acqHave == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "点不存在")
	}
	acqYc.Mrid = point.Mrid
	acqYc.Name = point.Name
	acqYc.Description = point.Description
	acqYc.Prefix = &point.Prefix
	acqYc.RtuMrid = acqHave.RtuMrid
	acqYc.PointNo = acqHave.PointNo
	acqYc.TransmitFlag = acqHave.TransmitFlag
	return s.repo.Update(context, *acqYc)
}

func (s acqYcService) BatchUpdateListAcqPointPrefix(context *gin.Context, list []acq.AcqPoint) (bool, error) {
	res, err := s.repo.BatchUpdateListAcqPointPrefix(context, list)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s acqYcService) BatchUpdatePrefix(context *gin.Context, list []tacqyc.TacqYc) (bool, error) {
	return s.repo.BatchUpdatePrefix(context, list)
}

func (s acqYcService) UpdatePrefix(context *gin.Context, list []tacqyc.TacqYc) (int, error) {
	return s.repo.UpdatePrefix(context, list)
}
func (s acqYcService) CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error) {
	res, err := s.repo.GetListByRtu(context, mrid, no)
	if err != nil {
		return false, err
	}
	if len(res) == 0 {
		return true, nil
	}
	var mridList []string
	for _, acqYc := range res {
		mridList = append(mridList, acqYc.Mrid)
	}
	deleteRes, err := s.BatchDeleteByIds(context, mridList)
	if err != nil {
		return false, err
	}
	return deleteRes, nil
}
func (s acqYcService) BatchDelete(context *gin.Context, dtos []acq.AcqPointKeyDTO) (bool, error) {
	for _, dto := range dtos {
		res, err := s.CascadeDelete(context, dto.RtuMrid, dto.PointNo)
		if err != nil || !res {
			return false, err
		}
	}
	return true, nil
}
func (s acqYcService) BatchDeleteByIds(context *gin.Context, list []string) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}
	res, err := s.repo.BatchDeleteByIds(context, list)
	if err != nil {
		return false, err
	}
	if res {
		s.dasConfigSrv.AcqService().BaseAcqService().SetDelTmpRedis(context, list, acq.AcqYC.Key(), acq.AcqTableYC.TableName())
	}
	return res, nil
}

func (s acqYcService) BatchDeleteByEquipment(context *gin.Context, mrid string) (bool, error) {
	acqYcs, _ := s.repo.GetListLeftLike(context, mrid)
	if len(acqYcs) == 0 {
		return true, nil
	}
	mridList := make([]string, 0, len(acqYcs))
	for _, acqYc := range acqYcs {
		mridList = append(mridList, acqYc.Mrid)
	}
	return s.BatchDeleteByIds(context, mridList)
}
func (s acqYcService) Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyc.TacqYc, int64, error) {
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
func (s acqYcService) PageDt(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]acq.AcqVO, int64, error) {
	var idList []*string
	if dto.RtuMrids != "" {
		idLists := strings.Split(dto.RtuMrids, ",")
		idList = make([]*string, len(idLists))
		for i, id := range idLists {
			idList[i] = &id
		}
	}
	res, total, err := s.repo.Page(context, idList, dto.Page, dto.Rows, dto.Keyword)
	if err != nil {
		return nil, 0, err
	}

	// 3. 查询所有RTU，构建 mrid -> name 映射
	rtuList, err := s.dasConfigSrv.AcqStore().AcqRtuRepository().List(context)
	if err != nil {
		return nil, 0, err
	}
	rtuMap := make(map[string]string)
	for _, rtu := range rtuList {
		rtuMap[rtu.Mrid] = rtu.Name
	}

	// 4. 转换 VO + 收集 mrid 用于查Redis
	var voList []acq.AcqVO
	var mrids []string
	for _, item := range res {
		vo := acq.AcqVO{}
		// 属性拷贝
		vo.Mrid = item.Mrid
		vo.RtuMrid = item.RtuMrid
		vo.PointNo = item.PointNo
		vo.Name = item.Name
		if item.Prefix != nil {
			vo.Prefix = *item.Prefix
		}
		vo.Description = item.Description
		// 设RTU名称
		vo.RtuName = rtuMap[item.RtuMrid]
		voList = append(voList, vo)
		mrids = append(mrids, item.Mrid)
	}

	// 5. 批量查询Redis实时数据
	if len(mrids) > 0 {
		var keySet []string
		for _, mrid := range mrids {
			keySet = append(keySet, "t_acq_yc_dt:"+mrid)
		}

		// 批量从Redis获取hash数据
		dataMap, _ := utils.HPipGetData2Map(context, s.redisCli.Client, keySet)
		if len(dataMap) > 0 {
			// 赋值实时数据
			for i := range voList {
				vo := &voList[i]
				key := "t_acq_yc_dt:" + vo.Mrid
				value, exists := dataMap[key]
				if !exists {
					continue
				}

				// 实时值
				vo.DtValue = value["value"]
				// 质量码
				vo.DtQuality = value["quality"]
				// 时间戳
				timeStamp := value["time_stamp"]
				timeStampInt, _ := strconv.ParseInt(timeStamp, 10, 64)
				vo.UpdateTime = timeStampInt
			}
		}
	}

	// 6. 返回 VO列表、总条数、总页数
	return voList, total, nil
}
func (s acqYcService) ListByRtuIds(context *gin.Context, mrid []string, keyword string) ([]tacqyc.TacqYc, error) {
	if len(mrid) == 0 {
		return []tacqyc.TacqYc{}, errors.New("参数为空")
	}
	mridList := make([]*string, len(mrid))
	for i, m := range mrid {
		mridList[i] = &m
	}
	return s.repo.ListByRtuIds(context, mridList, keyword)
}

func (s acqYcService) BatchCreateOrUpdate(context *gin.Context, list []tacqyc.TacqYc) (string, error) {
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
	s.dasConfigSrv.AcqService().BaseAcqService().SetSaveOrUpdateTmpRedis(context, mrids, scada_api.EDIT.GetOperation(), acq.AcqYC.Key(), acq.AcqTableYC.TableName())
	return res, nil
}
func (s acqYcService) ListDtByRtuIds(context *gin.Context, list []string, keyword string) ([]acq.AcqVO, error) {
	if len(list) == 0 {
		return []acq.AcqVO{}, errors.New("参数为空")
	}
	listMrid := make([]*string, len(list))
	for i, m := range list {
		listMrid[i] = &m
	}
	res, err := s.repo.ListByRtuIds(context, listMrid, keyword)
	if err != nil {
		return nil, err
	}
	// 3. 查询所有RTU，构建 mrid -> name 映射
	rtuList, err := s.dasConfigSrv.AcqStore().AcqRtuRepository().List(context)
	if err != nil {
		return nil, err
	}
	rtuMap := make(map[string]string)
	for _, rtu := range rtuList {
		rtuMap[rtu.Mrid] = rtu.Name
	}

	// 4. 转换 VO + 收集 mrid 用于查Redis
	var voList []acq.AcqVO
	var mrids []string
	for _, item := range res {
		vo := acq.AcqVO{}
		// 属性拷贝
		vo.Mrid = item.Mrid
		vo.RtuMrid = item.RtuMrid
		vo.PointNo = item.PointNo
		vo.Name = item.Name
		vo.Prefix = *item.Prefix
		vo.Description = item.Description
		// 设RTU名称
		vo.RtuName = rtuMap[item.RtuMrid]
		voList = append(voList, vo)
		mrids = append(mrids, item.Mrid)
	}

	// 5. 批量查询Redis实时数据
	if len(mrids) > 0 {
		var keySet []string
		for _, mrid := range mrids {
			keySet = append(keySet, "t_acq_yc_dt:"+mrid)
		}

		// 批量从Redis获取hash数据
		dataMap, _ := utils.HPipGetData2Map(context, s.redisCli.Client, keySet)
		if len(dataMap) > 0 {
			// 赋值实时数据
			for i := range voList {
				vo := &voList[i]
				key := "t_acq_yc_dt:" + vo.Mrid
				value, exists := dataMap[key]
				if !exists {
					continue
				}

				// 实时值
				vo.DtValue = value["value"]
				// 质量码
				vo.DtQuality = value["quality"]
				// 时间戳
				// 时间戳
				timeStamp := value["time_stamp"]
				timeStampInt, _ := strconv.ParseInt(timeStamp, 10, 64)
				vo.UpdateTime = timeStampInt
			}
		}
	}
	return voList, nil
}
func (s acqYcService) ReplacePrefixAndName(context *gin.Context, list []acq.ReplaceAcqDTO) (int, error) {
	if len(list) == 0 {
		return 0, nil
	}

	var acqList []*tacqyc.TacqYc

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
			if dto.PrefixBefore != "" && dto.PrefixAfter != "" && *acq.Prefix == dto.PrefixBefore {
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
