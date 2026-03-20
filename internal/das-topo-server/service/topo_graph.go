package service

import (
	"context"
	"database/sql"
	"fmt"
	"git.utapp.cn/das-go/internal/das-topo-server/api"
	"git.utapp.cn/das-go/internal/das-topo-server/enums"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/ttopofile"
	"git.utapp.cn/das-go/internal/das-topo-server/model/das-topo-hb/ttopograph"
	"git.utapp.cn/das-go/internal/das-topo-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	api2 "git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/utilx/idutil"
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
	"time"
	"unicode"
)

type TopoGraphService interface {
	GraphPageQuery(ctx context.Context, req *api.TopoGraphReq) ([]*api.TopoGraphVO, int64, error)
	DelGraph(ctx context.Context, dto api.TopoGraphVO) (bool, error)
	DelGraphs(ctx context.Context, graphIds []string) (bool, error)
	BatchImport(ctx context.Context, req *api.BatchImportReq) ([]string, error)
	UploadCIMFiles(ctx context.Context, req *api.BatchUploadCIMFileReq) (*api.BatchUploadResultVO, error)
}

type topoGraphService struct {
	repo          store.TopoGraphRepository
	store         store.Factory
	graphModelSrv GraphModelService
	topoFileSrv   TopoFileService
}

func newTopoGraphService(store store.Factory, repo store.TopoGraphRepository, graphModelSrv GraphModelService, topoFileSrv TopoFileService) TopoGraphService {
	return &topoGraphService{
		store:         store,
		repo:          repo,
		graphModelSrv: graphModelSrv,
		topoFileSrv:   topoFileSrv,
	}
}

func (s *topoGraphService) GraphPageQuery(ctx context.Context, req *api.TopoGraphReq) ([]*api.TopoGraphVO, int64, error) {
	list, total, err := s.repo.Page(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	var result []*api.TopoGraphVO
	for _, item := range list {
		result = append(result, (&api.TopoGraphVO{}).FromModel(item))
	}
	return result, total, nil
}
func (s *topoGraphService) DelGraph(ctx context.Context, dto api.TopoGraphVO) (bool, error) {
	if dto.ID == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "图ID不能为空")
	}

	id, err := strconv.ParseInt(dto.ID, 10, 64)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "图ID格式错误")
	}

	// 开启事务
	var success bool
	err = s.store.WithTransaction(func(tx store.Factory) error {
		// 1. 删除图
		result, err := tx.TopoGraphRepository().DelGraph(ctx, id)
		if err != nil {
			return err
		}
		success = result

		// 2. 删除关联文件
		if err := tx.TopoFileRepository().RemoveByGraphId(ctx, id); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return false, err
	}

	// 3. 异步清理图模型（事务外）
	go func(graphId int64) {
		defer func() {
			if r := recover(); r != nil {
				log.Errorf("异步清理图模型panic: %v", r)
			}
		}()

		// 先删除原来的图模型
		if err := s.graphModelSrv.CleanModel(ctx, strconv.FormatInt(graphId, 10)); err != nil {
			log.Errorf("删除旧的模型数据失败：%v", err)
		}
	}(id)

	return success, nil
}

func (s *topoGraphService) DelGraphs(ctx context.Context, graphIds []string) (bool, error) {
	if len(graphIds) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "图ID列表不能为空")
	}
	go func() {
		for _, graphId := range graphIds {
			// 删除图模型
			if err := s.graphModelSrv.CleanModel(ctx, graphId); err != nil {
				log.Errorf("删除模型数据失败：%v", err)
			}
		}
	}()
	return s.repo.DelGraphs(ctx, graphIds)
}

