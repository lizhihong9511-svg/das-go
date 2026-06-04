package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/tfiledirectory"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopofile"
	"git.utapp.cn/das-go/internal/das-graph-server/model/das-topo-hb/ttopograph"
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/das-graph-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	api2 "git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yuntuclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/utilx/idutil"
	"github.com/FalkorDB/falkordb-go/v2"
	"github.com/beevik/etree"
	"github.com/spf13/viper"
	"io"
	"math"
	"mime/multipart"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

type TopoGraphService interface {
	GraphPageQuery(ctx context.Context, req *api.TopoGraphReq) ([]*api.TopoGraphVO, int64, error)
	QueryGraphInfoByFeeder(ctx context.Context, feederId string) (*api.TopoGraphVOTree, error)
	GetGraphList(ctx context.Context, drawType string) ([]*api.TopoGraphVO, error)
	GetByIds(ctx context.Context, ids []string) ([]*api.TopoGraphVO, error)
	DelGraph(ctx context.Context, dto api.TopoGraphVO) (bool, error)
	DelGraphs(ctx context.Context, graphIds []string) (bool, error)
	CleanGraphModel(ctx context.Context, graphId string) (bool, error)
	BatchImport(ctx context.Context, req *api.BatchImportReq) ([]string, error)
	UploadCIMFiles(ctx context.Context, req *api.BatchUploadCIMFileReq) (*api.BatchUploadResultVO, error)
	UpdateModelWithoutCIMFile(ctx context.Context, req *api.BatchUploadCIMFileReq) error
	UpdateModelWithCIMFile(ctx context.Context, req *api.BatchUploadCIMFileReq) error
	BindUsfFileToLedger(ctx context.Context, req *api.BindUsfFileToLedgerReq) error
	GetModelGenQueueSize(ctx context.Context) int
	ChangeVersionAndGenModel(ctx context.Context, id int64, regionId string, version int, generateLedger bool) error
	RebindAnalogsToUsf(ctx context.Context, graphId int64, subregionId string, updateBy string) error
	UpdateCIMFile(ctx context.Context, cimFile *multipart.FileHeader, subregionId string, updateBy string, graphId int64) error
	UpdateUSFFile(ctx context.Context, usfFile *multipart.FileHeader, graphId int64, version int) error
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
}

func newTopoGraphService(srv *Service) TopoGraphService {
	return &topoGraphService{
		store:         srv.store,
		repo:          srv.store.TopoGraphRepository(),
		graphModelSrv: srv.GraphModelService(),
		topoFileSrv:   srv.TopoFileService(),
		graphdb:       srv.graphdb,
	}
}

