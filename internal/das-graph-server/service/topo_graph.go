package service

import (
	"context"
	"fmt"
	das_config_api "git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/config"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopofile"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopograph"
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	api2 "git.utapp.cn/das-go/internal/pkg/httpclient/api"
	pkg_api "git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yuntuclient"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/utilx/idutil"
	"github.com/FalkorDB/falkordb-go/v2"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// TopoGraphService 拓扑图核心业务接口。
//
// 覆盖图 CRUD、文件上传/更新、成图/重成图、版本切换、快照绑定等完整业务能力。
// 所有方法均接收 ctx 以支持 tracing 与取消传播。
type TopoGraphService interface {
	// GraphPageQuery 分页查询拓扑图列表，支持名称模糊查询、类型筛选等。
	GraphPageQuery(ctx context.Context, req *api.TopoGraphReq) ([]*api.TopoGraphVO, int64, error)

	// QueryGraphInfoByFeeder 查询指定馈线下挂接的图形树（按目录层级组织）。
	QueryGraphInfoByFeeder(ctx context.Context, feederId string, name string) (*api.TopoGraphVOTree, error)

	// GetGraphList 按成图类型获取图形列表（全量）。
	GetGraphList(ctx context.Context, drawType string) ([]*api.TopoGraphVO, error)

	// GetByIds 根据 ID 集合批量获取图形信息。
	GetByIds(ctx context.Context, ids []string) ([]*api.TopoGraphVO, error)

	// DelGraph 删除单个图形（含图文件、缓存、图数据库节点）。
	DelGraph(ctx context.Context, dto api.TopoGraphVO) (bool, error)

	// DelGraphByGraphName 按图形名称删除图形。
	DelGraphByGraphName(ctx context.Context, graphName string) (bool, error)

	// DelGraphs 批量删除多个图形。
	DelGraphs(ctx context.Context, graphIds []string) (bool, error)

	// CleanGraphModel 清理图形模型（保留图形记录，清空缓存与图数据库）。
	CleanGraphModel(ctx context.Context, graphId string) (bool, error)

	// BatchImport 批量导入图文件并触发成图。
	BatchImport(ctx context.Context, req *api.BatchImportReq) ([]string, error)

	// UploadCIMFiles 批量上传 CIM/SVG/USF 文件并成图（全流程）。
	UploadCIMFiles(ctx context.Context, req *api.BatchUploadCIMFileReq) (*api.BatchUploadResultVO, error)

	// UpdateModelWithoutCIMFile 仅更新模型（不上传 CIM 文件）。
	UpdateModelWithoutCIMFile(ctx context.Context, req *api.BatchUploadCIMFileReq) error

	// UpdateModelWithCIMFile 上传 CIM 文件并更新模型（含成图）。
	UpdateModelWithCIMFile(ctx context.Context, req *api.BatchUploadCIMFileReq) error

	// UploadCIMFileOnly 仅上传 CIM 文件到本地存储，不更新模型。
	UploadCIMFileOnly(ctx context.Context, req *api.BatchUploadCIMFileReq) error

	// BindUsfFileToLedger 绑定 USF 文件到台账。
	BindUsfFileToLedger(ctx context.Context, req *api.BindUsfFileToLedgerReq) error

	// GetModelGenQueueSize 获取模型生成队列当前长度（用于监控/限流）。
	GetModelGenQueueSize(ctx context.Context) int

	// ChangeVersionAndGenModel 切换版本号并触发模型生成。
	ChangeVersionAndGenModel(ctx context.Context, id int64, regionId string, version int, generateLedger bool) error

	// RebindAnalogsToUsf 重新绑定遥测到 USF 文件（修改图后同步台账）。
	RebindAnalogsToUsf(ctx context.Context, graphId int64, subregionId string, updateBy string) error

	// UpdateCIMFile 更新指定图的 CIM 文件并触发模型重建。
	UpdateCIMFile(ctx context.Context, cimFile *multipart.FileHeader, subregionId string, updateBy string, graphId int64) error

	// UpdateUSFFile 更新 usf 文件，只更新 svg 图，不更新 cim 文件。
	UpdateUSFFile(ctx context.Context, usfFile *multipart.FileHeader, graphId int64, version int) error

	// GenerateDedicatedAreaDiagram 生成专变台区图。
	GenerateDedicatedAreaDiagram(ctx context.Context, req *api.GenerateDedicatedAreaDiagramReq) error

	// GenerateFeederBalanceDiagram 生成馈线平衡图。
	GenerateFeederBalanceDiagram(ctx context.Context, req *api.GenerateFeederBalanceDiagramReq) error
}

func init() {
	getGenQueue()
}

// modelGenQueue 模型生成任务队列（单线程执行）
type modelGenQueue struct {
	queue        chan func()
	runningCount int32 // 使用原子操作
	stop         chan struct{}
	once         sync.Once
}

var (
	modelGenQueueInstance *modelGenQueue
	modelGenQueueOnce     sync.Once
)

func getGenQueue() *modelGenQueue {
	modelGenQueueOnce.Do(func() {
		modelGenQueueInstance = &modelGenQueue{
			queue: make(chan func(), 1000),
			stop:  make(chan struct{}),
		}
		modelGenQueueInstance.start()
	})
	return modelGenQueueInstance
}

// start 启动队列处理（单线程）
func (q *modelGenQueue) start() {
	go func() {
		log.Info("模型生成队列线程启动成功")
		for {
			select {
			case task := <-q.queue:
				// 执行任务
				func() {
					defer func() {
						if r := recover(); r != nil {
							log.Errorf("模型生成队列任务执行出错: %v", r)
						}
					}()
					defer atomic.AddInt32(&q.runningCount, -1)
					atomic.AddInt32(&q.runningCount, 1)
					task()
				}()
			case <-q.stop:
				log.Info("模型生成队列线程停止")
				return
			}
		}
	}()
}

// Submit 提交任务到队列
func (q *modelGenQueue) submit(task func()) {
	select {
	case q.queue <- task:
		// 任务提交成功
	default:
		// 队列已满，记录日志
		log.Error("模型生成队列已满，任务被拒绝")
	}
}

type topoGraphService struct {
	repo          store.TopoGraphRepository
	store         store.Factory
	graphModelSrv GraphModelService
	topoFileSrv   TopoFileService
	graphdb       *falkordb.FalkorDB
	// S1-3 整改：注入业务配置，便于在不依赖 viper 的前提下访问 yt.* / usf.* 等参数
	graphCfg *config.GraphConfig
	// S1-2 整改：MQTT publisher 注入，取代全局 mqttclient.SendMessage
	publisher MqttPublisher
}

func newTopoGraphService(srv *Service) TopoGraphService {
	return &topoGraphService{
		store:         srv.store,
		repo:          srv.store.TopoGraphRepository(),
		graphModelSrv: srv.GraphModelService(),
		topoFileSrv:   srv.TopoFileService(),
		graphdb:       srv.graphdb,
		// S1-3 整改：从 Service 注入业务配置
		graphCfg: srv.graphCfg,
		// S1-2 整改：注入 publisher
		publisher: srv.publisher,
	}
}

// BindUsfFileToLedger 上传usf文件并绑定到台账
func (s *topoGraphService) BindUsfFileToLedger(ctx context.Context, req *api.BindUsfFileToLedgerReq) error {
	suffix := filepath.Ext(req.File.Filename)
	topoFileTypeEnum, ok := s.suffixToEnum(suffix)
	if !ok || topoFileTypeEnum != enums.TopoFileTypeUSF {
		return errors.WithCode(code.ErrBusinessCode, "文件格式不支持")
	}
	// 先校验USF文件，如果没有问题再调用成图接口获取CIM后再校验拓扑模型
	if req.IsGetCim && req.DrawType == "FEEDER" {
		// 检查usf文件
		usfContent, _ := compressAndEncodeFile(req.File)
		result, err := yuntuclient.NewYunTuHttpClient().UsfGraphCheck(ctx, usfContent)
		if err != nil {
			return err
		}
		usfCheckResultMsg := formatGraphCheckResult(result)
		if usfCheckResultMsg != "" {
			return errors.WithCode(code.ErrBusinessCode, "usf文件校验失败: %s", usfCheckResultMsg)
		}
	}
	files, err := s.usfConverter(ctx, req.File, req.IsGetCim, req.IsGetSvg)
	if err != nil {
		return errors.Wrapf(err, "调用usf转换接口出错")
	}
	// 如果选择生成cim文件，则需要对usf文件做校验，避免影响后续的拓扑模型分析
	if req.IsGetCim && req.DrawType == "FEEDER" {
		var cimFile *multipart.FileHeader
		for _, file := range files {
			if strings.HasSuffix(file.Filename, ".xml") {
				cimFile = file
				break
			}
		}
		if cimFile != nil {
			// 打开文件
			src, err := cimFile.Open()
			if err != nil {
				return err
			}
			defer src.Close()

			// 读取文件内容
			data, err := io.ReadAll(src)
			graph, err := s.graphModelSrv.BuildGraphFromCIM(ctx, "-1", data)
			if err != nil {
				return err
			}
			// 馈线图校验：① 图上必须存在电源点 ② 出线开关与相邻母线的 EquipmentContainer 一致
			check := graph.ValidateFeederPowerSource()
			if !check.HasPowerSource {
				return errors.WithCode(code.ErrBusinessCode, "图上没有电源点")
			}
			if len(check.MismatchedSwitches) > 0 {
				return errors.WithCode(code.ErrBusinessCode, "出线开关与相邻母线的 EquipmentContainer 不一致: %s",
					strings.Join(check.MismatchedSwitches, ", "))
			}
			msg := formatIsolatedIslandsMessage(graph.DetectIsolatedIslands(), graph.GraphNodes)
			if msg != "" {
				return errors.WithCode(code.ErrBusinessCode, "拓扑模型存在孤立岛: %s", msg)
			}
		}
	}

	// 添加上文件自身
	files = append(files, req.File)
	// 开启事务
	graphName := strings.TrimSuffix(req.File.Filename, suffix)
	now := time.Now()
	fileEntityList := make([]*ttopofile.TTopoFile, 0)
	graphId := int64(0)
	err = s.store.WithTransaction(func(tx store.Factory) error {
		graphEntity, err := tx.TopoGraphRepository().GetByGraphName(ctx, graphName)
		if err != nil {
			return err
		}
		// 创建新的记录
		if graphEntity == nil {
			graphId = int64(idutil.GetIntID())
			graphEntity = &ttopograph.TTopoGraph{
				ID:             graphId,
				GraphName:      graphName,
				DirectoryID:    converter.Int64Ptr(-1),
				DelTag:         converter.IntPtr(0),
				CurrentVersion: converter.IntPtr(1),
				DrawType:       converter.StringPtr(req.DrawType),
				GraphStatus:    converter.StringPtr(string(enums.UN_GEN)),
				UpdateTime:     converter.TimePtr(now),
				CreateTime:     converter.TimePtr(now),
			}
			if req.UpdateBy != "" {
				graphEntity.UpdateBy = converter.StringPtr(req.UpdateBy)
			}
			if _, err := tx.TopoGraphRepository().Save(ctx, graphEntity); err != nil {
				return err
			}
		} else {
			// 更新记录
			if converter.Int64Value(graphEntity.DirectoryID) != -1 {
				return errors.WithCode(code.ErrBusinessCode, "图【%s】存在于其他文件夹", graphName)
			}
		}

		typeVersionMap, err := s.topoFileSrv.GetGraphFileVersion(ctx, graphEntity.ID)
		if err != nil {
			return err
		}
		lastVersion := s.getLastVersion(typeVersionMap)
		// 更新图形的版本号
		graphId = graphEntity.ID
		graphEntity.UpdateTime = converter.TimePtr(now)
		graphEntity.UpdateBy = converter.StringPtr(req.UpdateBy)
		graphEntity.CurrentVersion = converter.IntPtr(lastVersion + 1)
		if _, err := tx.TopoGraphRepository().UpdateById(ctx, graphEntity); err != nil {
			return err
		}
		for _, file := range files {
			topoFileType, _ := s.suffixToEnum(filepath.Ext(file.Filename))
			ossFile, err := s.storeFileLocally(ctx, file, topoFileType)
			if err != nil {
				return err
			}
			fileEntityList = append(fileEntityList, &ttopofile.TTopoFile{
				GraphID:       graphEntity.ID,
				FileName:      ossFile.Name,
				FilePath:      converter.StringPtr(ossFile.FilePath),
				FileDirectory: converter.StringPtr(ossFile.FileDirectory),
				OriginalName:  converter.StringPtr(ossFile.OriginalName),
				SaveType:      converter.StringPtr("File"),
				Size:          converter.Int64Ptr(ossFile.Size),
				DomainPath:    converter.StringPtr(ossFile.Domain),
				Version:       converter.IntPtr(lastVersion + 1),
				FileType:      converter.StringPtr(string(topoFileType)),
				DelTag:        converter.IntPtr(0),
				CreateTime:    converter.TimePtr(now),
				UpdateTime:    converter.TimePtr(now),
			})
		}
		if len(fileEntityList) > 0 {
			if err := tx.TopoFileRepository().SaveBatch(ctx, fileEntityList); err != nil {
				return err
			}
		}
		// 调用配置服务API将图形id绑定到台账信息上
		_, err = yfkclient.NewYfkHttpClient().GraphConfigService().UpdateGraphId(ctx, &das_config_api.UpdateGraphIdDTO{
			GraphId: strconv.Itoa(int(graphId)),
			Mrid:    req.Mrid,
			Type:    req.Type,
		})
		if err != nil {
			return err
		}
		return nil
	})
	return err
}

// formatGraphCheckResult 格式化USF图元校验结果
// 只处理根节点label包含"问题级别：错误"的树，将校验结果格式化为易读的消息
//
// 数据样例：
// 输入结构（树形）：
//
//	问题级别：错误
//	  ├─ 问题1
//	  │    ├─ 问题描述：该设备无名称
//	  │    └─ 关联图元
//	  │         ├─ 图元GUID：13357
//	  │         └─ 图元GUID：13654
//	  ├─ 问题2
//	  │    ├─ 问题描述：重复属性值：xxx
//	  │    ├─ 问题图元GUID：13185
//	  │    └─ 问题图元GUID：13136
//	  └─ 问题3
//	       ├─ 问题描述：该设备无CimId
//	       └─ 关联图元
//	            └─ 图元GUID：13782
//
// 输出格式：
//
//	图元校验发现3个问题:
//	问题描述：该设备无名称，问题图元：[13357, 13654]
//	问题描述：重复属性值：xxx，问题图元：[13185, 13136]
//	问题描述：该设备无CimId，问题图元：[13782]
func formatGraphCheckResult(results []*api2.UsfGraphCheckResult) string {
	if len(results) == 0 {
		return ""
	}

	var messages []string
	for _, root := range results {
		if root == nil {
			continue
		}

		rootLabel := root.Label
		if rootLabel == "" {
			continue
		}

		if !strings.Contains(rootLabel, "问题级别：错误") {
			continue
		}

		problemMessages := extractProblemMessages(root)
		if len(problemMessages) > 0 {
			messages = append(messages, problemMessages...)
		}
	}

	if len(messages) == 0 {
		return ""
	}

	return fmt.Sprintf("图元校验发现%d个问题:\n%s", len(messages), strings.Join(messages, "\n"))
}

func extractProblemMessages(root *api2.UsfGraphCheckResult) []string {
	var messages []string

	for _, problemNode := range root.Children {
		if problemNode == nil || problemNode.Label == "" {
			continue
		}

		var problemDesc string
		var guids []string

		for _, childNode := range problemNode.Children {
			if childNode == nil || childNode.Label == "" {
				continue
			}

			label := childNode.Label

			if strings.HasPrefix(label, "问题描述：") || strings.HasPrefix(label, "问题描述:") {
				problemDesc = strings.TrimSpace(strings.TrimPrefix(label, "问题描述："))
				if problemDesc == "" {
					problemDesc = strings.TrimSpace(strings.TrimPrefix(label, "问题描述:"))
				}
			}

			if strings.HasPrefix(label, "关联图元：") || strings.HasPrefix(label, "关联图元:") {
				for _, guidNode := range childNode.Children {
					if guidNode == nil || guidNode.Label == "" {
						continue
					}
					guid := strings.TrimSpace(guidNode.Label)
					guid = strings.TrimPrefix(guid, "图元GUID：")
					guid = strings.TrimPrefix(guid, "图元GUID:")
					guid = strings.TrimSpace(guid)
					if guid != "" {
						guids = append(guids, guid)
					}
				}
			} else if strings.HasPrefix(label, "问题图元GUID：") || strings.HasPrefix(label, "问题图元GUID:") {
				guid := strings.TrimSpace(label)
				guid = strings.TrimPrefix(guid, "问题图元GUID：")
				guid = strings.TrimPrefix(guid, "问题图元GUID:")
				guid = strings.TrimSpace(guid)
				if guid != "" {
					guids = append(guids, guid)
				}
			}
		}

		var msg strings.Builder
		if problemDesc != "" {
			msg.WriteString(fmt.Sprintf("问题描述：%s", problemDesc))
		}
		if len(guids) > 0 {
			if msg.Len() > 0 {
				msg.WriteString(fmt.Sprintf("，问题图元：[%s]", strings.Join(guids, ", ")))
			} else {
				msg.WriteString(fmt.Sprintf("问题图元：[%s]", strings.Join(guids, ", ")))
			}
		}

		if msg.Len() > 0 {
			messages = append(messages, msg.String())
		}
	}

	return messages
}

// formatIsolatedIslandsMessage 将孤岛检测结果格式化为提示消息
// 参数：
//   - islands: 孤岛区域列表
//   - graphNodes: 图节点映射，用于获取设备详情
//
// 返回值：
//   - string: 格式化的提示消息，如果没有孤岛则返回空字符串
func formatIsolatedIslandsMessage(islands []model.IsolatedIslandInfo, graphNodes map[string]*model.GraphNode) string {
	if len(islands) == 0 {
		return ""
	}

	var msg strings.Builder
	msg.WriteString(fmt.Sprintf("检测到%d个孤立区域（无电源点）：\n", len(islands)))

	for i, island := range islands {
		msg.WriteString(fmt.Sprintf("【孤岛%d】包含%d个设备：\n", i+1, len(island.NodeIDs)))

		// 按设备类型分组统计
		typeCount := make(map[string]int)
		for _, nodeID := range island.NodeIDs {
			if node, exists := graphNodes[nodeID]; exists {
				typeCount[node.Type]++
			}
		}

		// 输出设备统计
		typeList := make([]string, 0, len(typeCount))
		for typ := range typeCount {
			typeList = append(typeList, typ)
		}
		sort.Strings(typeList)

		for _, typ := range typeList {
			msg.WriteString(fmt.Sprintf("  - %s: %d个\n", typ, typeCount[typ]))
		}

		// 输出前5个设备详情（避免消息过长）
		msg.WriteString("  设备ID：\n")
		maxShow := 5
		if len(island.NodeIDs) < maxShow {
			maxShow = len(island.NodeIDs)
		}
		for j := 0; j < maxShow; j++ {
			nodeID := island.NodeIDs[j]
			if node, exists := graphNodes[nodeID]; exists {
				msg.WriteString(fmt.Sprintf("    %s (%s)\n", nodeID, node.Name))
			} else {
				msg.WriteString(fmt.Sprintf("    %s\n", nodeID))
			}
		}
		if len(island.NodeIDs) > maxShow {
			msg.WriteString(fmt.Sprintf("    ... 还有%d个设备\n", len(island.NodeIDs)-maxShow))
		}
	}

	msg.WriteString("请检查拓扑连接关系是否正确！")

	return msg.String()
}

// BatchImport 批量上传文件
// 支持 svg+xml 成对出现的条目
// 支持 usf 文件， usf 文件转换会先转换成 cim 文件和 svg 文件
func (s *topoGraphService) BatchImport(ctx context.Context, req *api.BatchImportReq) ([]string, error) {
	var tips []string
	// 处理文件列表
	var filesToProcess []*multipart.FileHeader
	// 将usf文件转换成cim和svg文件
	for _, fileItem := range req.Files {
		filesToProcess = append(filesToProcess, fileItem)
		// 根据文件后缀判定是否需要转换
		if strings.HasSuffix(fileItem.Filename, ".usf") {
			convertedFiles, err := s.usfConverter(ctx, fileItem, req.GetIsGetCim(), req.GetIsGetSvg())
			if err != nil {
				tips = append(tips, "调用usf转换接口出错，异常为："+err.Error())
				return tips, nil
			}
			filesToProcess = append(filesToProcess, convertedFiles...)
		}

	}

	mapData := make(map[string][]*api.SimpleGraphFileInfoVO)
	// 第一阶段：解析并校验文件
	for _, file := range filesToProcess {
		originalFilename := file.Filename
		if originalFilename == "" {
			tips = append(tips, "存在原文件名为空")
			continue
		}

		fileName := filepath.Base(originalFilename)
		dotIndex := strings.LastIndex(fileName, ".")
		if dotIndex == -1 {
			tips = append(tips, "文件缺少后缀："+fileName)
			continue
		}

		suffix := fileName[dotIndex+1:]
		topoFileTypeEnum, ok := s.suffixToEnum(suffix)
		if !ok {
			tips = append(tips, "文件格式不支持："+fileName)
			continue
		}

		graphName := fileName[:dotIndex]
		mapData[graphName] = append(mapData[graphName], &api.SimpleGraphFileInfoVO{
			FileName:     fileName,
			Suffix:       suffix,
			TopoFileType: topoFileTypeEnum,
			File:         file,
		})
	}

	// 第二阶段：检查文件成对
	graphName2File := make(map[string]map[enums.TopoFileTypeEnum]*api.SimpleGraphFileInfoVO)
	for graphName, values := range mapData {
		if len(values) < 2 {
			tips = append(tips, "图没有成对出现："+graphName)
			continue
		}

		temp := make(map[enums.TopoFileTypeEnum]*api.SimpleGraphFileInfoVO)
		for _, vo := range values {
			if _, exists := temp[vo.TopoFileType]; exists {
				tips = append(tips, "图文件重复，被覆盖："+vo.FileName)
			}
			temp[vo.TopoFileType] = vo
		}

		if len(temp) < 2 {
			tips = append(tips, "图没有成对出现："+graphName)
			continue
		}
		graphName2File[graphName] = temp
	}

	// 第三阶段：入库处理（带事务）
	now := time.Now()

	var toSave []*ttopofile.TTopoFile
	// 开启事务
	err := s.store.WithTransaction(func(tx store.Factory) error {
		for graphName, fileMap := range graphName2File {
			graphEntity, err := tx.TopoGraphRepository().GetByGraphName(ctx, graphName)
			if err != nil {
				return err
			}
			// 创建新的记录
			if graphEntity == nil {
				graphEntity = &ttopograph.TTopoGraph{
					GraphName:      graphName,
					DirectoryID:    converter.Int64Ptr(req.DirectoryID),
					DelTag:         converter.IntPtr(0),
					CurrentVersion: converter.IntPtr(1),
					DrawType:       converter.StringPtr(req.DrawType),
					GraphStatus:    converter.StringPtr(string(enums.UN_GEN)),
					UpdateTime:     converter.TimePtr(now),
					CreateTime:     converter.TimePtr(now),
				}

				if req.UpdateBy != "" {
					graphEntity.UpdateBy = converter.StringPtr(req.UpdateBy)
				}
				if _, err := tx.TopoGraphRepository().Save(ctx, graphEntity); err != nil {
					return err
				}
			} else {
				// 更新记录
				if converter.Int64Value(graphEntity.DirectoryID) != req.DirectoryID {
					tips = append(tips, fmt.Sprintf("图【%s】存在于其他文件夹", graphName))
					continue
				}
				graphEntity.UpdateTime = converter.TimePtr(now)
				graphEntity.UpdateBy = converter.StringPtr(req.UpdateBy)
				if _, err := tx.TopoGraphRepository().UpdateById(ctx, graphEntity); err != nil {
					return err
				}
			}

			typeVersionMap, err := s.topoFileSrv.GetGraphFileVersion(ctx, graphEntity.ID)
			if err != nil {
				return err
			}
			lastVersion := s.getLastVersion(typeVersionMap)

			for topoFileType, infoVO := range fileMap {
				ossFile, err := s.storeFileLocally(ctx, infoVO.File, topoFileType)
				if err != nil {
					return err
				}
				toSave = append(toSave, &ttopofile.TTopoFile{
					GraphID:       graphEntity.ID,
					FileName:      ossFile.Name,
					FilePath:      converter.StringPtr(ossFile.FilePath),
					FileDirectory: converter.StringPtr(ossFile.FileDirectory),
					OriginalName:  converter.StringPtr(ossFile.OriginalName),
					SaveType:      converter.StringPtr("File"),
					Size:          converter.Int64Ptr(ossFile.Size),
					DomainPath:    converter.StringPtr(ossFile.Domain),
					Version:       converter.IntPtr(lastVersion + 1),
					FileType:      converter.StringPtr(string(topoFileType)),
					DelTag:        converter.IntPtr(0),
					CreateTime:    converter.TimePtr(now),
					UpdateTime:    converter.TimePtr(now),
				})
			}
		}

		if len(toSave) > 0 {
			if err := tx.TopoFileRepository().SaveBatch(ctx, toSave); err != nil {
				return err
			}
		}
		return nil
	})

	if len(tips) > 0 {
		log.Infof("%v", tips)
	}

	return tips, err

}
func (s *topoGraphService) GetModelGenQueueSize(ctx context.Context) int {
	return len(modelGenQueueInstance.queue) + int(atomic.LoadInt32(&modelGenQueueInstance.runningCount))
}

func (s *topoGraphService) UpdateModelWithoutCIMFile(ctx context.Context, req *api.BatchUploadCIMFileReq) error {
	entity, err := s.repo.GetById(ctx, req.GraphId)
	if err != nil || entity == nil {
		return errors.Wrap(err, "查询不到记录")
	}
	cimFile, err := s.store.TopoFileRepository().GetByVersionAndType(ctx, entity.ID, converter.IntValue(entity.CurrentVersion), enums.TopoFileTypeXMLCIM)
	if err != nil {
		return errors.Wrap(err, "当前版本不存在cim文件")
	}
	fh, err := createMultipartFileByPath(converter.StringValue(cimFile.FilePath))
	if err != nil {
		return err
	}
	// 这里需要重置文件名，否则会新增一条记录
	fh.Filename = entity.GraphName + ".xml"

	req.Files = []*multipart.FileHeader{fh}
	res, err := s.UploadCIMFiles(ctx, req)
	if err != nil {
		return err
	}
	if len(res.SuccessFiles) != 1 {
		return errors.WithCode(code.ErrDatabase, "cim文件更新失败")
	}
	return nil
}
func (s *topoGraphService) UpdateModelWithCIMFile(ctx context.Context, req *api.BatchUploadCIMFileReq) error {
	entity, err := s.repo.GetById(ctx, req.GraphId)
	if err != nil || entity == nil {
		return errors.Wrap(err, "查询不到记录")
	}
	req.Files[0].Filename = entity.GraphName + ".xml"
	res, err := s.UploadCIMFiles(ctx, req)
	if err != nil {
		return err
	}
	if len(res.SuccessFiles) != 1 {
		return errors.WithCode(code.ErrDatabase, "cim文件更新失败")
	}
	return nil
}
func (s *topoGraphService) UploadCIMFiles(ctx context.Context, req *api.BatchUploadCIMFileReq) (*api.BatchUploadResultVO, error) {
	// 初始化文件安全校验器
	validator := &FileSecurityValidator{}

	// 校验文件后缀和内容
	for _, file := range req.Files {
		filename := file.Filename

		// 1. 后缀名校验 - 支持 .xml, .svg, .usf 三种格式
		lowerFilename := strings.ToLower(filename)
		isXML := strings.HasSuffix(lowerFilename, ".xml")
		isSVG := strings.HasSuffix(lowerFilename, ".svg")
		isUSF := strings.HasSuffix(lowerFilename, ".usf")

		if !isXML && !isSVG && !isUSF {
			return nil, errors.WithCode(code.ErrBusinessCode, "文件格式不支持: %s,仅支持 .xml、.svg 和 .usf 文件", filename)
		}

		// 2. 读取文件内容
		src, err := file.Open()
		if err != nil {
			return nil, errors.WithCode(code.ErrBusinessCode, "文件读取失败: %s, 错误: %v", filename, err)
		}

		content, readErr := io.ReadAll(src)
		src.Close()

		if readErr != nil {
			return nil, errors.WithCode(code.ErrBusinessCode, "文件内容读取失败: %s, 错误: %v", filename, readErr)
		}

		// 3. 根据后缀进行不同的内容校验(包含安全检查)
		if isXML {
			// XML 文件校验
			if err := validator.ValidateXMLFileContent(content, filename); err != nil {
				return nil, err
			}
		} else if isSVG {
			// SVG 文件校验
			if err := validator.ValidateSVGFileContent(content, filename); err != nil {
				return nil, err
			}
		} else {
			// USF 文件校验 (USF也是XML格式)
			if err := validator.ValidateXMLFileContent(content, filename); err != nil {
				return nil, err
			}
		}
	}

	successFiles := make([]string, 0)
	failedFiles := make([]string, 0)
	fileNameList := make([]string, 0)
	cfFiles := make([]string, 0)
	// 1. 云图自动成图接口
	drawDataMap, err := s.executeAutoDraw(ctx, req)
	if err != nil {
		return nil, err
	}

	for _, file := range req.Files {
		originalFilename := file.Filename
		dotIndex := strings.LastIndex(originalFilename, ".")
		if dotIndex == -1 {
			continue
		}

		fileName := originalFilename[:dotIndex]
		fileItemNameSuffix := originalFilename[dotIndex+1:]

		if fileItemNameSuffix == "" || !strings.EqualFold(fileItemNameSuffix, "xml") {
			continue
		}

		fileNameList = append(fileNameList, fileName)
		// 遍历data列表，找到 srcName 匹配的元素

		if graph, ok := drawDataMap[fileName]; ok {
			if graph.Output == "" || graph.SvgGzipBase64 == "" {
				log.Errorf("图【%s】生成文件为空", fileName)
				failedFiles = append(failedFiles, fileName)
				continue
			}
			// 生成usf,svg文件
			usfData, _ := decodeBase64AndUnzip(graph.Output)
			svgData, _ := decodeBase64AndUnzip(graph.SvgGzipBase64)
			usfMultipartFile, _ := createMultipartFileCtx(ctx, fileName, ".usf", usfData)
			svgMultipartFile, _ := createMultipartFileCtx(ctx, fileName, ".svg", svgData)
			// 查询图实例
			lastVersion := 0
			graphEntity, err := s.repo.GetByGraphName(ctx, fileName)
			if err != nil {
				return nil, err
			}

			now := time.Now()
			if graphEntity != nil {
				graphEntity.UpdateTime = converter.TimePtr(now)
				graphEntity.UpdateBy = converter.StringPtr(req.UpdateBy)

				typeVersionMap, err := s.topoFileSrv.GetGraphFileVersion(ctx, graphEntity.ID)
				if err != nil {
					return nil, err
				}
				lastVersion = s.getLastVersion(typeVersionMap)
				cfFiles = append(cfFiles, fileName)
			} else {
				graphEntity = &ttopograph.TTopoGraph{
					GraphName:      fileName,
					DirectoryID:    converter.Int64Ptr(req.DirectoryId),
					DelTag:         converter.IntPtr(0),
					CurrentVersion: converter.IntPtr(1),
					AutoFlag:       converter.IntPtr(1),
					GraphStatus:    converter.StringPtr("UN_GEN"),
					DrawType:       converter.StringPtr(string(req.DrawType)),
					UpdateTime:     converter.TimePtr(now),
					CreateTime:     converter.TimePtr(now),
				}
			}

			if req.UpdateBy != "" {
				graphEntity.UpdateBy = converter.StringPtr(req.UpdateBy)
			}

			// 转换成功后再存入数据库
			if ok := s.saveOrUpdateGraph(ctx, graphEntity); !ok {
				failedFiles = append(failedFiles, fileName)
				continue
			}
			cimFile, err := s.storeFileLocally(ctx, file, enums.TopoFileTypeXMLCIM)
			if err != nil {
				failedFiles = append(failedFiles, fileName)
				log.Error("cim文件异常: %+v")
				continue
			}
			usfFile, err := s.storeFileLocally(ctx, usfMultipartFile, enums.TopoFileTypeUSF)
			if err != nil {
				failedFiles = append(failedFiles, fileName)
				log.Error("usf文件异常: %+v")
				continue
			}
			svgFile, err := s.storeFileLocally(ctx, svgMultipartFile, enums.TopoFileTypeSVG)
			if err != nil {
				failedFiles = append(failedFiles, fileName)
				log.Error("svg文件异常: %+v")
				continue
			}
			cimFileEntity := createFileEntity(now, cimFile, enums.TopoFileTypeXMLCIM, lastVersion, graphEntity.ID)
			usfFileEntity := createFileEntity(now, usfFile, enums.TopoFileTypeUSF, lastVersion, graphEntity.ID)
			svgFileEntity := createFileEntity(now, svgFile, enums.TopoFileTypeSVG, lastVersion, graphEntity.ID)
			// 保存文件实体
			if err := s.store.TopoFileRepository().SaveBatch(ctx, []*ttopofile.TTopoFile{cimFileEntity, usfFileEntity, svgFileEntity}); err != nil {
				failedFiles = append(failedFiles, fileName)
				log.Error("保存文件实体异常: %+v")
				continue
			}
			successFiles = append(successFiles, fileName)
			// 更新版本
			_ = s.ChangeVersionAndGenModel(ctx, graphEntity.ID, req.SubregionId, lastVersion+1, true)
		} else {
			log.Errorf("%s 未找到匹配元素", fileName)
			failedFiles = append(failedFiles, fileName)
		}
	}
	// 用户图
	if req.DrawType == enums.LOWVOLTAGEAREAS && req.GenUserGraphFlag && req.DirectoryId != 0 {
		s.processUserGraphs(ctx, req, drawDataMap, fileNameList)
	}
	var msg string
	if len(cfFiles) > 0 {
		msg = fmt.Sprintf(
			"文件总数{%d}个。\n处理成功{%d}个，处理成功的文件列表[%s]。\n已有同名文件{%d}个,列表为[%s]。\n处理失败{%d}个,失败文件列表[%s]。",
			len(req.Files), len(successFiles), strings.Join(successFiles, ","), len(cfFiles),
			strings.Join(cfFiles, ","), len(failedFiles), strings.Join(failedFiles, ","))

	} else {
		msg = fmt.Sprintf("文件总数{%d}个。\n处理成功{%d}个，处理成功的文件列表[%s]。\n处理失败{%d}个,失败文件列表[%s]。",
			len(req.Files), len(successFiles), strings.Join(successFiles, ","), len(failedFiles),
			strings.Join(failedFiles, ","))
	}
	return &api.BatchUploadResultVO{SuccessFiles: successFiles, FailureFiles: failedFiles, Description: msg}, nil
}

// ChangeVersionAndGenModel 变更图版本
func (s *topoGraphService) ChangeVersionAndGenModel(ctx context.Context, id int64, regionId string, version int, generateLedger bool) error {
	entity, err := s.repo.GetById(ctx, id)
	if err != nil || entity == nil {
		return errors.Wrap(err, "该图形不存在")
	}

	oldStatus := entity.GraphStatus
	oldVersion := entity.CurrentVersion
	tf, _ := s.store.TopoFileRepository().GetByVersionAndType(ctx, id, converter.IntValue(oldVersion), enums.TopoFileTypeXMLCIM)
	if tf == nil {
		log.Errorf("当前版本cim文件不存在：%v", entity.ID)
	}
	// 如果version为负数，则使用当前版本
	if version < 0 {
		version = converter.IntValue(entity.CurrentVersion)
	}
	entity.CurrentVersion = converter.IntPtr(version)
	// 用户图和转变台区图没有CIM直接跳过
	if converter.StringValue(entity.DrawType) == string(enums.USERLOWVOLTAGEAREAS) ||
		converter.StringValue(entity.DrawType) == string(enums.FEEDLOWVOLTAGEAREASUSER) {
		_, err = s.repo.UpdateById(ctx, entity)
		return nil
	}
	entity.GraphStatus = converter.StringPtr(string(enums.IN_CHANGING_VERSION))
	_, err = s.repo.UpdateById(ctx, entity)
	modelGenQueueInstance.submit(func() {
		defer func() {
			// 捕获 panic
			if r := recover(); r != nil {
				log.Errorf("genModel panic: %v", r)
				entity.GraphStatus = converter.StringPtr(string(enums.GENERATED_FAIL))
				entity.ModelFailureReason = converter.StringPtr(fmt.Sprintf("生成模型异常: %v", r))
			}
			// 更新状态
			_, _ = s.repo.UpdateById(ctx, entity)
			s.publisher.SendMessage("/UIOT/HB/T31/GENMODEL", entity)
		}()
		cleanSuccess := false
		if err := s.graphModelSrv.cleanModel(ctx, strconv.Itoa(int(entity.ID))); err != nil {
			log.Errorf("清理模型异常: %v", err.Error())
			//切换回旧的版本
			entity.CurrentVersion = oldVersion
			entity.GraphStatus = oldStatus
			entity.ModelFailureReason = converter.StringPtr(err.Error())
		} else {
			entity.GraphStatus = converter.StringPtr(string(enums.UN_GEN))
			cleanSuccess = true
		}
		// 模型清除生成，开始生成新的模型
		if cleanSuccess {
			// 不生成系统图和联络图
			if converter.StringValue(entity.DrawType) != string(enums.SYSTEM) && converter.StringValue(entity.DrawType) != string(enums.TIE) {
				// 记录开始时间
				startTime := time.Now()
				if err := s.graphModelSrv.genModel(ctx, strconv.Itoa(int(entity.ID)), converter.StringValue(tf.FilePath)); err != nil {
					log.Errorf("模型生成失败:%v", err)
				}
				// 计算耗时
				duration := time.Since(startTime).Milliseconds()
				log.Infof("生成图模型 操作耗时：%d毫秒", duration)

				entity.GraphStatus = converter.StringPtr(string(enums.GENERATED_SUCCEED))
				entity.ModelFailureReason = converter.StringPtr("")
				// 生成台账
				if generateLedger && converter.IntValue(entity.AutoFlag) == 1 {
					_, err := s.graphModelSrv.generateLedgerAndPoint(ctx, converter.StringValue(tf.FilePath), strconv.FormatInt(entity.ID, 10), regionId)
					if err != nil {
						log.Errorf("生成模型台账和点表异常: %v", err)
					}
				}
			}
		}

	})
	return err
}

// RebindAnalogsToUsf 重新绑定量测并生成模型
func (s *topoGraphService) RebindAnalogsToUsf(ctx context.Context, graphId int64, subregionId string, updateBy string) error {
	entity, err := s.repo.GetById(ctx, graphId)
	if err != nil {
		return errors.WithCode(code.ErrBusinessCode, "无当前版本")
	}
	version := converter.IntValue(entity.CurrentVersion)
	topoUsfFileEntity, _ := s.store.TopoFileRepository().GetByVersionAndType(ctx, graphId, version, enums.TopoFileTypeUSF)
	topoSvgFileEntity, _ := s.store.TopoFileRepository().GetByVersionAndType(ctx, graphId, version, enums.TopoFileTypeSVG)
	topoCimFileEntity, _ := s.store.TopoFileRepository().GetByVersionAndType(ctx, graphId, version, enums.TopoFileTypeXMLCIM)
	if topoUsfFileEntity == nil {
		return errors.WithCode(code.ErrBusinessCode, "当前版本无usf文件")
	}
	usfFilePath := topoUsfFileEntity.FilePath
	// 读取 cim 文件内容
	cimData, err := os.ReadFile(converter.StringValue(topoCimFileEntity.FilePath))
	if err != nil {
		return errors.Wrap(err, "读取 cim 文件异常")
	}
	cimFile, _ := createMultipartFileCtx(ctx, entity.GraphName, ".cim", string(cimData))
	measurementConfigs, err := s.buildMeasurementConfigArgs(ctx, cimFile, enums.DrawTypeEnum(converter.StringValue(entity.DrawType)), true)
	if err != nil {
		return err
	}
	usfData, err := os.ReadFile(converter.StringValue(usfFilePath))
	if err != nil {
		return errors.Wrap(err, "读取 cim 文件异常")
	}
	encodeData, _ := encodeBase64AndZip(usfData)
	resp, err := yuntuclient.NewYunTuHttpClient().RebindAnalogsToUsf(ctx, &api2.RebindAnalogsDTO{
		Usf:                encodeData,
		GetSvg:             true,
		MeasurementConfigs: measurementConfigs,
	})
	if err != nil {
		return errors.Wrap(err, "模型生成异常")
	}
	if resp.Usf == "" || resp.Svg == "" {
		return errors.WithCode(code.ErrCallApi, "云图服务处返回空数据")
	}
	usfContent, _ := decodeBase64AndUnzip(resp.Usf)
	svgContent, _ := decodeBase64AndUnzip(resp.Svg)
	newUsfFile, _ := createMultipartFileCtx(ctx, entity.GraphName, ".usf", usfContent)
	newSvgFile, _ := createMultipartFileCtx(ctx, entity.GraphName, ".svg", svgContent)
	usfOssFile, _ := s.storeFileLocally(ctx, newUsfFile, enums.TopoFileTypeUSF)
	svgOssFile, _ := s.storeFileLocally(ctx, newSvgFile, enums.TopoFileTypeSVG)
	now := time.Now()
	// 更新文件记录
	topoUsfFileEntity.FilePath = converter.StringPtr(usfOssFile.FilePath)
	topoUsfFileEntity.FileName = usfOssFile.Name
	topoUsfFileEntity.OriginalName = converter.StringPtr(usfOssFile.OriginalName)
	topoUsfFileEntity.UpdateTime = converter.TimePtr(now)

	topoSvgFileEntity.FilePath = converter.StringPtr(svgOssFile.FilePath)
	topoSvgFileEntity.FileName = svgOssFile.Name
	topoSvgFileEntity.OriginalName = converter.StringPtr(svgOssFile.OriginalName)
	topoSvgFileEntity.UpdateTime = converter.TimePtr(now)
	topoCimFileEntity.UpdateTime = converter.TimePtr(now)

	err1 := s.store.TopoFileRepository().UpdateById(ctx, topoUsfFileEntity)
	err2 := s.store.TopoFileRepository().UpdateById(ctx, topoSvgFileEntity)
	if err1 == nil && err2 == nil {
		_ = s.ChangeVersionAndGenModel(ctx, graphId, subregionId, version, true)
	}
	return nil
}

func (s *topoGraphService) UpdateCIMFile(ctx context.Context, cimFile *multipart.FileHeader, subregionId string, updateBy string, graphId int64) error {
	graph, _ := s.repo.GetById(ctx, graphId)
	if graph == nil {
		return errors.WithCode(code.ErrBusinessCode, "无该图记录，请重新上传")
	}
	usfFileVo, _ := s.store.TopoFileRepository().GetByVersionAndType(ctx, graphId, converter.IntValue(graph.CurrentVersion), enums.TopoFileTypeUSF)
	if usfFileVo == nil {
		return errors.WithCode(code.ErrBusinessCode, "该图当前版本无usf记录，请重新上传")
	}
	usfFile, err := createMultipartFileByPath(converter.StringValue(usfFileVo.FilePath))
	if err != nil {
		log.Errorf("读取 usf 文件异常: %+v", err)
		return errors.WithCode(code.ErrBusinessCode, "读取 usf 文件异常")
	}
	if updateBy != "" {
		graph.UpdateBy = converter.StringPtr(updateBy)
	}
	_, _ = s.repo.UpdateById(ctx, graph)
	storageCimFile, err := s.storeFileLocally(ctx, cimFile, enums.TopoFileTypeXMLCIM)
	if err != nil {
		log.Errorf("存储文件异常: %v", err)
		return errors.WithCode(code.ErrBusinessCode, "存储文件异常")
	}
	typeVersionMap, err := s.topoFileSrv.GetGraphFileVersion(ctx, graph.ID)
	if err != nil {
		return err
	}
	lastVersion := s.getLastVersion(typeVersionMap)
	fileVo := createFileEntity(time.Now(), storageCimFile, enums.TopoFileTypeXMLCIM, lastVersion, graph.ID)
	s.store.TopoFileRepository().SaveBatch(ctx, []*ttopofile.TTopoFile{fileVo})
	var fileName string
	dotIndex := strings.LastIndex(cimFile.Filename, ".")
	if dotIndex == -1 {
		fileName = cimFile.Filename
	} else {
		fileName = cimFile.Filename[:dotIndex]
	}
	respData, err := s.drawLowVoltageAreas(ctx, fileName, cimFile, usfFile, converter.StringValue(graph.DrawType))
	if err != nil {
		return err
	}
	newSvgContent, _ := decodeBase64AndUnzip(respData.SvgGzipBase64)
	newUsfContent, _ := decodeBase64AndUnzip(respData.Output)
	newUsf, _ := createMultipartFileCtx(ctx, fileName, ".usf", newUsfContent)
	newSvg, _ := createMultipartFileCtx(ctx, fileName, ".svg", newSvgContent)
	newUsfOssFile, err := s.storeFileLocally(ctx, newUsf, enums.TopoFileTypeUSF)
	if err != nil {
		log.Errorf("存储文件异常: %v", err)
		return errors.WithCode(code.ErrBusinessCode, "存储文件异常")
	}
	newSvgOssFile, err := s.storeFileLocally(ctx, newSvg, enums.TopoFileTypeSVG)
	if err != nil {
		log.Errorf("存储文件异常: %v", err)
		return errors.WithCode(code.ErrBusinessCode, "存储文件异常")
	}
	// 生成文件实体
	now := time.Now()
	usfFileEntityTemp := createFileEntity(now, newUsfOssFile, enums.TopoFileTypeUSF, lastVersion, graph.ID)
	svgFileEntityTemp := createFileEntity(now, newSvgOssFile, enums.TopoFileTypeSVG, lastVersion, graph.ID)

	// 保存文件记录
	if err := s.store.TopoFileRepository().SaveBatch(ctx, []*ttopofile.TTopoFile{usfFileEntityTemp, svgFileEntityTemp}); err != nil {
		return err
	}
	return s.ChangeVersionAndGenModel(ctx, graphId, subregionId, lastVersion+1, true)
}

// UploadCIMFileOnly 只上传CIM文件不成图
func (s *topoGraphService) UploadCIMFileOnly(ctx context.Context, req *api.BatchUploadCIMFileReq) error {
	graphEntities := make([]*ttopograph.TTopoGraph, 0)
	graphFileEntities := make([]*ttopofile.TTopoFile, 0)
	for _, file := range req.Files {
		graphId := int64(idutil.GetIntID())
		// 生成虚拟的图形记录
		// 默认是馈线类型
		graphEntity := &ttopograph.TTopoGraph{
			ID:             graphId,
			DirectoryID:    converter.Int64Ptr(-1),
			DelTag:         converter.IntPtr(0),
			CurrentVersion: converter.IntPtr(1),
			AutoFlag:       converter.IntPtr(1),
			DrawType:       converter.StringPtr(string(enums.FEEDER)),
			GraphStatus:    converter.StringPtr("UN_GEN"),
			UpdateTime:     converter.TimePtr(time.Now()),
			CreateTime:     converter.TimePtr(time.Now()),
		}
		f, _ := s.storeFileLocally(ctx, file, enums.TopoFileTypeXMLCIM)
		fileEntity := createFileEntity(time.Now(), f, enums.TopoFileTypeXMLCIM, 0, graphId)
		equipments, err := s.graphModelSrv.generateLedgerAndPoint(ctx, converter.StringValue(fileEntity.FilePath), strconv.FormatInt(graphEntity.ID, 10), req.SubregionId)
		if err != nil {
			return err
		}
		for _, val := range equipments.EquipmentMap {
			if val["type"] == "LowVoltageAreas" {
				// 台区的cim
				graphEntity.DrawType = converter.StringPtr(string(enums.LOWVOLTAGEAREAS))
				graphEntity.GraphName = val["name"] + "_AUTO_GEN"

			}
			if val["PSRType"] == "PD_10000100" && val["IsCurrentFeeder"] == "true" {
				// 馈线图的cim
				graphEntity.DrawType = converter.StringPtr(string(enums.FEEDER))
				graphEntity.GraphName = val["name"] + "_AUTO_GEN"
			}
		}
		// 根据图形名称删除旧的历史记录
		_, _ = s.DelGraphByGraphName(ctx, graphEntity.GraphName)
		graphEntities = append(graphEntities, graphEntity)
		graphFileEntities = append(graphFileEntities, fileEntity)

	}
	return s.store.WithTransaction(func(tx store.Factory) error {
		if err := tx.TopoGraphRepository().SaveBatch(ctx, graphEntities); err != nil {
			return err
		}
		if err := tx.TopoFileRepository().SaveBatch(ctx, graphFileEntities); err != nil {
			return err
		}
		return nil
	})
}

func (s *topoGraphService) UpdateUSFFile(ctx context.Context, usfFile *multipart.FileHeader, graphId int64, version int) error {
	// 获取CIM文件记录，确保指定版本的CIM文件存在
	cimFile, err := s.store.TopoFileRepository().GetByVersionAndType(ctx, graphId, version, enums.TopoFileTypeXMLCIM)
	if err != nil {
		return err
	}
	if cimFile == nil {
		return errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("CIM文件版本{%d}不存在！", version), nil)
	}
	var files = make([]*multipart.FileHeader, 0)

	f, err := s.usfConverter(ctx, usfFile, false, true)
	if err != nil {
		log.Error(err.Error())
		return errors.WithCode(code.ErrBusinessCode, "文件格式错误，请上传USF文件！")
	}
	files = append(files, usfFile)
	files = append(files, f...)
	// 删除当前版本的旧USF文件和svg文件
	deleteFiles, err := s.store.TopoFileRepository().GetByVersionExcludeType(ctx, graphId, version, enums.TopoFileTypeXMLCIM)
	if err != nil {
		return err
	}
	var deleteIds = make([]int64, 0)
	for _, f := range deleteFiles {
		deleteIds = append(deleteIds, f.ID)
		_ = os.Remove(converter.StringValue(f.FilePath))
	}
	if err := s.store.TopoFileRepository().RemoveByGraphIds(ctx, deleteIds); err != nil {
		return err
	}
	now := time.Now()
	fileEntities := make([]*ttopofile.TTopoFile, 0)
	for _, file := range files {
		fType, _ := s.suffixToEnum(filepath.Ext(file.Filename))
		ossFile, _ := s.storeFileLocally(ctx, file, fType)
		// 这里的版本号会自动加1，为了不修改版本号，这里需要-1
		fileEntity := createFileEntity(now, ossFile, fType, version-1, graphId)
		fileEntity.Size = converter.Int64Ptr(ossFile.Size)
		fileEntities = append(fileEntities, fileEntity)
	}
	cimFile.UpdateTime = converter.TimePtr(now)
	return s.store.WithTransaction(func(tx store.Factory) error {
		if err := tx.TopoFileRepository().UpdateById(ctx, cimFile); err != nil {
			return err
		}
		if err := tx.TopoFileRepository().SaveBatch(ctx, fileEntities); err != nil {
			return err
		}
		return nil
	})
}

