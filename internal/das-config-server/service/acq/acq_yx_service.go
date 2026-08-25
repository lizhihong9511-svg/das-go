package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyx"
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

type acqYxService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqYxRepository
	redisCli     *redis.Redis
}

func newAcqYxService(srv srv_interface.Service) srv_interface.AcqYxService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB4")
	return &acqYxService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqYxRepository(),
		redisCli:     redisCli,
	}
}

func (s *acqYxService) NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error) {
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

func (s *acqYxService) CascadeDeleteByRtuId(context *gin.Context, id string) (bool, error) {
	res, err := s.repo.ListByRtuIds(context, []string{id}, "")
	if err != nil {
		return false, err
	}
	if len(res) == 0 {
		return true, nil
	}
	var mridList []string
	for _, acqYx := range res {
		mridList = append(mridList, acqYx.Mrid)
	}
	return s.BatchDeleteByIds(context, mridList)
}

func (s *acqYxService) PageDt(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]acq.AcqVO, int64, error) {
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
			keySet = append(keySet, "t_acq_yx_dt:"+mrid)
		}

		// 批量从Redis获取hash数据
		dataMap, _ := utils.HPipGetData2Map(context, s.redisCli.Client, keySet)
		if len(dataMap) > 0 {
			// 赋值实时数据
			for i := range voList {
				vo := &voList[i]
				key := "t_acq_yx_dt:" + vo.Mrid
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

func (s *acqYxService) Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyx.TacqYx, int64, error) {
	// 分割成字符串数组
	var idList []*string
	if dto.RtuMrids != "" {
		idLists := strings.Split(dto.RtuMrids, ",") // 分割成字符串数组
		idList = make([]*string, len(idLists))
		for i, id := range idLists {
			idList[i] = &id
		}
	}
	return s.repo.Page(context, idList, dto.Page, dto.Rows, dto.Keyword)

}

func (s *acqYxService) BatchDeleteByEquipment(context *gin.Context, mrid string) (bool, error) {
	acqYxs, _ := s.repo.GetListLeftLike(context, mrid)
	if len(acqYxs) == 0 {
		return true, nil
	}
	mridList := make([]string, 0, len(acqYxs))
	for _, acqYx := range acqYxs {
		mridList = append(mridList, acqYx.Mrid)
	}
	return s.BatchDeleteByIds(context, mridList)
}

func (s *acqYxService) BatchDeleteByIds(context *gin.Context, list []string) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}
	res, err := s.repo.BatchDeleteByIds(context, list)
	if err != nil {
		return false, err
	}
	if res {
		s.dasConfigSrv.AcqService().BaseAcqService().SetDelTmpRedis(context, list, acq.AcqYX.Key(), acq.AcqTableYX.TableName())
	}
	return res, nil
}

func (s *acqYxService) BatchDelete(context *gin.Context, dtos []acq.AcqPointKeyDTO) (bool, error) {
	for _, dto := range dtos {
		res, err := s.CascadeDelete(context, dto.RtuMrid, dto.PointNo)
		if err != nil || !res {
			return false, err
		}
	}
	return true, nil
}

func (s *acqYxService) CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error) {
	res, err := s.repo.GetListByRtu(context, mrid, no)
	if err != nil {
		return false, err
	}
	if len(res) == 0 {
		return true, nil
	}
	var mridList []string
	for _, acqYx := range res {
		mridList = append(mridList, acqYx.Mrid)
	}
	deleteRes, err := s.BatchDeleteByIds(context, mridList)
	if err != nil {
		return false, err
	}
	return deleteRes, nil
}

func (s *acqYxService) UpdatePrefix(context *gin.Context, list []tacqyx.TacqYx) (int, error) {
	return s.repo.UpdatePrefix(context, list)
}

func (s *acqYxService) BatchUpdatePrefix(context *gin.Context, list []tacqyx.TacqYx) (bool, error) {
	return s.repo.BatchUpdatePrefix(context, list)
}

func (s *acqYxService) BatchUpdateListAcqPointPrefix(context *gin.Context, list []acq.AcqPoint) (bool, error) {
	res, err := s.repo.BatchUpdateListAcqPointPrefix(context, list)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *acqYxService) UpdateAcqYx(context *gin.Context, point acq.AcqPoint) (bool, error) {
	acqYx := &tacqyx.TacqYx{}
	acqHave, _ := s.repo.GetOneById(context, point.Mrid)
	if acqHave == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "点不存在")
	}
	acqYx.Mrid = point.Mrid
	acqYx.Name = point.Name
	acqYx.Description = point.Description
	acqYx.Prefix = &point.Prefix
	acqYx.RtuMrid = acqHave.RtuMrid
	acqYx.PointNo = acqHave.PointNo
	acqYx.TransmitFlag = acqHave.TransmitFlag
	return s.repo.Update(context, *acqYx)
}

func (s *acqYxService) NextPointNo(context *gin.Context, mrid string) (int32, error) {
	res, err := s.repo.NextPointNo(context, mrid)
	if err != nil {
		return 0, err
	}
	return res + 1, nil
}

func (s *acqYxService) Add(context *gin.Context, yx tacqyx.TacqYx) (bool, error) {
	res, err := s.dasConfigSrv.AcqStore().AcqRtuRepository().GetOneById(context, yx.RtuMrid)
	if err != nil || res == nil {
		return false, errors.New("rtu不存在")
	}
	//这一步不知道是干嘛的，感觉得注掉
	yx.Mrid = yx.RtuMrid + "_" + utils.Int32ToString(yx.PointNo)
	resAdd, err := s.repo.Add(context, yx)
	if err != nil {
		return false, err
	}
	if resAdd {
		s.dasConfigSrv.AcqService().BaseAcqService().SetStringSaveOrUpdateTmpRedis(context, yx.Mrid, scada_api.ADD.GetOperation(), acq.AcqYX.Key(), acq.AcqTableYX.TableName())
	}
	return resAdd, err
}