// BindUsfFileToLedger 上传usf文件并绑定到台账
func (s *topoGraphService) BindUsfFileToLedger(ctx context.Context, req *api.BindUsfFileToLedgerReq) error {
	suffix := filepath.Ext(req.File.Filename)
	topoFileTypeEnum, ok := s.suffixToEnum(suffix)
	if !ok || topoFileTypeEnum != enums.TopoFileTypeUSF {
		return errors.WithCode(code.ErrBusinessCode, "文件格式不支持")
	}
	files, err := s.usfConverter(req.File, req.IsGetCim, req.IsGetSvg)
	if err != nil {
		return errors.Wrapf(err, "调用usf转换接口出错")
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
			ossFile, err := s.storeFileLocally(file, topoFileType)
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
		// TODO 调用配置服务API将图形id绑定到台账信息上
		return nil
	})
	return err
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
			convertedFiles, err := s.usfConverter(fileItem, req.GetIsGetCim(), req.GetIsGetSvg())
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
				ossFile, err := s.storeFileLocally(infoVO.File, topoFileType)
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
		return errors.New("cim文件更新失败")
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
		return errors.New("cim文件更新失败")
	}
	return nil
}
func (s *topoGraphService) UploadCIMFiles(ctx context.Context, req *api.BatchUploadCIMFileReq) (*api.BatchUploadResultVO, error) {
	successFiles := make([]string, 0)
	failedFiles := make([]string, 0)
	fileNameList := make([]string, 0)
	cfFiles := make([]string, 0)
	// 1. 云图自动成图接口
	drawDataMap, err := s.executeAutoDraw(req)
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
			usfMultipartFile, _ := createMultipartFile(fileName, ".usf", usfData)
			svgMultipartFile, _ := createMultipartFile(fileName, ".svg", svgData)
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
			cimFile, err := s.storeFileLocally(file, enums.TopoFileTypeXMLCIM)
			if err != nil {
				failedFiles = append(failedFiles, fileName)
				log.Error("cim文件异常: %+v")
				continue
			}
			usfFile, err := s.storeFileLocally(usfMultipartFile, enums.TopoFileTypeUSF)
			if err != nil {
				failedFiles = append(failedFiles, fileName)
				log.Error("usf文件异常: %+v")
				continue
			}
			svgFile, err := s.storeFileLocally(svgMultipartFile, enums.TopoFileTypeSVG)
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
	// 用户图和转变台区图没有CIM直接跳过
	if converter.StringValue(entity.DrawType) == string(enums.USERLOWVOLTAGEAREAS) ||
		converter.StringValue(entity.DrawType) == string(enums.FEEDLOWVOLTAGEAREASUSER) {
		return nil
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
			mqttclient.SendMessage("/UIOT/HB/T31/GENMODEL", entity)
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
					err := s.graphModelSrv.generateLedgerAndPoint(ctx, converter.StringValue(tf.FilePath), strconv.FormatInt(entity.ID, 10), regionId)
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
	cimFile, _ := createMultipartFile(entity.GraphName, ".cim", string(cimData))
	measurementConfigs, err := s.buildMeasurementConfigArgs(cimFile, enums.DrawTypeEnum(converter.StringValue(entity.DrawType)), true)
	if err != nil {
		return err
	}
	usfData, err := os.ReadFile(converter.StringValue(usfFilePath))
	if err != nil {
		return errors.Wrap(err, "读取 cim 文件异常")
	}
	encodeData, _ := encodeBase64AndZip(usfData)
	resp, err := yuntuclient.NewYunTuHttpClient().RebindAnalogsToUsf(&api2.RebindAnalogsDTO{
		Usf:                encodeData,
		GetSvg:             true,
		MeasurementConfigs: measurementConfigs,
	})
	if err != nil {
		return errors.Wrap(err, "模型生成异常")
	}
	if resp.Usf == "" || resp.Svg == "" {
		return errors.New("云图服务处返回空数据")
	}
	usfContent, _ := decodeBase64AndUnzip(resp.Usf)
	svgContent, _ := decodeBase64AndUnzip(resp.Svg)
	newUsfFile, _ := createMultipartFile(entity.GraphName, ".usf", usfContent)
	newSvgFile, _ := createMultipartFile(entity.GraphName, ".svg", svgContent)
	usfOssFile, _ := s.storeFileLocally(newUsfFile, enums.TopoFileTypeUSF)
	svgOssFile, _ := s.storeFileLocally(newSvgFile, enums.TopoFileTypeSVG)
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
	storageCimFile, err := s.storeFileLocally(cimFile, enums.TopoFileTypeXMLCIM)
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
	respData, err := s.drawLowVoltageAreas(fileName, cimFile, usfFile, converter.StringValue(graph.DrawType))
	if err != nil {
		return err
	}
	newSvgContent, _ := decodeBase64AndUnzip(respData.SvgGzipBase64)
	newUsfContent, _ := decodeBase64AndUnzip(respData.Output)
	newUsf, _ := createMultipartFile(fileName, ".usf", newUsfContent)
	newSvg, _ := createMultipartFile(fileName, ".svg", newSvgContent)
	newUsfOssFile, err := s.storeFileLocally(newUsf, enums.TopoFileTypeUSF)
	if err != nil {
		log.Errorf("存储文件异常: %v", err)
		return errors.WithCode(code.ErrBusinessCode, "存储文件异常")
	}
	newSvgOssFile, err := s.storeFileLocally(newSvg, enums.TopoFileTypeSVG)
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
func (s *topoGraphService) drawLowVoltageAreas(fileName string, cimFile *multipart.FileHeader, useFile *multipart.FileHeader, drawType string) (*api2.DrawLowVoltageAreasVO, error) {
	// 编码
	fileContent, err := compressAndEncodeFile(cimFile)
	if err != nil {
		return nil, errors.Wrap(err, "压缩编码CIM文件失败")
	}
	usfContent, err := compressAndEncodeFile(useFile)
	if err != nil {
		return nil, errors.Wrap(err, "压缩编码USF文件失败")
	}
	measurementConfigs, err := s.buildMeasurementConfigArgs(cimFile, enums.DrawTypeEnum(drawType), false)
	if err != nil {
		return nil, errors.Wrap(err, "构造量测请求参数失败")
	}
	// 创建入参
	drawBatchArgs := &api2.DrawLowVoltageAreas{
		MeasurementConfigs: measurementConfigs,
		Configs: map[string]interface{}{
			"DONT_MERGE_COMBINE_SWITCH": viper.GetBool("yt.dontMergeCombineSwitch"),
			"SKIP_SHAPE_NAME":           viper.GetString("yt.skipShapeName"),
		},
	}
	fr, err := cimFile.Open()
	if err != nil {
		return nil, err
	}
	defer fr.Close()
	// 构建模型文件
	modelFile, err := s.getModelFileWithUSFs(fr, fileName, fileContent, usfContent)
	if err != nil {
		return nil, err
	}
	drawBatchArgs.ModelFile = modelFile

	// Dubbo 调用
	responseList, err := yuntuclient.NewYunTuHttpClient().DrawLowVoltageAreas([]*api2.DrawLowVoltageAreas{drawBatchArgs})
	if err != nil {
		log.Errorf("增量自动成图调用失败: %v", err)
		return nil, err
	}
	if len(responseList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "云图自动成图dubbo接口返回为空")
	}

	return responseList[0], nil
}
func (s *topoGraphService) getModelFileWithUSFs(fr io.Reader, fileName, fileContent, usfContent string) (*api2.ModelFileWithUSF, error) {
	modelFile := &api2.ModelFileWithUSF{
		ModelFile: api2.ModelFile{
			FileName:    fileName,
			FileContent: fileContent,
		},
		UsfContent: usfContent,
	}

	// 解析 CIM 文件
	idPropertiesMap, err := s.parseCimFile(fr)
	if err != nil {
		return nil, err
	}

	// 获取已投运台区变压器ID列表
	transformerMap := make(map[string]*api2.PowerTransformerDTO)
	lineIds := make([]string, 0)
	for _, properties := range idPropertiesMap {
		if properties["type"] == "Feeder" {
			lineIds = append(lineIds, properties["id"])
		}
	}

	powerTransformerDTOS, err := yfkclient.NewYfkHttpClient().EquipmentService().QueryRadioAreaPTFList(lineIds)
	if err != nil {
		return nil, err
	}

	for _, dto := range powerTransformerDTOS {
		transformerMap[dto.PowerTransformerId] = dto
	}

	userInfoConfig := make([]*api2.GraphicsUserInfoConfigs, 0)
	newEnergyInfoConfigs := make([]*api2.NewEnergyInfoConfigs, 0)
	for inServicePowerTransformId, inServicePowerTransform := range transformerMap {
		areaMrid := inServicePowerTransform.RadioAreaMrid
		// 获取专变用户信息
		userInfoConfigTemp, err := s.buildGraphicsUserInfoConfigsByLowVoltageAreasInfo(api.LowVoltageAreasInfo{
			LowVoltageAreaId:         areaMrid,
			BelongToPowerTransformer: inServicePowerTransformId,
		}, 2)
		// 获取专变新能源设备配置信息
		newEnergyInfoConfigsTemp, err := s.buildNewEnergyInfoConfigs(inServicePowerTransformId, 2)
		if err != nil {
			return nil, err
		}

		userInfoConfig = append(userInfoConfig, userInfoConfigTemp...)
		newEnergyInfoConfigs = append(newEnergyInfoConfigs, newEnergyInfoConfigsTemp...)
	}

	modelFile.UserInfoConfigs = userInfoConfig
	modelFile.NewEnergyInfoConfigs = newEnergyInfoConfigs

	return modelFile, nil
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

// buildDirectoryPath 构建目录完整路径
// 使用已加载的目录映射，逐级向上查找父目录，避免重复查询数据库
func (s *topoGraphService) buildDirectoryPath(directoryId int64, directoryMap map[int64]*tfiledirectory.TFileDirectory) string {
	if directoryId <= 0 {
		return ""
	}

	var pathSegments []string
	visitedIds := make(map[int64]bool)
	currentId := directoryId

	// 使用循环代替递归，逐级向上查找父目录
	for currentId > 0 && !visitedIds[currentId] {
		visitedIds[currentId] = true

		current, ok := directoryMap[currentId]
		if !ok {
			break // 遇到无效ID时终止
		}

		// 将目录名插入到路径最前面
		if current.DirectoryName != nil {
			pathSegments = append([]string{*current.DirectoryName}, pathSegments...)
		}

		// 获取父目录ID
		if current.ParentID != nil {
			currentId = *current.ParentID
		} else {
			currentId = 0
		}

		// 防御循环引用
		if currentId > 0 && visitedIds[currentId] {
			log.Errorf("目录结构存在循环引用，循环节点ID：%d", currentId)
			break
		}
	}

	if len(pathSegments) == 0 {
		return ""
	}
	return strings.Join(pathSegments, "/")
}

// BatchImport 批量上传文件
// cim + svg 文件
// usf 文件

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
			usfMultipartFile, _ := createMultipartFile(fileName, ".usf", usfData)
			svgMultipartFile, _ := createMultipartFile(fileName, ".svg", svgData)

			// 本地存储USF和SVG文件
			usfFile, _ := s.storeFileLocally(usfMultipartFile, enums.TopoFileTypeUSF)
			svgFile, _ := s.storeFileLocally(svgMultipartFile, enums.TopoFileTypeSVG)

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
			if ok, _ := yfkclient.NewYfkHttpClient().BaseElectricityUserService().UserBindGraph(userGraphIDStr, userGraphIDStr); ok {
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
func (s *topoGraphService) buildDrawBatchApiRequestArgs(req *api.BatchUploadCIMFileReq) ([]*api2.DrawBatchReq, error) {
	var svgFiles []*multipart.FileHeader
	var cimFiles []*multipart.FileHeader

	// 分离 svg 和 xml 文件
	for _, file := range req.Files {
		originalFilename := file.Filename
		dotIndex := strings.LastIndex(originalFilename, ".")
		if dotIndex == -1 {
			continue
		}
		suffix := strings.ToLower(originalFilename[dotIndex+1:])
		if suffix == "svg" {
			svgFiles = append(svgFiles, file)
		}
		if suffix == "xml" {
			cimFiles = append(cimFiles, file)
		}
	}

	var drawBatchArgsList []*api2.DrawBatchReq

	// 为每个 CIM 文件创建参数
	for _, file := range cimFiles {
		args := &api2.DrawBatchReq{}

		// 设置 algorithmConfig
		algoConfig := map[string]interface{}{
			"DONT_MERGE_COMBINE_SWITCH": viper.GetBool("yt.dontMergeCombineSwitch"),
			"SKIP_SHAPE_NAME":           viper.GetString("yt.skipShapeName"),
		}
		args.AlgorithmConfig = algoConfig

		// 设置 algorithmType
		switch req.DrawType {
		case enums.LOWVOLTAGEAREAS:
			args.AlgorithmType = "COMPRESS_TREE"
			if req.GenUserGraphFlag {
				args.AlgorithmType = "COMPRESS_TREE_USER"
			}
		case enums.FEEDLOWVOLTAGEAREASUSER:
			args.AlgorithmType = "FEEDER_LOWVOLTAGEAREAS"
		case enums.TIE:
			args.AlgorithmType = "CIM_FEEDER_INTERCONNECTION"
		default:
			args.AlgorithmType = "COMMON_SDRAW"
		}

		// 设置 drawType
		args.DrawType = req.DrawType
		if req.DrawType == enums.LOWVOLTAGEAREAS && req.GenUserGraphFlag {
			args.DrawType = "USERLOWVOLTAGEAREAS"
		}

		// 设置 measurementConfigs
		measurementConfigs, err := s.buildMeasurementConfigArgs(file, req.DrawType, false)
		if err != nil {
			return nil, err
		}
		log.Infof("自动成图量测传参：%v", measurementConfigs)
		args.MeasurementConfigs = measurementConfigs

		// 编码 CIM 文件
		fileContent, err := compressAndEncodeFile(file)
		if err != nil {
			return nil, errors.Wrap(err, "cim编码失败")
		}

		// 查找对应的 SVG 文件
		originalFilename := file.Filename
		dotIndex := strings.LastIndex(originalFilename, ".")
		fileName := originalFilename[:dotIndex]

		var svgFileContent string
		for _, svgFile := range svgFiles {
			svgName := svgFile.Filename[:strings.LastIndex(svgFile.Filename, ".")]
			if fileName == svgName {
				svgFileContent, err = compressAndEncodeFile(svgFile)
				if err != nil {
					return nil, errors.Wrap(err, "svg编码失败")
				}
				break
			}
		}

		// 设置 modelFiles
		modelFiles, err := s.buildModelFiles(file, fileName, fileContent, svgFileContent, req.DrawType, req.GenUserGraphFlag)
		if err != nil {
			return nil, err
		}
		args.ModelFiles = modelFiles

		// 设置返回选项
		args.ReturnOutput = true
		args.ReturnSvg = true

		drawBatchArgsList = append(drawBatchArgsList, args)
	}
	return drawBatchArgsList, nil
}

// buildMeasurementConfigArgs 构造量测配置参数
func (s *topoGraphService) buildMeasurementConfigArgs(file *multipart.FileHeader, drawType enums.DrawTypeEnum, reFreshFlag bool) ([]*api2.MeasurementConfigArgs, error) {
	var measurementConfigArgsList []*api2.MeasurementConfigArgs
	fr, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer fr.Close()
	idPropertiesMap, err := s.parseCimFile(fr)
	if err != nil {
		return nil, err
	}
	type measurementConfig struct {
		models           []*api2.ModelXML
		measurementType  string
		measurementName  string
		measurementGroup string
		skipCondition    bool
	}
	// 这里是为了清理没有绑定二次设备的量测配置
	if reFreshFlag && drawType == enums.FEEDER {
		var lineIds []string
		for _, properties := range idPropertiesMap {
			if properties["type"] == "Feeder" {
				lineIds = append(lineIds, properties["id"])
			}
		}
		dataList, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().ListAllBindSecondEquipment(&api2.BindSecondFeederDTO{
			FeederMrids: lineIds,
		})
		if err != nil {
			log.Infof("调用ListAllBindSecondEquipment获取量测异常%+v", err)
			dataList = []*api2.BindSecondEquipment{}
		}
		for _, dataNode := range dataList {
			measurementConfigArgs := &api2.MeasurementConfigArgs{
				TargetCimId:   dataNode.Mrid,
				TargetPsrName: dataNode.Name,
			}
			var configItems []*api2.ConfigItem

			// 量测点配置
			measurementConfigs := []measurementConfig{
				{dataNode.ObjectModelDigital, "1", "遥信", "YX", false},
				{dataNode.ObjectModelAnalog, "2", "遥测", "YC", false},
				{dataNode.ObjectModelCalculate, "6", "遥测", "YC", false},
				{dataNode.ObjectModelControl, "3", "遥信", "YX", false},
				{dataNode.ObjectModelStatics, "7", "遥测", "YC", false},
			}

			// 处理所有量测点类型
			for _, cfg := range measurementConfigs {
				configItems = append(configItems, s.buildConfigItems(cfg.models, cfg.measurementType, cfg.measurementName, cfg.measurementGroup)...)
			}

			// 排序
			s.sortConfigItems(configItems)

			measurementConfigArgs.ConfigItems = configItems
			if len(configItems) == 0 {
				continue
			}
			measurementConfigArgsList = append(measurementConfigArgsList, measurementConfigArgs)
		}
	}
	modelList, err := yfkclient.NewYfkHttpClient().BaseEquipmentTypeService().QueryModel()
	if err != nil {
		log.Infof("调用QueryModel获取量测异常%-v", err)
		modelList = []*api2.BaseEquipmentTypeDto{}
	}
	// 处理 modelList，生成 MeasurementConfigArgs
	for _, dataNode := range modelList {
		measurementConfigArgs := &api2.MeasurementConfigArgs{
			TargetPsrType: "PD_" + dataNode.PsrtypeId,
			TargetPsrName: dataNode.Name,
		}
		var configItems []*api2.ConfigItem

		// 量测点配置：类型 -> (measurementType, measurementTypeName, measurementTypeGroup)
		measurementConfigs := []measurementConfig{
			{dataNode.ObjectModelDigital, "1", "遥信", "YX", false},
			{dataNode.ObjectModelAnalog, "2", "遥测", "YC", reFreshFlag}, // reFreshFlag为true时跳过
			{dataNode.ObjectModelCalculate, "6", "遥测", "YC", false},
			{dataNode.ObjectModelControl, "3", "遥信", "YX", false},
			{dataNode.ObjectModelStatics, "7", "遥测", "YC", false},
		}

		// 处理所有量测点类型
		for _, cfg := range measurementConfigs {
			if cfg.skipCondition {
				continue
			}
			configItems = append(configItems, s.buildConfigItems(cfg.models, cfg.measurementType, cfg.measurementName, cfg.measurementGroup)...)
		}

		// 排序 configItems
		s.sortConfigItems(configItems)

		measurementConfigArgs.ConfigItems = configItems
		if len(configItems) == 0 {
			continue
		}
		measurementConfigArgsList = append(measurementConfigArgsList, measurementConfigArgs)
	}

	// 这里需要对出线开关做特殊处理，给一个空的量测配置项，指定出线开关的id
	// 至于为什么需要这样处理已经无法追溯了
	// 据了解这里是为解决现场的特殊需求
	// 不动原有的出线开关量测配置,原来是什么样就是什么样
	if drawType == enums.FEEDER {
		var specialBreakerIds []string
		for id, properties := range idPropertiesMap {
			if properties["type"] != "Breaker" {
				continue
			}
			equipmentContainer := properties["EquipmentContainer"]
			if equipmentContainer == "" {
				continue
			}
			containerProperties, ok := idPropertiesMap[equipmentContainer]
			if !ok {
				continue
			}
			psrType := containerProperties["PSRType"]
			if psrType == "PD_30000000" {
				// 父容器为变电站：出线开关
				specialBreakerIds = append(specialBreakerIds, id)
			}
		}
		// 添加特殊断路器的量测配置
		for _, specialBreaker := range specialBreakerIds {
			specialBreakerConfigArgs := &api2.MeasurementConfigArgs{
				TargetCimId: specialBreaker,
				ConfigItems: []*api2.ConfigItem{},
			}
			measurementConfigArgsList = append(measurementConfigArgsList, specialBreakerConfigArgs)
		}
	}
	// 添加低压台区上方变压器的量测
	if drawType == enums.LOWVOLTAGEAREAS {
		// 获取低压台区信息
		lowVoltageAreasInfo := s.getLowVoltageAreasInfo(idPropertiesMap)
		lowVoltageAreasBreakerConfigArgs := &api2.MeasurementConfigArgs{}
		var lowVoltageAreasBreakerConfigItems []*api2.ConfigItem

		if lowVoltageAreasInfo != nil && len(lowVoltageAreasInfo.BreakerInfoMap) > 0 {
			lowVoltageAreasBreakerConfigArgs.TargetCimId = lowVoltageAreasInfo.BreakerInfoMap["id"]
			breakerPsrType := lowVoltageAreasInfo.BreakerInfoMap["PSRType"]
			for _, item := range measurementConfigArgsList {
				if item.TargetPsrType != "" && item.TargetPsrType == breakerPsrType {
					for _, configItem := range item.ConfigItems {
						if configItem.MeasurementTypeGroup == "YX" {
							lowVoltageAreasBreakerConfigItems = append(lowVoltageAreasBreakerConfigItems, configItem)
						}
					}
				}
			}
			lowVoltageAreasBreakerConfigArgs.ConfigItems = lowVoltageAreasBreakerConfigItems
			measurementConfigArgsList = append(measurementConfigArgsList, lowVoltageAreasBreakerConfigArgs)
		}
	}
	return measurementConfigArgsList, nil
}

// buildConfigItems 根据ModelXML列表构建ConfigItem列表
func (s *topoGraphService) buildConfigItems(models []*api2.ModelXML, measurementType, measurementTypeName, measurementTypeGroup string) []*api2.ConfigItem {
	if models == nil {
		return nil
	}

	var configItems []*api2.ConfigItem
	for _, model := range models {
		if model != nil && model.Display != nil && *model.Display {
			configItem := &api2.ConfigItem{
				MeasurementCode:      model.Name,
				MeasurementName:      model.Desc,
				MeasurementUnit:      model.Unit,
				MeasurementLabel:     model.Symbol,
				SubTypeId:            strconv.Itoa(model.MeasType),
				MeasurementType:      measurementType,
				MeasurementTypeName:  measurementTypeName,
				MeasurementTypeGroup: measurementTypeGroup,
			}
			configItems = append(configItems, configItem)
		}
	}
	return configItems
}

// buildModelFiles 获取模型文件
func (s *topoGraphService) buildModelFiles(file *multipart.FileHeader, fileName string, fileContent string, svgFileContent string, drawType enums.DrawTypeEnum, genUserGraphFlag bool) ([]*api2.ModelFile, error) {
	var modelFiles []*api2.ModelFile
	modelFile := &api2.ModelFile{
		FileName:    fileName,
		FileContent: fileContent,
	}
	if svgFileContent != "" {
		modelFile.SvgFileContent = svgFileContent
	}
	// 解析 CIM 文件获取 idPropertiesMap
	fr, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer fr.Close()
	idPropertiesMap, err := s.parseCimFile(fr)
	if err != nil {
		return nil, err
	}
	// 低压台区图
	if drawType == enums.LOWVOLTAGEAREAS {
		// 获取变电站数据
		lowVoltageAreasInfo := s.getLowVoltageAreasInfo(idPropertiesMap)
		modelFile.LowVoltageAreasPowerTransformId = lowVoltageAreasInfo.BelongToPowerTransformer

		collect := make(map[string]interface{})
		if lowVoltageAreasInfo.BreakerInfoMap != nil && len(lowVoltageAreasInfo.BreakerInfoMap) > 0 {
			for k, v := range lowVoltageAreasInfo.BreakerInfoMap {
				collect[k] = v
			}
		}
		modelFile.ParentLowVoltageAreasBreakerInfo = collect
		// 获取用户信息(区分是否生成用户图，获取用户信息的方式不同)
		var userInfoConfig []*api2.GraphicsUserInfoConfigs
		if genUserGraphFlag {
			// 用户信息
			userInfoConfig, _ = s.buildGraphicsUserInfoConfigsByLowVoltageAreasInfo(*lowVoltageAreasInfo, 1)
			// 新能源设备配置信息
			newEnergyInfoConfigs, err := s.buildNewEnergyInfoConfigs(lowVoltageAreasInfo.LowVoltageAreaId, 1)
			if err != nil {
				return nil, err
			}
			allShellBreaker, err := s.getAllShellBreaker(lowVoltageAreasInfo.LowVoltageAreaId, 1)
			if err != nil {
				return nil, err
			}
			modelFile.EquipmentConfigs = allShellBreaker
			modelFile.NewEnergyInfoConfigs = newEnergyInfoConfigs
		} else {
			// 非用户图，从CIM文件中提取低压台区用户信息
			lowVoltageAreaUserInfo := s.getLowVoltageAreaUserInfo(idPropertiesMap)
			userInfoConfig, err = s.buildGraphicsUserInfoConfigs(lowVoltageAreaUserInfo)
			if err != nil {
				return nil, err
			}
		}
		modelFile.UserInfoConfigs = userInfoConfig
	}
	// 馈线图
	if drawType == enums.FEEDER {
		// 获取已投运台区变压器ID列表
		transformerMap := make(map[string]*api2.PowerTransformerDTO)
		var lineIds []string
		for _, properties := range idPropertiesMap {
			if properties["type"] == "Feeder" {
				lineIds = append(lineIds, properties["id"])
			}
		}
		// 调用接口查询台区变压器列表
		powerTransformerDTOS, err := yfkclient.NewYfkHttpClient().EquipmentService().QueryRadioAreaPTFList(lineIds)
		if err != nil {
			log.Infof("getModelFiles中queryRadioAreaPTFList接口，传参：%v，返回异常：%v", lineIds, err)
		} else {
			log.Infof("getModelFiles中queryRadioAreaPTFList接口，传参：%v，返回powerTransformerDTOS：%v", lineIds, powerTransformerDTOS)
			for _, dto := range powerTransformerDTOS {
				if _, exists := transformerMap[dto.PowerTransformerId]; !exists {
					transformerMap[dto.PowerTransformerId] = dto
				}
			}
		}
		var userInfoConfig []*api2.GraphicsUserInfoConfigs
		var newEnergyInfoConfigs []*api2.NewEnergyInfoConfigs

		for powerTransformerId, dto := range transformerMap {
			areaMrid := dto.RadioAreaMrid
			// 获取专变用户信息
			userInfoConfigTemp, err := s.buildGraphicsUserInfoConfigsByLowVoltageAreasInfo(api.LowVoltageAreasInfo{
				LowVoltageAreaId:         areaMrid,
				BelongToPowerTransformer: powerTransformerId,
			}, 2)
			if err != nil {
				log.Infof("获取专变用户信息异常：%v", err)
			}

			// 获取专变新能源设备配置信息
			newEnergyInfoConfigsTemp, err := s.buildNewEnergyInfoConfigs(powerTransformerId, 2)
			if err != nil {
				log.Infof("获取专变新能源设备配置信息异常：%v", err)
			}

			userInfoConfig = append(userInfoConfig, userInfoConfigTemp...)
			newEnergyInfoConfigs = append(newEnergyInfoConfigs, newEnergyInfoConfigsTemp...)
		}
		modelFile.UserInfoConfigs = userInfoConfig
		modelFile.NewEnergyInfoConfigs = newEnergyInfoConfigs
	}
	modelFiles = append(modelFiles, modelFile)
	return modelFiles, nil
}

// getAllShellBreaker 获取所有壳断路器
func (s *topoGraphService) getAllShellBreaker(mrid string, t int) ([]*api2.EquipmentConfigs, error) {
	var equipmentConfigs []*api2.EquipmentConfigs

	allShellBreaker, err := yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetAllShellBreaker(mrid, t)
	if err != nil {
		log.Infof("调用云辅控接口GetAllShellBreaker返回异常，传参为：%s; %d, 异常：%v", mrid, t, err)
		return nil, err
	}

	for _, shellBreaker := range allShellBreaker {
		equipmentConfig := &api2.EquipmentConfigs{
			Mrid:       shellBreaker.Mrid,
			PointName:  shellBreaker.PointName,
			ParentMrid: shellBreaker.ParentMrid,
			ShapeName:  shellBreaker.ShapeName,
			Voltage:    shellBreaker.Voltage,
		}
		equipmentConfigs = append(equipmentConfigs, equipmentConfig)
	}

	return equipmentConfigs, nil
}

// sortConfigItems 根据 priorityOrder 排序 configItems
func (s *topoGraphService) sortConfigItems(configItems []*api2.ConfigItem) {
	// 从配置读取优先级顺序，默认值为 "TotW,TotVar,LinV_phsAB,A_phsA"
	priorityOrderStr := viper.GetString("yt.priorityOrder")
	if priorityOrderStr == "" {
		priorityOrderStr = "TotW,TotVar,LinV_phsAB,A_phsA"
	}
	priorityOrder := strings.Split(priorityOrderStr, ",")

	// 创建优先级映射
	priorityMap := make(map[string]int)
	for i, c := range priorityOrder {
		priorityMap[c] = i
	}

	// 排序
	sort.Slice(configItems, func(i, j int) bool {
		codeI := configItems[i].MeasurementUnit
		codeJ := configItems[j].MeasurementUnit

		indexI, okI := priorityMap[codeI]
		if !okI {
			indexI = math.MaxInt32
		}

		indexJ, okJ := priorityMap[codeJ]
		if !okJ {
			indexJ = math.MaxInt32
		}

		return indexI < indexJ
	})
}

func (s *topoGraphService) parseCimFile(fr io.Reader) (map[string]map[string]string, error) {
	idPropertiesMap := make(map[string]map[string]string)
	data, err := io.ReadAll(fr)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(data); err != nil {
		return nil, errors.WithStack(err)
	}

	root := doc.Root()
	if root == nil {
		return idPropertiesMap, nil
	}
	// getLocalName 获取本地名称（去掉命名空间前缀）
	var getLocalName = func(name string) string {
		parts := strings.SplitN(name, ":", 2)
		if len(parts) > 1 {
			return parts[1]
		}
		return name
	}
	// 遍历所有子元素
	for _, element := range root.ChildElements() {
		properties := make(map[string]string)

		// 获取类型（去掉命名空间前缀）
		typeName := getLocalName(element.Tag)
		properties["type"] = typeName

		// 获取rdf:ID或rdf:about属性
		id := element.SelectAttrValue("ID", "")
		if id == "" {
			id = element.SelectAttrValue("about", "")
		}
		if strings.HasPrefix(id, "#") {
			id = id[1:]
		}

		if id == "" {
			continue
		}

		properties["id"] = id

		// 处理Terminal类型的sequenceNumber
		if typeName == "Terminal" {
			parts := strings.Split(id, "_")
			if len(parts) > 0 {
				properties["sequenceNumber"] = parts[len(parts)-1]
			}
		}

		// 遍历子元素
		for _, child := range element.ChildElements() {
			// 获取键名（去掉命名空间前缀）
			key := child.Tag
			if idx := strings.LastIndex(key, "."); idx != -1 {
				key = key[idx+1:]
			}
			if idx := strings.LastIndex(key, ":"); idx != -1 {
				key = key[idx+1:]
			}
			// 获取文本内容或rdf:resource属性
			value := child.SelectAttrValue("resource", "")
			if value == "" {
				value = strings.TrimSpace(child.Text())
			}

			// 过滤IGNORE_PROPERTIES
			if _, ok := IgnoreProperties[key]; !ok {
				// 处理大写字母开头的key且value以#开头的情况
				if len(key) > 0 && unicode.IsUpper(rune(key[0])) &&
					len(value) > 0 && value[0] == '#' {
					properties[key] = value[1:]
				} else {
					properties[key] = value
				}
			}
		}

		idPropertiesMap[id] = properties
	}
	return idPropertiesMap, nil
}

// buildGraphicsUserInfoConfigsByLowVoltageAreasInfo 创造用户模型图元配置
func (s *topoGraphService) buildGraphicsUserInfoConfigsByLowVoltageAreasInfo(lowVoltageAreasInfo api.LowVoltageAreasInfo, t int) ([]*api2.GraphicsUserInfoConfigs, error) {
	var userInfoConfigs []*api2.GraphicsUserInfoConfigs
	var electricityUserGroupDTOs []*api2.ElectricityUserGroupDTO
	var err error
	var psrId string
	var psrName string
	// 台区
	if t == 1 {
		psrId = lowVoltageAreasInfo.BelongToPowerTransformer
		psrName = lowVoltageAreasInfo.BelongToPowerTransformerName
		// 调用配置服务获取用户信息
		electricityUserGroupDTOs, err = yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetUserDetailByRadioAreaMrid(lowVoltageAreasInfo.LowVoltageAreaId, 1)
		if err != nil {
			return userInfoConfigs, err
		}

	} else if t == 2 {
		// 变压器
		psrId = lowVoltageAreasInfo.LowVoltageAreaId
		psrName = lowVoltageAreasInfo.LowVoltageAreaId
		// 变压器
		electricityUserGroupDTOs, err = yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetUserDetailByRadioAreaMrid(lowVoltageAreasInfo.BelongToPowerTransformer, 2)
		if err != nil {
			return userInfoConfigs, err
		}

	} else {
		panic("buildGraphicsUserInfoConfigsByLowVoltageAreasInfo 不支持的类型：" + strconv.Itoa(t))
	}

	// 去重
	uniqueKeys := make(map[string]bool)
	var distinctElectricityUserGroupDTOs []*api2.ElectricityUserGroupDTO
	for _, dto := range electricityUserGroupDTOs {
		key := dto.Mrid + "_" + dto.Box
		if !uniqueKeys[key] {
			uniqueKeys[key] = true
			distinctElectricityUserGroupDTOs = append(distinctElectricityUserGroupDTOs, dto)
		}
	}

	// 获取配置标志
	loadSetFlag := true

	loadSetFlagRes, err := yfkclient.NewYfkHttpClient().SettingService().Page(1, 10, "regular_load_set_flag", "", "", "")
	if err != nil {
		log.Infof("settingDubbo.page接口异常：%v", err)
	} else if len(loadSetFlagRes) > 0 && loadSetFlagRes[0].Value != "" {
		loadSetFlag, _ = strconv.ParseBool(loadSetFlagRes[0].Value)
	}

	// 添加常规负荷集合
	if loadSetFlag && len(electricityUserGroupDTOs) > 0 && electricityUserGroupDTOs[0] != nil && electricityUserGroupDTOs[0].PureEnergy != "1" {
		normalLoadUser := &api2.ElectricityUserGroupDTO{
			Mrid:         lowVoltageAreasInfo.LowVoltageAreaId + "_normalLoad",
			Box:          "",
			Name:         "其他常规负荷集合",
			PsrId:        psrId,
			PsrName:      psrName,
			PsrType:      10001,
			Grade:        3,
			Type:         43,
			TypeName:     "普通用户",
			PureEnergy:   "0",
			PowerAddress: "其他常规负荷集合",
		}
		distinctElectricityUserGroupDTOs = append(distinctElectricityUserGroupDTOs, normalLoadUser)
	}

	// 按 psrId 分组
	userGroupsByPsrID := make(map[string][]*api2.ElectricityUserGroupDTO)
	for _, dto := range distinctElectricityUserGroupDTOs {
		if dto == nil {
			continue
		}
		if dto.PsrId == "" {
			dto.PsrId = psrId
		}
		userGroupsByPsrID[psrId] = append(userGroupsByPsrID[psrId], dto)
	}

	// 构建 GraphicsUserInfoConfigs
	for pId, userEntryValue := range userGroupsByPsrID {
		if pId == "" || len(userEntryValue) == 0 {
			continue
		}

		// 按 type 分组
		userTypeGroups := make(map[int][]*api2.ElectricityUserGroupDTO)
		for _, user := range userEntryValue {
			userTypeGroups[user.Type] = append(userTypeGroups[user.Type], user)
		}

		userInfoConfig := &api2.GraphicsUserInfoConfigs{
			PsrId:             userEntryValue[0].PsrId,
			PsrName:           userEntryValue[0].PsrName,
			PsrType:           strconv.Itoa(userEntryValue[0].PsrType),
			LowVoltageAreasId: lowVoltageAreasInfo.LowVoltageAreaId,
		}

		// 构建 UserGroup
		for userType, users := range userTypeGroups {
			userGroup := &api2.UserGroup{
				UserTypeId:   strconv.Itoa(userType),
				UserTypeName: users[0].TypeName,
			}

			// 填充用户详细信息
			for _, user := range users {
				userGroup.Users = append(userGroup.Users, &api2.User{
					Mrid:         user.Mrid,
					Name:         user.Name,
					Box:          user.Box,
					PowerAddress: user.PowerAddress,
					Grade:        strconv.Itoa(user.Grade),
				})
			}

			userInfoConfig.UserGroups = append(userInfoConfig.UserGroups, userGroup)
		}

		userInfoConfigs = append(userInfoConfigs, userInfoConfig)
	}

	return userInfoConfigs, nil
}
func (s *topoGraphService) buildGraphicsUserInfoConfigs(lowVoltageAreaUserInfoMap map[string]*api2.LowVoltageAreaUserInfo) ([]*api2.GraphicsUserInfoConfigs, error) {
	var userInfoConfigs []*api2.GraphicsUserInfoConfigs

	// 提取所有 userIds
	var allUserIds []string
	for _, userInfo := range lowVoltageAreaUserInfoMap {
		if userInfo != nil {
			allUserIds = append(allUserIds, userInfo.UserIds...)
		}
	}

	if len(allUserIds) == 0 {
		return userInfoConfigs, nil
	}

	// 调用 getUserDetail 方法获取用户信息
	electricityUserGroupDTOs, err := yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetUserDetail(allUserIds)
	if err != nil {
		log.Infof("getUserInfoConfig中GetUserDetail接口，传参：%v，返回异常：%v", allUserIds, err)
		return userInfoConfigs, err
	}
	log.Infof("getUserInfoConfig中GetUserDetail接口，传参：%v，返回electricityUserGroupDTOs：%v", allUserIds, electricityUserGroupDTOs)

	// 去重
	uniqueKeys := make(map[string]bool)
	var distinctElectricityUserGroupDTOs []*api2.ElectricityUserGroupDTO
	for _, dto := range electricityUserGroupDTOs {
		key := dto.Mrid + "_" + dto.Box
		if !uniqueKeys[key] {
			uniqueKeys[key] = true
			distinctElectricityUserGroupDTOs = append(distinctElectricityUserGroupDTOs, dto)
		}
	}

	// 将 distinctElectricityUserGroupDTOs 按 box 分组
	boxToUserDetailMap := make(map[string][]*api2.ElectricityUserGroupDTO)
	for _, dto := range distinctElectricityUserGroupDTOs {
		boxToUserDetailMap[dto.Box] = append(boxToUserDetailMap[dto.Box], dto)
	}

	// 构建 UserInfoConfig 对象
	userInfoConfigMap := make(map[string]*api2.GraphicsUserInfoConfigs)

	// 遍历 lowVoltageAreaUserInfoMap，根据 userIds 将数据分组
	for _, userInfo := range lowVoltageAreaUserInfoMap {
		if userInfo == nil {
			continue
		}

		psrId := userInfo.PsrId
		psrName := userInfo.PsrName
		psrType := userInfo.PsrType
		userIds := userInfo.UserIds

		// 根据 userIds 获取相应的用户信息
		var userDetails []*api2.ElectricityUserGroupDTO
		for _, userId := range userIds {
			userDetails = append(userDetails, boxToUserDetailMap[userId]...)
		}

		if len(userDetails) == 0 {
			continue
		}

		// 按用户的 type 进行分组
		userTypeGroups := make(map[int][]*api2.ElectricityUserGroupDTO)
		for _, user := range userDetails {
			userTypeGroups[user.Type] = append(userTypeGroups[user.Type], user)
		}

		// 构造 UserInfoConfig
		userInfoConfig, exists := userInfoConfigMap[psrId]
		if !exists || userInfoConfig == nil {
			userInfoConfig = &api2.GraphicsUserInfoConfigs{
				PsrId:      psrId,
				PsrName:    psrName,
				PsrType:    psrType,
				UserGroups: make([]*api2.UserGroup, 0),
			}
		}

		// 将根据 type 分组的用户信息构建成 UserGroup
		for userType, users := range userTypeGroups {
			if len(users) == 0 {
				continue
			}

			userGroup := &api2.UserGroup{
				UserTypeId:   strconv.Itoa(userType),
				UserTypeName: users[0].TypeName,
			}

			// 填充用户详细信息
			for _, user := range users {
				userGroup.Users = append(userGroup.Users, &api2.User{
					Mrid:         user.Mrid,
					Name:         user.Name,
					Box:          user.Box,
					PowerAddress: user.PowerAddress,
					Grade:        strconv.Itoa(user.Grade),
				})
			}

			// 添加到 UserInfoConfig 中
			userInfoConfig.UserGroups = append(userInfoConfig.UserGroups, userGroup)
		}

		// 将 UserInfoConfig 放入 map 中，按 psrId 分组
		userInfoConfigMap[psrId] = userInfoConfig
	}

	// 返回按 psrId 分组的 UserInfoConfig 列表
	for _, config := range userInfoConfigMap {
		userInfoConfigs = append(userInfoConfigs, config)
	}

	return userInfoConfigs, nil
}

func (s *topoGraphService) buildNewEnergyInfoConfigs(id string, t int) ([]*api2.NewEnergyInfoConfigs, error) {
	var newEnergyInfoConfigs []*api2.NewEnergyInfoConfigs
	// 调用配置服务方法获取新能源设备配置信息
	newEnergyInfoConfigDTOs, err := yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetUserAndEquipmentDetail(id, t)
	if err != nil {
		return newEnergyInfoConfigs, err
	}
	// 预编译正则表达式
	namePattern := regexp.MustCompile(`(\d+)#|#(\d+)`)
	var extractNamePrefix = func(fullName string) string {
		if fullName == "" {
			return ""
		}
		index := strings.Index(fullName, "_")
		if index > 0 {
			return fullName[:index]
		}
		return fullName
	}

	for _, dto := range newEnergyInfoConfigDTOs {
		newEnergyInfoConfig := &api2.NewEnergyInfoConfigs{
			UserId:   dto.UserId,
			UserName: dto.UserName,
			PsrId:    dto.PsrId,
			PsrName:  dto.PsrName,
			PsrType:  dto.PsrType,
		}

		var newEnergyGroups []*api2.NewEnergyGroup
		for _, groupDTO := range dto.NewEnergyGroups {
			newEnergyGroup := &api2.NewEnergyGroup{
				NewEnergyTypeId:   groupDTO.NewEnergyTypeId,
				NewEnergyTypeName: groupDTO.NewEnergyTypeName,
			}

			var newEnergies []*api2.NewEnergy
			var tempNewEnergys []*api2.NewEnergy

			for _, temp := range groupDTO.NewEnergys {
				newEnergy := &api2.NewEnergy{
					Mrid: temp.Mrid,
					Name: temp.Name,
				}

				if temp.ChargingGunCount == 0 {
					newEnergy.NewEnergySubType = 0
					newEnergies = append(newEnergies, newEnergy)
				} else if temp.ChargingGunCount == 1 {
					newEnergy.NewEnergySubType = 1
					newEnergySubInfo := &api2.ChargingGunInfo{
						Mrid: temp.Mrid + "_1",
						Name: "1#枪",
					}
					newEnergy.NewEnergySubInfos = []*api2.ChargingGunInfo{newEnergySubInfo}
					newEnergies = append(newEnergies, newEnergy)
				} else if temp.ChargingGunCount == 2 {
					newEnergy.NewEnergySubType = 2
					subInfo1 := &api2.ChargingGunInfo{
						Mrid: temp.Mrid + "_1",
						Name: "1#枪",
					}
					subInfo2 := &api2.ChargingGunInfo{
						Mrid: temp.Mrid + "_2",
						Name: "2#枪",
					}
					newEnergy.NewEnergySubInfos = []*api2.ChargingGunInfo{subInfo1, subInfo2}
					newEnergies = append(newEnergies, newEnergy)
				} else if temp.ChargingGunCount == 3 {
					tempNewEnergys = append(tempNewEnergys, temp)
				}
			}

			if len(tempNewEnergys) > 0 {
				// 按名称前缀分组
				groupedByPrefix := make(map[string][]*api2.NewEnergy)
				for _, energy := range tempNewEnergys {
					prefix := extractNamePrefix(energy.Name)
					groupedByPrefix[prefix] = append(groupedByPrefix[prefix], energy)
				}

				for prefix, energies := range groupedByPrefix {
					transformedEnergy := &api2.NewEnergy{
						Mrid:             strconv.FormatUint(idutil.GetIntID(), 10),
						Name:             prefix,
						NewEnergySubType: 3,
					}

					var subInfos []*api2.ChargingGunInfo
					for _, energy := range energies {
						subInfo := &api2.ChargingGunInfo{
							Mrid: energy.Mrid,
							Name: energy.Name,
						}
						subInfos = append(subInfos, subInfo)
					}
					transformedEnergy.NewEnergySubInfos = subInfos
					newEnergies = append(newEnergies, transformedEnergy)
				}
			}
			var extractNumberFromName = func(name string, pattern *regexp.Regexp) int {
				matches := pattern.FindStringSubmatch(name)
				if len(matches) > 1 {
					// 优先提取 "数字#" 模式
					if matches[1] != "" {
						num, _ := strconv.Atoi(matches[1])
						return num
					}
					// 否则提取 "#数字" 模式
					if len(matches) > 2 && matches[2] != "" {
						num, _ := strconv.Atoi(matches[2])
						return num
					}
				}
				return math.MaxInt32 // 未找到则排在最后
			}
			// 按名称中的数字排序
			sort.Slice(newEnergies, func(i, j int) bool {
				numI := extractNumberFromName(newEnergies[i].Name, namePattern)
				numJ := extractNumberFromName(newEnergies[j].Name, namePattern)
				return numI < numJ
			})

			newEnergyGroup.NewEnergys = newEnergies
			newEnergyGroups = append(newEnergyGroups, newEnergyGroup)
		}

		newEnergyInfoConfig.NewEnergyGroups = newEnergyGroups
		newEnergyInfoConfigs = append(newEnergyInfoConfigs, newEnergyInfoConfig)
	}

	return newEnergyInfoConfigs, nil
}
func (s *topoGraphService) executeAutoDraw(req *api.BatchUploadCIMFileReq) (map[string]*api2.DrawBatchResp, error) {
	params, err := s.buildDrawBatchApiRequestArgs(req)
	if err != nil {
		return nil, err
	}
	responseList, err := yuntuclient.NewYunTuHttpClient().DrawBatch(params)
	if err != nil {
		return nil, err
	}
	if len(responseList) == 0 {
		return nil, errors.New("云图自动成图dubbo接口：iDubboAutoDrawService.drawBatch返回为空")
	}

	log.Infof("批量成图iDubboAutoDrawService.drawBatch接口返回参数为：%v", responseList)
	// 以fileName为key创建映射
	var m = map[string]*api2.DrawBatchResp{}
	for idx := range responseList {
		key := responseList[idx].SrcName
		m[key] = responseList[idx]
	}
	return m, nil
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
func (s *topoGraphService) getLowVoltageAreasInfo(idPropertiesMap map[string]map[string]string) *api.LowVoltageAreasInfo {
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
func (s *topoGraphService) getLowVoltageAreaUserInfo(idPropertiesMap map[string]map[string]string) map[string]*api2.LowVoltageAreaUserInfo {
	lowVoltageAreaUserInfoMap := make(map[string]*api2.LowVoltageAreaUserInfo)

	// 获取EnergyConsumerPsrType配置（从viper读取，逗号分隔的字符串）
	energyConsumerPsrTypeStr := viper.GetString("usf.energyConsumerPsrType")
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
func (s *topoGraphService) storeFileLocally(file *multipart.FileHeader, topoFileType enums.TopoFileTypeEnum) (*api.OssFile, error) {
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
		Domain:        getLocalDirectory(),
		FilePath:      filePath,
		Name:          fileName,
		Size:          file.Size,
		PutTime:       time.Now(),
		ContentType:   file.Header.Get("Content-Type"),
		FileDirectory: dir,
	}, nil
}

func (s *topoGraphService) getDirectory(topoFileType enums.TopoFileTypeEnum) string {
	dir := getLocalDirectory()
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

// usf文件转成 cim、svg 文件
func (s *topoGraphService) usfConverter(file *multipart.FileHeader, isGetCim, isGetSvg bool) ([]*multipart.FileHeader, error) {
	var multipartFiles []*multipart.FileHeader

	fileName := file.Filename
	dotIndex := strings.LastIndex(fileName, ".")
	if dotIndex == -1 {
		return nil, errors.New("文件名缺少后缀")
	}
	fileN := fileName[:dotIndex] // 获取文件名（不含后缀）
	usfData, err := compressAndEncodeFile(file)
	if err != nil {
		return nil, err
	}

	req := api2.UsfConvertRequest{
		Compress:         true,
		ReturnCim:        isGetCim,
		ReturnSvg:        isGetSvg,
		GzipAndBase64Usf: usfData,
	}
	respData, err := yuntuclient.NewYunTuHttpClient().GenerateCim(&req)
	if err != nil {
		return nil, errors.New("云图dubbo接口CimTransService.generateCim()返回为空")
	}
	genFile := func(suffix string, data string) error {
		// CIM文件内容
		cimStr, err := decodeBase64AndUnzip(data)
		if err != nil {
			return err
		}
		f, err := createMultipartFile(fileN, suffix, cimStr)
		if err != nil {
			return err
		}
		multipartFiles = append(multipartFiles, f)
		return nil
	}
	if isGetCim {
		if err := genFile(".xml", respData.CimStr); err != nil {
			return nil, err
		}
	}

	if isGetSvg {
		if err := genFile(".svg", respData.SvgStr); err != nil {
			return nil, err
		}
	}
	return multipartFiles, nil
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

	f, err := s.usfConverter(usfFile, false, true)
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
		ossFile, _ := s.storeFileLocally(file, fType)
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