// localizeGraphSrcName 请求语言为英文时，将云图返回的源文件名中的
// "台区图"/"馈线图"后缀译为英文（词汇与 business/en.json 保持一致）：
// xxx台区图 → xxx Transformer Area Diagram，xxx馈线图 → xxx Feeder Diagram
// （中英拼接处以空格分隔，纯后缀无前缀时不出首空格）；
// 默认中文或不含上述后缀时原样返回。
func localizeGraphSrcName(ctx context.Context, name string) string {
	if locale.FromContext(ctx) != locale.English {
		return name
	}
	switch {
	case strings.HasSuffix(name, "台区图"):
		return strings.TrimSpace(strings.TrimSuffix(name, "台区图") + " Transformer Area Diagram")
	case strings.HasSuffix(name, "馈线图"):
		return strings.TrimSpace(strings.TrimSuffix(name, "馈线图") + " Feeder Diagram")
	}
	return name
}

// GenerateDedicatedAreaDiagram 生成专变台区拓扑图
func (s *topoGraphService) GenerateDedicatedAreaDiagram(ctx context.Context, req *api.GenerateDedicatedAreaDiagramReq) error {
	args, err := s.buildDedicatedAreaDiagramParams(ctx, req)
	if err != nil {
		return err
	}
	responseList, err := yuntuclient.NewYunTuHttpClient().DrawBatch(ctx, args)
	if err != nil {
		return err
	}
	if len(responseList) == 0 {
		return errors.WithCode(code.ErrCallApi, "自动成图接口返回数据内容为空")
	}
	now := time.Now()
	fileEntities := make([]*ttopofile.TTopoFile, 0)
	return s.store.WithTransaction(func(tx store.Factory) error {
		for idx := range responseList {
			graphData := responseList[idx]
			// 图名/文件名按请求语言处理：lang=en 时"台区图"/"馈线图"后缀译为英文
			graphName := localizeGraphSrcName(ctx, graphData.SrcName)
			var graphIdStr string
			var nodeType string
			var graphRecord = &ttopograph.TTopoGraph{
				ID:             int64(idutil.GetIntID()),
				GraphName:      graphName,
				CurrentVersion: converter.IntPtr(1),
				DelTag:         converter.IntPtr(0),
				UpdateTime:     converter.TimePtr(now),
				DirectoryID:    converter.Int64Ptr(-1),
				GraphStatus:    converter.StringPtr(string(enums.UN_GEN)),
				AutoFlag:       converter.IntPtr(1),
			}
			if graphData.PsrId == req.RadioMrid {
				nodeType = "radio"
				graphRecord.DrawType = converter.StringPtr(string(enums.FEEDLOWVOLTAGEAREASUSER))
			} else {
				nodeType = "electricityUser"
				graphRecord.DrawType = converter.StringPtr(string(enums.USERLOWVOLTAGEAREAS))
			}
			graphIdStr = s.getBoundGraphRecordId(ctx, graphData.PsrId, nodeType)

			// 查询是否有绑定的图形记录
			if graphIdStr != "" {
				graphId, _ := strconv.ParseInt(graphIdStr, 10, 64)
				record, err := tx.TopoGraphRepository().GetById(ctx, graphId)
				if err != nil {
					return err
				}
				if record != nil {
					graphRecord = record
				} else {
					if _, err := tx.TopoGraphRepository().Save(ctx, graphRecord); err != nil {
						return err
					}
				}
			} else {
				if _, err := tx.TopoGraphRepository().Save(ctx, graphRecord); err != nil {
					return err
				}
			}
			graphRecord.CreateBy = converter.StringPtr(req.UpdateBy)
			graphRecord.CreateTime = converter.TimePtr(now)
			graphRecord.UpdateBy = converter.StringPtr(req.UpdateBy)
			typeVersionMap, err := s.topoFileSrv.GetGraphFileVersion(ctx, graphRecord.ID)
			if err != nil {
				continue
			}
			lastVersion := s.getLastVersion(typeVersionMap)
			graphRecord.CurrentVersion = converter.IntPtr(lastVersion + 1)
			// 本地存储图形文件
			usfData, _ := decodeBase64AndUnzip(graphData.Output)
			svgData, _ := decodeBase64AndUnzip(graphData.SvgGzipBase64)

			usfFile, _ := createMultipartFileCtx(ctx, graphName, ".usf", usfData)
			svgFile, _ := createMultipartFileCtx(ctx, graphName, ".svg", svgData)

			usfFileTmp, _ := s.storeFileLocally(ctx, usfFile, enums.TopoFileTypeUSF)
			svgFileTmp, _ := s.storeFileLocally(ctx, svgFile, enums.TopoFileTypeSVG)

			//cimFileEntity := createFileEntity(now, cimFileTmp, enums.TopoFileTypeXMLCIM, lastVersion, graphRecord.ID)
			usfFileEntity := createFileEntity(now, usfFileTmp, enums.TopoFileTypeUSF, lastVersion, graphRecord.ID)
			svgFileEntity := createFileEntity(now, svgFileTmp, enums.TopoFileTypeSVG, lastVersion, graphRecord.ID)
			// 新增文件记录
			fileEntities = append(fileEntities, usfFileEntity)
			fileEntities = append(fileEntities, svgFileEntity)
			if _, err := tx.TopoGraphRepository().UpdateById(ctx, graphRecord); err != nil {
				return err
			}
			if _, err := yfkclient.NewYfkHttpClient().GraphConfigService().UpdateGraphId(ctx, &das_config_api.UpdateGraphIdDTO{
				GraphId: strconv.Itoa(int(graphRecord.ID)),
				Mrid:    graphData.PsrId,
				Type:    nodeType,
			},
			); err != nil {
				return err
			}

		}
		if err := tx.TopoFileRepository().SaveBatch(ctx, fileEntities); err != nil {
			return err
		}
		return nil
	})
}