func (s *acqYxService) BatchAdd(context *gin.Context, point acq.BatchAcqPoint) (bool, error) {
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
	yxMap := make(map[string]*tacqyx.TacqYx)
	if len(mridList) > 0 {
		existList, err := s.dasConfigSrv.AcqStore().AcqYxRepository().ListByMrids(context, mridList)
		if err != nil {
			return false, err
		}
		for _, yx := range existList {
			yxMap[yx.Mrid] = yx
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
	var toInsert []*tacqyx.TacqYx
	var toUpdate []*tacqyx.TacqYx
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
		acqYx := &tacqyx.TacqYx{}
		acqYx.Mrid = ap.Mrid
		acqYx.RtuMrid = point.RtuMrid
		acqYx.Name = ap.Name
		acqYx.Description = ap.Description
		acqYx.Prefix = &ap.Prefix
		acqYx.TransmitFlag = 1 // 默认1

		// 判断是更新还是新增
		if exist, ok := yxMap[ap.Mrid]; ok {
			// 更新：保留原有pointNo
			acqYx.PointNo = exist.PointNo
			toUpdate = append(toUpdate, acqYx)
		} else {
			// 新增：使用传入pointNo 或 自增序号
			if ap.PointNo > 0 {
				acqYx.PointNo = ap.PointNo
			} else {
				acqYx.PointNo = nextPointNo
				nextPointNo++
			}
			toInsert = append(toInsert, acqYx)
		}
	}

	// 6. 分批插入（每批500）
	insertSuccess := 0
	if len(toInsert) > 0 {
		batches := s.splitBatch(toInsert, 500)
		for _, batch := range batches {
			if _, err := s.dasConfigSrv.AcqStore().AcqYxRepository().BatchAdd(context, batch); err == nil {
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
			if _, err := s.dasConfigSrv.AcqStore().AcqYxRepository().BatchUpdate(context, batch); err == nil {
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
func (s *acqYxService) splitBatch(list []*tacqyx.TacqYx, batchSize int) [][]*tacqyx.TacqYx {
	var batches [][]*tacqyx.TacqYx
	for batchSize < len(list) {
		list, batches = list[batchSize:], append(batches, list[0:batchSize:batchSize])
	}
	return append(batches, list)
}

// updateRedisCache 更新Redis缓存（对应Java updateRedisCache）
func (s *acqYxService) updateRedisCache(context *gin.Context, list []*tacqyx.TacqYx, op string) {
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
			acq.AcqYX.Key(),            // 遥信redis前缀
			acq.AcqTableYX.TableName(), // 遥信表名
		)
	}()
}

func (s *acqYxService) Update(context *gin.Context, yx tacqyx.TacqYx) (bool, error) {
	res, err := s.repo.Update(context, yx)
	if err != nil {
		return false, err
	}
	if res {
		s.dasConfigSrv.AcqService().BaseAcqService().SetStringSaveOrUpdateTmpRedis(context, yx.Mrid, scada_api.EDIT.GetOperation(), acq.AcqYX.Key(), acq.AcqTableYX.TableName())
	}
	return res, nil
}
func (s *acqYxService) ListByRtuId(context *gin.Context, mrid string) ([]tacqyx.TacqYx, error) {
	return s.repo.ListByRtuId(context, mrid)
}
func (s *acqYxService) BatchCreateOrUpdate(context *gin.Context, list []tacqyx.TacqYx) (string, error) {
	if len(list) == 0 {
		return "表格数据为空！", nil
	}
	res, err := s.repo.BatchCreateOrUpdate(context, list)
	if err != nil {
		return "批量导入失败！", err
	}
	var mrids []string
	for _, item := range list {
		mrids = append(mrids, item.Mrid)
	}
	s.dasConfigSrv.AcqService().BaseAcqService().SetSaveOrUpdateTmpRedis(context, mrids, scada_api.EDIT.GetOperation(), acq.AcqYX.Key(), acq.AcqTableYX.TableName())
	return res, nil
}
func (s *acqYxService) ListByRtuIds(context *gin.Context, rtuMrids string, keyword string) ([]acq.AcqVO, error) {
	var idList []string
	if rtuMrids != "" {
		idList = strings.Split(rtuMrids, ",")
	}
	res, err := s.repo.ListByRtuIds(context, idList, keyword)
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
			keySet = append(keySet, "t_acq_yx_dt:"+mrid)
		}

		// 批量从Redis获取hash数据
		dataMap, _ := utils.HPipGetData2Map(context, s.redisCli.Client, keySet)
		if len(dataMap) > 0 {
			// 赋值实时数据
			for i := range voList {
				vo := &voList[i]
				key := "t_acq_yx_dt:" + vo.Mrid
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
	return voList, nil
}
func (s *acqYxService) ListByRtuList(context *gin.Context, mrids []string) ([]tacqyx.TacqYx, error) {
	return s.repo.ListByRtuIds(context, mrids, "")
}

func (s *acqYxService) ReplacePrefixAndName(context *gin.Context, list []acq.ReplaceAcqDTO) (int, error) {
	if len(list) == 0 {
		return 0, nil
	}

	var acqList []*tacqyx.TacqYx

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