// BatchImport 批量上传文件
// cim + svg 文件
// usf 文件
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
				graphEntity := &ttopograph.TTopoGraph{
					GraphName:      graphName,
					DirectoryID:    sql.NullInt64{Int64: req.DirectoryID, Valid: true},
					DelTag:         sql.NullInt64{Int64: 0, Valid: true},
					CurrentVersion: sql.NullInt64{Int64: 1, Valid: true},
					DrawType:       sql.NullString{String: req.DrawType, Valid: true},
					GraphStatus:    sql.NullString{String: "UN_GEN", Valid: true},
					UpdateTime:     sql.NullTime{Time: now, Valid: true},
					CreateTime:     sql.NullTime{Time: now, Valid: true},
				}
				if req.UpdateBy != "" {
					graphEntity.UpdateBy = sql.NullString{String: req.UpdateBy, Valid: true}
				}
				if _, err := tx.TopoGraphRepository().Save(ctx, graphEntity); err != nil {
					return err
				}
			} else {
				// 更新记录
				if graphEntity.DirectoryID.Int64 != req.DirectoryID {
					tips = append(tips, fmt.Sprintf("图【%s】存在于其他文件夹", graphName))
					continue
				}
				graphEntity.UpdateTime = sql.NullTime{Time: now, Valid: true}
				graphEntity.UpdateBy = sql.NullString{String: req.UpdateBy, Valid: true}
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
					FilePath:      sql.NullString{String: ossFile.FilePath, Valid: true},
					FileDirectory: sql.NullString{String: ossFile.FileDirectory, Valid: true},
					OriginalName:  sql.NullString{String: ossFile.OriginalName, Valid: true},
					SaveType:      sql.NullString{String: "File", Valid: true},
					Size:          sql.NullInt64{Int64: ossFile.Size, Valid: true},
					DomainPath:    sql.NullString{String: ossFile.Domain, Valid: true},
					Version:       sql.NullInt64{Int64: int64(lastVersion + 1), Valid: true},
					FileType:      sql.NullString{String: string(topoFileType), Valid: true},
					DelTag:        sql.NullInt64{Int64: 0, Valid: true},
					CreateTime:    sql.NullTime{Time: now, Valid: true},
					UpdateTime:    sql.NullTime{Time: now, Valid: true},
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
		fmt.Println(successFiles, failedFiles, fileNameList, cfFiles, fileName)

		fileNameList = append(fileNameList, fileName)
		// 遍历data列表，找到 srcName 匹配的元素

		if graph, ok := drawDataMap[fileName]; ok {

			if graph.Output != "" && graph.SvgGzipBase64 != "" {
				// 生成usf,svg文件
				usfData, _ := decodeBase64AndUnzip(graph.Output)
				svgData, _ := decodeBase64AndUnzip(graph.SvgGzipBase64)
				usfMultipartFile, _ := createMultipartFile(fileName, ".usf", usfData)
				svgMultipartFile, _ := createMultipartFile(fileName, ".svg", svgData)
				//	//
				//	//	// 查询图实例
				//	//	lastVersion := 0
				//	//	graphEntity, err := s.repo.GetByGraphName(ctx, fileName)
				//	//	if err != nil {
				//	//		return nil, err
				//	//	}
				//	//
				//	//	now := time.Now()
				//	//
				//	//	if graphEntity != nil {
				//	//		graphEntity.UpdateTime = sql.NullTime{Time: now, Valid: true}
				//	//		graphEntity.UpdateBy = sql.NullString{String: req.UpdateBy, Valid: true}
				//	//
				//	//		typeVersionMap, err := s.topoFileSrv.GetGraphFileVersion(ctx, graphEntity.ID)
				//	//		if err != nil {
				//	//			return nil, err
				//	//		}
				//	//		lastVersion = s.getLastVersion(typeVersionMap)
				//	//		cfFiles = append(cfFiles, fileName)
				//	//	} else {
				//	//		graphEntity = &ttopograph.TTopoGraph{
				//	//			GraphName:      fileName,
				//	//			DirectoryID:    sql.NullInt64{Int64: req.DirectoryID, Valid: true},
				//	//			DelTag:         sql.NullInt64{Int64: 0, Valid: true},
				//	//			CurrentVersion: sql.NullInt64{Int64: 1, Valid: true},
				//	//			AutoFlag:       sql.NullInt64{Int64: 1, Valid: true},
				//	//			GraphStatus:    sql.NullString{String: "UN_GEN", Valid: true},
				//	//			DrawTypeEnum:   sql.NullString{String: req.DrawTypeEnum, Valid: true},
				//	//			UpdateTime:     sql.NullTime{Time: now, Valid: true},
				//	//			CreateTime:     sql.NullTime{Time: now, Valid: true},
				//	//		}
				//	//	}
				//	//
				//	//	if req.UpdateBy != "" {
				//	//		graphEntity.UpdateBy = sql.NullString{String: req.UpdateBy, Valid: true}
				//	//	}
				//	//
				//	//	// 转换成功后再存入数据库
				//	//	if err := s.saveOrUpdateGraph(ctx, graphEntity); err != nil {
				//	//		failedFiles = append(failedFiles, fileName)
				//	//		continue
				//	//	}
				//	//
				cimFile, err := s.storeFileLocally(file, enums.TopoFileTypeXMLCIM)
				if err != nil {
					return nil, err
				}
				//	//	cimFileEntity := s.genFileEntity(now, cimFile, enums.XML_CIM, lastVersion, graphEntity.ID)
				//	//
				usfFile, err := s.storeFileLocally(usfMultipartFile, enums.TopoFileTypeUSF)
				if err != nil {
					return nil, err
				}
				//	//	usfFileEntity := s.genFileEntity(now, usfFile, enums.USF, lastVersion, graphEntity.ID)
				//	//
				svgFile, err := s.storeFileLocally(svgMultipartFile, enums.TopoFileTypeSVG)
				if err != nil {
					return nil, err
				}
				fmt.Println(cimFile.Name, usfFile.Name, svgFile.Name)
				//	//	svgFileEntity := s.genFileEntity(now, svgFile, enums.SVG, lastVersion, graphEntity.ID)
				//	//
				//	//	// 保存文件实体
				//	//	if err := s.topoFileSrv.Save(ctx, cimFileEntity); err != nil {
				//	//		return nil, err
				//	//	}
				//	//	if err := s.topoFileSrv.Save(ctx, usfFileEntity); err != nil {
				//	//		return nil, err
				//	//	}
				//	//	if err := s.topoFileSrv.Save(ctx, svgFileEntity); err != nil {
				//	//		return nil, err
				//	//	}
				//	//
				//	//	// 处理区域信息
				//	//	if err := s.handleAreaInfo(ctx, file, req.DrawTypeEnum, graphEntity); err != nil {
				//	//		log.Errorf("处理区域信息异常: %v", err)
				//	//	}
				//	//
				//	//	successFiles = append(successFiles, fileName)
				//	//
				//	//	// 更新版本
				//	//	graphChangeVersionDTO := &api.GraphChangeVersionDTO{
				//	//		GraphID:     graphEntity.ID,
				//	//		SubRegionID: req.SubregionId,
				//	//		Version:     lastVersion + 1,
				//	//	}
				//	//	if err := s.changeVersion(ctx, graphChangeVersionDTO); err != nil {
				//	//		return nil, err
				//	//	}
				//	//
				//} else {
				//	log.Errorf("%s usf或svg返回为空", fileName)
				//	failedFiles = append(failedFiles, fileName)
			}
		} else {
			log.Errorf("%s 未找到匹配元素", fileName)
			failedFiles = append(failedFiles, fileName)
		}
	}

	return nil, nil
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
			args.AlgorithmType = req.AlgorithmType
			if req.AlgorithmType == "" {
				args.AlgorithmType = viper.GetString("yt.algorithmType")
			}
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
	idPropertiesMap, err := s.parseCimFile(file)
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
	//
	if drawType == enums.LOWVOLTAGEAREAS {
		// TODO 台区图成图待完善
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
	idPropertiesMap, err := s.parseCimFile(file)
	if err != nil {
		return nil, err
	}
	if drawType == enums.LOWVOLTAGEAREAS {
		// TODO 待完善
		if genUserGraphFlag {

		} else {

		}
	}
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
			userInfoConfigTemp, err := s.buildGraphicsUserInfoConfigs(powerTransformerId, areaMrid)
			if err != nil {
				log.Infof("获取专变用户信息异常：%v", err)
			}

			// 获取专变新能源设备配置信息
			newEnergyInfoConfigsTemp, err := s.buildNewEnergyInfoConfigs(powerTransformerId)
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

func (s *topoGraphService) parseCimFile(file *multipart.FileHeader) (map[string]map[string]string, error) {

	idPropertiesMap := make(map[string]map[string]string)
	src, err := file.Open()
	if err != nil {
		return nil, errors.WithStack(err)
	}
	defer src.Close()

	data, err := io.ReadAll(src)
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

// buildGraphicsUserInfoConfigs 获取专变用户信息配置
func (s *topoGraphService) buildGraphicsUserInfoConfigs(dedicatedTransformerId, lowVoltageAreasId string) ([]*api2.GraphicsUserInfoConfigs, error) {
	var userInfoConfigs []*api2.GraphicsUserInfoConfigs
	// 调用配置服务获取用户信息
	electricityUserGroupDTOs, err := yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetUserDetailByRadioAreaMrid(dedicatedTransformerId, 2)
	if err != nil {
		return userInfoConfigs, err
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
			Mrid:         lowVoltageAreasId + "_normalLoad",
			Box:          "",
			Name:         "其他常规负荷集合",
			PsrId:        lowVoltageAreasId,
			PsrName:      lowVoltageAreasId,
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
		psrId := dto.PsrId
		if psrId == "" {
			psrId = lowVoltageAreasId
		}
		userGroupsByPsrID[psrId] = append(userGroupsByPsrID[psrId], dto)
	}

	// 构建 GraphicsUserInfoConfigs
	for psrId, userEntryValue := range userGroupsByPsrID {
		if psrId == "" || len(userEntryValue) == 0 {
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
			LowVoltageAreasId: lowVoltageAreasId,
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
func (s *topoGraphService) buildNewEnergyInfoConfigs(dedicatedTransformerId string) ([]*api2.NewEnergyInfoConfigs, error) {
	var newEnergyInfoConfigs []*api2.NewEnergyInfoConfigs
	// 调用配置服务方法获取新能源设备配置信息
	newEnergyInfoConfigDTOs, err := yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetUserAndEquipmentDetail(dedicatedTransformerId, 2)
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
	responseList, err := callYunTuDrawBatchAPI(params)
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
		Domain:        s.getLocalDirectory(),
		FilePath:      filePath,
		Name:          fileName,
		Size:          file.Size,
		PutTime:       time.Now(),
		ContentType:   file.Header.Get("Content-Type"),
		FileDirectory: dir,
	}, nil
}

func (s *topoGraphService) getDirectory(topoFileType enums.TopoFileTypeEnum) string {
	dir := s.getLocalDirectory()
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

// 获取本地存储目录
func (s *topoGraphService) getLocalDirectory() string {
	dir := viper.GetString("file-sync.local-directory")
	if dir == "" {
		dir = "/graphData"
	}
	return dir
}

func (s *topoGraphService) genDirectory(folderName string) string {
	now := time.Now()
	dateStr := now.Format("2006-01-02")
	return filepath.Join(folderName, dateStr)
}
func (s *topoGraphService) suffixToEnum(suffix string) (enums.TopoFileTypeEnum, bool) {
	switch strings.ToLower(suffix) {
	case "svg":
		return enums.TopoFileTypeSVG, true
	case "xml":
		return enums.TopoFileTypeXMLCIM, true
	case "siv":
		return enums.TopoFileTypeSIV, true
	case "usf":
		return enums.TopoFileTypeUSF, true
	default:
		return "", false
	}
}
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

	req := usfConvertRequest{
		Compress:         true,
		ReturnCim:        isGetCim,
		ReturnSvg:        isGetSvg,
		GzipAndBase64Usf: usfData,
	}
	respData, err := callUSFConvertAPI(&req)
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