func createFileEntity(now time.Time, ossFile *api.OssFile, fileType enums.TopoFileTypeEnum, lastVersion int, graphId int64) *ttopofile.TTopoFile {
	fileEntity := &ttopofile.TTopoFile{
		GraphID:       graphId,
		FileName:      ossFile.Name,
		FilePath:      converter.StringPtr(ossFile.FilePath),
		FileDirectory: converter.StringPtr(ossFile.FileDirectory),
		OriginalName:  converter.StringPtr(ossFile.OriginalName),
		SaveType:      converter.StringPtr("File"),
		Size:          converter.Int64Ptr(ossFile.Size),
		DomainPath:    converter.StringPtr(ossFile.Domain),
		Version:       converter.IntPtr(lastVersion + 1),
		FileType:      converter.StringPtr(string(fileType)),
		DelTag:        converter.IntPtr(0),
		CreateTime:    converter.TimePtr(now),
		UpdateTime:    converter.TimePtr(now),
	}
	return fileEntity
}

// processUserGraphs 处理低压台区用户图
// 用户图是低压台区下的细分图形，每个用户（用电户）对应一个独立的用户图
// 该方法遍历云图接口返回的数据，为每个用户创建或更新对应的图形记录和文件
func (s *topoGraphService) processUserGraphs(ctx context.Context, req *api.BatchUploadCIMFileReq, drawDataMap map[string]*api2.DrawBatchResp, fileNameList []string) {
	// containsString 检查字符串切片是否包含指定字符串
	var containsString = func(slice []string, item string) bool {
		for _, s := range slice {
			if s == item {
				return true
			}
		}
		return false
	}
	for fileName, graph := range drawDataMap {
		// 跳过已处理的主图文件，只处理用户图（用户图的srcName与主图不同）
		if containsString(fileNameList, fileName) {
			continue
		}

		// 从psrId中提取用户图ID，格式为"前缀_数字ID"
		psrId := graph.PsrId
		if psrId == "" {
			log.Errorf("云图接口返回用户图id为空, fileName: %s", fileName)
			continue
		}

		// 解析用户图ID：提取下划线后的数字部分作为图ID
		lastUnderscoreIndex := strings.LastIndex(psrId, "_")
		if lastUnderscoreIndex == -1 || lastUnderscoreIndex >= len(psrId)-1 {
			log.Errorf("用户图ID格式错误: %s", psrId)
			continue
		}
		userGraphIDStr := psrId[lastUnderscoreIndex+1:]
		userGraphID, err := strconv.ParseInt(userGraphIDStr, 10, 64)
		if err != nil || userGraphID == 0 {
			log.Errorf("云图接口返回用户图id解析失败: %s", psrId)
			continue
		}

		// 获取用户图的USF和SVG数据
		userGraphUSF := graph.Output
		userGraphSVG := graph.SvgGzipBase64

		now := time.Now()
		// 查询用户图是否已存在
		userGraphEntity, err := s.repo.GetById(ctx, userGraphID)
		if err != nil {
			log.Errorf("查询用户图失败: %v", err)
			continue
		}

		if userGraphEntity == nil {
			// 用户图不存在，创建新记录
			// 用户图初始版本为1，状态为未生成模型，绘图类型为用户低压台区
			newEntity := &ttopograph.TTopoGraph{
				ID:             userGraphID,
				GraphName:      fileName,
				CurrentVersion: converter.IntPtr(1),
				DelTag:         converter.IntPtr(0),
				CreateBy:       converter.StringPtr(req.UpdateBy),
				CreateTime:     converter.TimePtr(now),
				UpdateBy:       converter.StringPtr(req.UpdateBy),
				UpdateTime:     converter.TimePtr(now),
				DirectoryID:    converter.Int64Ptr(req.UserGraphDirectoryId),
				GraphStatus:    converter.StringPtr(string(enums.UN_GEN)),
				AutoFlag:       converter.IntPtr(1),
				DrawType:       converter.StringPtr(string(enums.USERLOWVOLTAGEAREAS)),
			}
			if !s.saveOrUpdateGraph(ctx, newEntity) {
				log.Errorf("保存用户图失败: %d", userGraphID)
				continue
			}

			// 保存CIM文件记录（用户图的CIM文件记录，版本固定为1）
			cimFileEntity := &ttopofile.TTopoFile{
				GraphID:      userGraphID,
				FileName:     fileName + ".xml",
				OriginalName: converter.StringPtr(fileName + ".xml"),
				SaveType:     converter.StringPtr("File"),
				FileType:     converter.StringPtr(string(enums.TopoFileTypeXMLCIM)),
				Version:      converter.IntPtr(1),
				DelTag:       converter.IntPtr(0),
				CreateBy:     converter.StringPtr(req.UpdateBy),
				CreateTime:   converter.TimePtr(now),
				UpdateBy:     converter.StringPtr(req.UpdateBy),
				UpdateTime:   converter.TimePtr(now),
			}

			if err := s.store.TopoFileRepository().SaveBatch(ctx, []*ttopofile.TTopoFile{cimFileEntity}); err != nil {
				log.Errorf("保存用户图CIM文件记录失败: %v", err)
				continue
			}
		} else {
			// 用户图已存在，更新基本信息
			userGraphEntity.UpdateBy = converter.StringPtr(req.UpdateBy)
			userGraphEntity.UpdateTime = converter.TimePtr(now)
			if !s.saveOrUpdateGraph(ctx, userGraphEntity) {
				log.Errorf("更新用户图失败: %d", userGraphID)
				continue
			}

			// 检查并更新CIM文件记录
			cimFile, err := s.store.TopoFileRepository().GetByVersionAndType(ctx, userGraphID, 1, enums.TopoFileTypeXMLCIM)
			if err != nil || cimFile == nil {
				log.Errorf("用户图无有效cim记录: %d", userGraphID)
				continue
			}
			cimFile.UpdateBy = converter.StringPtr(req.UpdateBy)
			cimFile.UpdateTime = converter.TimePtr(now)
			if err := s.store.TopoFileRepository().UpdateById(ctx, cimFile); err != nil {
				log.Errorf("更新用户图CIM文件记录失败: %v", err)
				continue
			}

			// 删除该版本的旧USF和SVG文件（版本置为0表示删除），避免文件重复
			// 用户图的USF和SVG文件版本固定为0，每次重新生成
			delFiles, err := s.store.TopoFileRepository().GetByVersionExcludeType(ctx, userGraphID, 1, enums.TopoFileTypeXMLCIM)
			if err != nil {
				log.Errorf("查询用户图待删除文件失败: %v", err)
			} else if len(delFiles) > 0 {
				var delIds []int64
				var delFilePaths []string
				for _, f := range delFiles {
					delIds = append(delIds, f.ID)
					if f.FilePath != nil {
						delFilePaths = append(delFilePaths, *f.FilePath)
					}
				}
				// 批量删除文件记录
				if err := s.store.TopoFileRepository().RemoveByGraphIds(ctx, delIds); err != nil {
					log.Errorf("删除用户图旧版本非CIM文件记录失败: %v", err)
				} else {
					// 物理删除文件
					for _, path := range delFilePaths {
						if err := os.Remove(path); err != nil {
							log.Errorf("删除用户图文件失败: %s, %v", path, err)
						}
					}
					log.Infof("删除GraphId=%d-版本=1非CIM文件数量：%d", userGraphID, len(delIds))
				}
			}
		}

		// 保存USF和SVG文件（用户图的实际图形文件）
		// 校验云图返回的数据是否有效
		if userGraphUSF != "" && userGraphUSF != "null" && userGraphSVG != "" && userGraphSVG != "null" {
			// 解码并解压USF和SVG数据
			usfData, _ := decodeBase64AndUnzip(userGraphUSF)
			svgData, _ := decodeBase64AndUnzip(userGraphSVG)

			// 创建multipart文件对象
			usfMultipartFile, _ := createMultipartFileCtx(ctx, fileName, ".usf", usfData)
			svgMultipartFile, _ := createMultipartFileCtx(ctx, fileName, ".svg", svgData)

			// 本地存储USF和SVG文件
			usfFile, _ := s.storeFileLocally(ctx, usfMultipartFile, enums.TopoFileTypeUSF)
			svgFile, _ := s.storeFileLocally(ctx, svgMultipartFile, enums.TopoFileTypeSVG)

			// 生成文件实体记录（版本为0表示用户图文件）
			usfFileEntity := createFileEntity(now, usfFile, enums.TopoFileTypeUSF, 0, userGraphID)
			svgFileEntity := createFileEntity(now, svgFile, enums.TopoFileTypeSVG, 0, userGraphID)

			// 批量保存USF和SVG文件记录
			if err := s.store.TopoFileRepository().SaveBatch(ctx, []*ttopofile.TTopoFile{usfFileEntity, svgFileEntity}); err != nil {
				log.Errorf("保存用户图USF/SVG文件失败: %v", err)
				continue
			}

			// 用户图形绑定：将用户（用电户）与图形ID进行关联
			// 用于后续通过用户ID查询对应的用户图
			if ok, _ := yfkclient.NewYfkHttpClient().BaseElectricityUserService().UserBindGraph(ctx, userGraphIDStr, userGraphIDStr); ok {
				log.Infof("用户图形绑定: psrId=%s, graphId=%d", psrId, userGraphID)

			} else {
				log.Errorf("用户图形绑定失败: psrId=%s, graphId=%d", psrId, userGraphID)
			}
		} else {
			log.Errorf("%s: 云图返回数据为null, 错误信息为: %s", fileName, graph.Message)
		}
	}
}

