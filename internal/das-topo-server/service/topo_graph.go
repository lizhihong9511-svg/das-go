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
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/spf13/viper"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type TopoGraphService interface {
	GraphPageQuery(ctx context.Context, req *api.TopoGraphReq) ([]*api.TopoGraphVO, int64, error)
	DelGraph(ctx context.Context, dto api.TopoGraphVO) (bool, error)
	DelGraphs(ctx context.Context, graphIds []string) (bool, error)
	BatchImport(ctx context.Context, req *api.BatchImportReq) ([]string, error)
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

func (s *topoGraphService) BatchImport(ctx context.Context, req *api.BatchImportReq) ([]string, error) {
	var tips []string
	// 处理文件列表
	var filesToProcess []*multipart.FileHeader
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

			if graphEntity == nil {
				graphEntity = s.createNewGraph(graphName, req, now)
				if _, err := tx.TopoGraphRepository().Save(ctx, graphEntity); err != nil {
					return err
				}
			} else {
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

func (s *topoGraphService) createNewGraph(graphName string, req *api.BatchImportReq, now time.Time) *ttopograph.TTopoGraph {
	entity := &ttopograph.TTopoGraph{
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
		entity.UpdateBy = sql.NullString{String: req.UpdateBy, Valid: true}
	}
	return entity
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

func (s *topoGraphService) storeFileLocally(file *multipart.FileHeader, topoFileType enums.TopoFileTypeEnum) (*api.OssFile, error) {
	// 参数校验
	if file == nil || file.Size == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "文件为空", nil)
	}
	if file.Size > 100*1024*1024 {
		return nil, errors.WithCode(code.ErrBusinessCode, "文件大小超过100MB", nil)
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

	if isGetCim {
		// CIM文件内容
		cimStr, err := decodeBase64AndUnzip(respData.CimStr)
		if err != nil {
			return nil, err
		}
		cimSuffix := ".xml"
		if cimStr != "" {
			cimFile, err := createMultipartFile(fileN, cimSuffix, cimStr)
			if err != nil {
				return nil, err
			}
			multipartFiles = append(multipartFiles, cimFile)
		}
	}

	if isGetSvg {
		// SVG文件内容
		svgStr, err := decodeBase64AndUnzip(respData.SvgStr)
		if err != nil {
			return nil, err
		}
		svgSuffix := ".svg"
		if svgStr != "" {
			svgFile, err := createMultipartFile(fileN, svgSuffix, svgStr)
			if err != nil {
				return nil, err
			}
			multipartFiles = append(multipartFiles, svgFile)
		}
	}

	return multipartFiles, nil
}