// saveOrUpdateGraph 保存或更新图实体
// 如果实体ID为空或数据库中不存在该记录，则执行保存；否则执行更新
// 返回值：成功返回true，失败返回false
func (s *topoGraphService) saveOrUpdateGraph(ctx context.Context, entity *ttopograph.TTopoGraph) bool {
	if entity == nil {
		return false
	}
	// 判断ID是否为空
	id := entity.ID

	// ID不为空，查询记录是否存在
	existing, err := s.repo.GetById(ctx, id)
	if err != nil {
		return false
	}

	// 记录不存在，执行保存；存在则更新
	if existing == nil {
		_, err := s.repo.Save(ctx, entity)
		return err == nil
	}

	// 记录存在，执行更新
	_, err = s.repo.UpdateById(ctx, entity)
	return err == nil
}

func (s *topoGraphService) getLastVersion(typeVersionMap map[enums.TopoFileTypeEnum]int) int {
	maxVersion := 0
	for _, v := range typeVersionMap {
		if v > maxVersion {
			maxVersion = v
		}
	}
	return maxVersion
}
func (s *topoGraphService) getLowVoltageAreasInfo(ctx context.Context, idPropertiesMap map[string]map[string]string) *api.LowVoltageAreasInfo {
	lowVoltageAreasInfo := &api.LowVoltageAreasInfo{}
	belongToPowerTransformer := ""
	belongToPowerTransformerName := ""
	belongToPowerTransformerType := ""
	lowVoltageAreaId := ""

	for _, properties := range idPropertiesMap {
		if properties["type"] == "LowVoltageAreas" {
			lowVoltageAreaId = properties["id"]
		}
	}

	for _, properties := range idPropertiesMap {
		if properties["type"] == "PowerTransformer" {
			belongToPowerTransformer = properties["id"]
			belongToPowerTransformerName = properties["name"]
			belongToPowerTransformerType = properties["type"]
		}
	}

	lowVoltageAreasInfo.LowVoltageAreaId = lowVoltageAreaId
	lowVoltageAreasInfo.BelongToPowerTransformer = belongToPowerTransformer
	lowVoltageAreasInfo.BelongToPowerTransformerName = belongToPowerTransformerName
	lowVoltageAreasInfo.BelongToPowerTransformerType = belongToPowerTransformerType
	breakerInfoMap := make(map[string]string)

	query := "match (a:PowerTransformer{id:'" + belongToPowerTransformer + "'})" +
		"-[:Connect]->(:ConnectivityNode)-[:Connect]->(b:Switch{BaseVoltage:'PD_BaseVoltage_22'})\n" +
		" WHERE b.type <> 'GroundDisconnector' \n" +
		" return b"
	result, err := s.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		log.Errorf("topo根据变压器查上方开关报错：%v", err)
	} else {
		for result.Next() {
			record := result.Record()
			// 从 record 中获取节点并转换为 map
			val, _ := record.Get("b")
			if node, ok := val.(*falkordb.Node); ok {
				breakerInfoMap = make(map[string]string)
				for k, v := range node.Properties {
					if strVal, ok := v.(string); ok {
						breakerInfoMap[k] = strVal
					}
				}
			}

		}
	}
	lowVoltageAreasInfo.BreakerInfoMap = breakerInfoMap
	return lowVoltageAreasInfo
}

// getLowVoltageAreaUserInfo 获取低压台区用户信息
func (s *topoGraphService) getLowVoltageAreaUserInfo(ctx context.Context, idPropertiesMap map[string]map[string]string) map[string]*api2.LowVoltageAreaUserInfo {
	lowVoltageAreaUserInfoMap := make(map[string]*api2.LowVoltageAreaUserInfo)

	// 获取EnergyConsumerPsrType配置（S1-3 整改：从 graphCfg 读取，逗号分隔的字符串）
	energyConsumerPsrTypeStr := s.graphCfg.UsfEnergyConsumerPsrType
	var energyConsumerPsrTypes []string
	if energyConsumerPsrTypeStr != "" {
		energyConsumerPsrTypes = strings.Split(energyConsumerPsrTypeStr, ",")
	}

	// 第一阶段：收集所有EnergyConsumer类型的用户
	for id, properties := range idPropertiesMap {
		psrType := properties["PSRType"]
		// 检查psrType是否在配置的列表中
		for _, configPsrType := range energyConsumerPsrTypes {
			if psrType == configPsrType {
				lowVoltageAreaUserInfo := &api2.LowVoltageAreaUserInfo{
					PsrId:   id,
					PsrName: properties["name"],
					PsrType: psrType,
					UserIds: make([]string, 0),
				}
				lowVoltageAreaUserInfoMap[id] = lowVoltageAreaUserInfo
				break
			}
		}
	}

	// 第二阶段：处理MeterBox，提取用户ID
	for _, properties := range idPropertiesMap {
		if properties["type"] != "MeterBox" {
			continue
		}
		equipmentContainer := properties["EquipmentContainer"]
		if equipmentContainer == "" {
			continue
		}
		lowVoltageAreaUserInfo, ok := lowVoltageAreaUserInfoMap[equipmentContainer]
		if !ok || lowVoltageAreaUserInfo == nil {
			continue
		}
		assets := properties["Assets"]
		if assets == "" {
			continue
		}
		// 提取Assets下划线后的部分
		lastUnderscoreIndex := strings.LastIndex(assets, "_")
		if lastUnderscoreIndex != -1 && lastUnderscoreIndex < len(assets)-1 {
			userId := assets[lastUnderscoreIndex+1:]
			lowVoltageAreaUserInfo.UserIds = append(lowVoltageAreaUserInfo.UserIds, userId)
		}
	}

	// 第三阶段：过滤掉没有用户ID的记录
	res := make(map[string]*api2.LowVoltageAreaUserInfo)
	for key, item := range lowVoltageAreaUserInfoMap {
		if len(item.UserIds) > 0 {
			res[key] = item
		}
	}

	return res
}

// 将上传的文件保存到本地指定目录
func (s *topoGraphService) storeFileLocally(ctx context.Context, file *multipart.FileHeader, topoFileType enums.TopoFileTypeEnum) (*api.OssFile, error) {
	// 参数校验
	if file == nil || file.Size == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "文件为空")
	}
	if file.Size > 100*1024*1024 {
		return nil, errors.WithCode(code.ErrBusinessCode, "文件大小超过100MB")
	}

	// 获取文件信息
	originalFilename := file.Filename

	// 获取文件后缀
	suffix := ""
	if dotIndex := strings.LastIndex(originalFilename, "."); dotIndex != -1 {
		suffix = originalFilename[dotIndex+1:]
	}
	suffix = strings.ToLower(suffix)

	// 获取文件名前缀
	fileName := originalFilename
	if dotIndex := strings.LastIndex(fileName, "."); dotIndex != -1 {
		fileName = fileName[:dotIndex]
	}

	// 生成带时间戳的文件名
	fileName = fileName + "_" + strconv.FormatInt(time.Now().UnixMilli(), 10) + "." + suffix

	// 获取目录
	folderName := s.getDirectory(topoFileType)

	filePath := filepath.Join(folderName, fileName)

	// 创建目录
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, errors.WithStack(err)
	}

	// 保存文件
	src, err := file.Open()
	if err != nil {
		return nil, errors.WithStack(err)
	}
	defer src.Close()

	destFile, err := os.Create(filePath)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, src); err != nil {
		return nil, errors.WithStack(err)
	}

	log.Infof("文件已上传至: %s", filePath)

	return &api.OssFile{
		OriginalName:  originalFilename,
		Domain:        s.graphCfg.LocalDirectory,
		FilePath:      filePath,
		Name:          fileName,
		Size:          file.Size,
		PutTime:       time.Now(),
		ContentType:   file.Header.Get("Content-Type"),
		FileDirectory: dir,
	}, nil
}

func (s *topoGraphService) getDirectory(topoFileType enums.TopoFileTypeEnum) string {
	dir := s.graphCfg.LocalDirectory
	switch topoFileType {
	case enums.TopoFileTypeXMLCIM:
		return dir + "/cim"
	case enums.TopoFileTypeSVG:
		return dir + "/svg"
	case enums.TopoFileTypeSIV:
		return dir + "/siv"
	case enums.TopoFileTypeUSF:
		return dir + "/usf"
	default:
		return dir + "/other"
	}
}

func (s *topoGraphService) suffixToEnum(suffix string) (enums.TopoFileTypeEnum, bool) {
	switch strings.ToLower(suffix) {
	case "svg", ".svg":
		return enums.TopoFileTypeSVG, true
	case "xml", ".xml":
		return enums.TopoFileTypeXMLCIM, true
	case "siv", ".siv":
		return enums.TopoFileTypeSIV, true
	case "usf", ".usf":
		return enums.TopoFileTypeUSF, true
	default:
		return "", false
	}
}

// 根据台账记录获取绑定的图形记录Id
func (s *topoGraphService) getBoundGraphRecordId(ctx context.Context, mrid string, t string) string {
	if t == "radio" {
		radio, err := yfkclient.NewYfkHttpClient().BaseRadioAreaService().GetRadioAreaById(ctx, mrid)
		if err != nil {
			log.Errorf("根据ID获取专变记录出错：%v", err)
		}
		return radio.GraphMain
	} else if t == "electricityUser" {
		users, err := yfkclient.NewYfkHttpClient().BaseElectricityUserService().ListBaseElectricityUser(ctx, &electricity_user.BaseElectricityUserQueryDTO{MridSet: &[]string{mrid}})
		if err != nil {
			log.Errorf("根据ID获取用户记录出错：%v", err)
		}
		if users != nil && len(users) == 1 {
			return users[0].GraphMain
		}
	}
	return ""
}

func (s *topoGraphService) GenerateFeederBalanceDiagram(ctx context.Context, req *api.GenerateFeederBalanceDiagramReq) error {
	balanceDirectoryId, err := strconv.ParseInt(req.BalanceDiagramDirectory, 10, 64)
	if err != nil {
		return errors.WithCode(code.ErrBusinessCode, "馈线平衡图目录ID格式错误")
	}
	reactCtrlDirectoryId, err := strconv.ParseInt(req.ReactiveControlDiagramDirectory, 10, 64)
	if err != nil {
		return errors.WithCode(code.ErrBusinessCode, "无功控制图目录ID格式错误")
	}
	balanceGraphId, err := s.autoDrawBalanceGraph(ctx, req.FeederMrid, req.FeederName, balanceDirectoryId, "KXZDPH", req.UpdateBy)
	if err != nil {
		return err
	}

	reactCtrlGraphId, err := s.autoDrawBalanceGraph(ctx, req.FeederMrid, req.FeederName, reactCtrlDirectoryId, "WGKZ", req.UpdateBy)
	if err != nil {
		return err
	}

	_, err = yfkclient.NewYfkHttpClient().GraphConfigService().UpdateGraphId(ctx, &das_config_api.UpdateGraphIdDTO{
		Mrid:                      req.FeederMrid,
		Type:                      "feeder",
		ActiveBalanceGraph:        balanceGraphId,
		ReactivePowerControlGraph: reactCtrlGraphId,
	})
	return err
}

func (s *topoGraphService) autoDrawBalanceGraph(ctx context.Context, feederMrid string, feederName string, directoryId int64, businessType string, updateBy string) (string, error) {
	var suffixMap = map[string]string{
		"WGKZ":   "无功控制图",
		"KXZDPH": "平衡图",
	}
	graphName := feederName + "_" + suffixMap[businessType]

	config, err := yfkclient.NewYfkHttpClient().GraphConfigService().GetBalanceConfig(ctx, &das_config_api.ActiveBalanceDTO{FeederMrid: feederMrid, BusinessType: businessType})
	if err != nil {
		return "", err
	}
	if len(config.Datas) == 0 || config.Datas[0].Datas == nil || len(config.Datas[0].Datas) == 0 {
		return "", errors.WithCode(code.ErrBusinessCode, "馈线下没有台区数据")
	}
	graphDataBase64, err := yuntuclient.NewYunTuHttpClient().AutoDrawForActiveBalance(ctx, &pkg_api.AutoDrawForActiveBalanceReq{
		BusinessType: businessType,
		Json:         config,
	})
	if err != nil {
		return "", err
	}
	graphData, _ := decodeBase64AndUnzip(graphDataBase64)
	file, err := createMultipartFileCtx(ctx, graphName, ".svg", graphData)
	if err != nil {
		return "", err
	}
	oFile, err := s.storeFileLocally(ctx, file, enums.TopoFileTypeSVG)
	if err != nil {
		return "", err
	}
	// 创建图形记录
	graphId := idutil.GetIntID()
	now := time.Now()
	graphEntity := &ttopograph.TTopoGraph{
		ID:             int64(graphId),
		GraphName:      graphName,
		DirectoryID:    converter.Int64Ptr(directoryId),
		DelTag:         converter.IntPtr(0),
		CurrentVersion: converter.IntPtr(1),
		DrawType:       converter.StringPtr(string(enums.FEEDER)),
		GraphStatus:    converter.StringPtr(string(enums.UN_GEN)),
		UpdateTime:     converter.TimePtr(now),
		UpdateBy:       converter.StringPtr(updateBy),
		CreateBy:       converter.StringPtr(updateBy),
		CreateTime:     converter.TimePtr(now),
	}
	err = s.store.WithTransaction(func(tx store.Factory) error {
		// S2.2 整改：使用调用方 ctx，事务内调用允许链路共享取消/超时/链路 ID
		graphRecord, _ := tx.TopoGraphRepository().GetByGraphName(ctx, graphName)
		if graphRecord != nil {
			_, _ = s.DelGraph(ctx, api.TopoGraphVO{ID: strconv.Itoa(int(graphRecord.ID))})
		}
		if _, err := tx.TopoGraphRepository().Save(ctx, graphEntity); err != nil {
			return err
		}

		fileEntity := createFileEntity(time.Now(), oFile, enums.TopoFileTypeSVG, 0, int64(graphId))
		if err := tx.TopoFileRepository().SaveBatch(ctx, []*ttopofile.TTopoFile{fileEntity}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return "", nil
	}
	return strconv.Itoa(int(graphId)), nil
}
