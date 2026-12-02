package service

import (
	"context"
	"io"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/pkg/code"
	api2 "git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yuntuclient"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/utilx/idutil"
	"github.com/beevik/etree"
	"math"
	"mime/multipart"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// newEnergyTypeNameEn2Zh 台账新能源类型英文名 → 成图服务接受的中文类型名。
// 成图服务按中文名匹配（风机/光伏/储能/充电枪/沼气），台账中文化改造后
// NewEnergyTypeName 存英文，出图前需映射回中文。
var newEnergyTypeNameEn2Zh = map[string]string{
	"Wind turbine":                "风机",
	"Photovoltaics":               "光伏",
	"Biogas generation equipment": "沼气",
	"Energy storage":              "储能",
	"EV charging connector":       "充电枪",
}

// mapNewEnergyTypeName 将台账新能源类型名映射为成图服务接受的中文类型名；
// 映射表之外的名称（含存量中文数据）原样透传，由成图服务侧按未知类型兜底跳过。
func mapNewEnergyTypeName(name string) string {
	if v, ok := newEnergyTypeNameEn2Zh[strings.TrimSpace(name)]; ok {
		return v
	}
	return name
}

func (s *topoGraphService) buildDrawBatchApiRequestArgs(ctx context.Context, req *api.BatchUploadCIMFileReq) ([]*api2.DrawBatchReq, error) {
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
		// S1-3 整改：从 graphCfg 读取，不再直接 viper.Get
		algoConfig := map[string]interface{}{
			"DONT_MERGE_COMBINE_SWITCH": s.graphCfg.YtDontMergeCombineSwitch,
			"SKIP_SHAPE_NAME":           s.graphCfg.YtSkipShapeName,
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
		measurementConfigs, err := s.buildMeasurementConfigArgs(ctx, file, req.DrawType, false)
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
		modelFiles, err := s.buildModelFiles(ctx, file, fileName, fileContent, svgFileContent, req.DrawType, req.GenUserGraphFlag)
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
func (s *topoGraphService) buildMeasurementConfigArgs(ctx context.Context, file *multipart.FileHeader, drawType enums.DrawTypeEnum, reFreshFlag bool) ([]*api2.MeasurementConfigArgs, error) {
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

	// 调用公共逻辑函数
	publicArgs, err := s.buildCommonMeasurementConfigArgs(ctx, reFreshFlag)
	if err != nil {
		return nil, err
	}
	measurementConfigArgsList = append(measurementConfigArgsList, publicArgs...)

	// 特定 drawType 的处理逻辑保持不变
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
		dataList, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().ListAllBindSecondEquipment(ctx, &api2.BindSecondFeederDTO{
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
		lowVoltageAreasInfo := s.getLowVoltageAreasInfo(ctx, idPropertiesMap)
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

// buildCommonMeasurementConfigArgs 提取公共逻辑部分
func (s *topoGraphService) buildCommonMeasurementConfigArgs(ctx context.Context, reFreshFlag bool) ([]*api2.MeasurementConfigArgs, error) {
	var measurementConfigArgsList []*api2.MeasurementConfigArgs

	type measurementConfig struct {
		models           []*api2.ModelXML
		measurementType  string
		measurementName  string
		measurementGroup string
		skipCondition    bool
	}

	modelList, err := yfkclient.NewYfkHttpClient().BaseEquipmentTypeService().QueryModel(ctx)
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
func (s *topoGraphService) buildModelFiles(ctx context.Context, file *multipart.FileHeader, fileName string, fileContent string, svgFileContent string, drawType enums.DrawTypeEnum, genUserGraphFlag bool) ([]*api2.ModelFile, error) {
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
		lowVoltageAreasInfo := s.getLowVoltageAreasInfo(ctx, idPropertiesMap)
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
			userInfoConfig, _ = s.buildGraphicsUserInfoConfigsByLowVoltageAreasInfo(ctx, *lowVoltageAreasInfo, 1)
			// 新能源设备配置信息
			newEnergyInfoConfigs, err := s.buildNewEnergyInfoConfigs(ctx, lowVoltageAreasInfo.LowVoltageAreaId, 1)
			if err != nil {
				return nil, err
			}
			allShellBreaker, err := s.getAllShellBreaker(ctx, lowVoltageAreasInfo.LowVoltageAreaId, 1)
			if err != nil {
				return nil, err
			}
			modelFile.EquipmentConfigs = allShellBreaker
			modelFile.NewEnergyInfoConfigs = newEnergyInfoConfigs
		} else {
			// 非用户图，从CIM文件中提取低压台区用户信息
			lowVoltageAreaUserInfo := s.getLowVoltageAreaUserInfo(ctx, idPropertiesMap)
			userInfoConfig, err = s.buildGraphicsUserInfoConfigs(ctx, lowVoltageAreaUserInfo)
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
		powerTransformerDTOS, err := yfkclient.NewYfkHttpClient().EquipmentService().QueryRadioAreaPTFList(ctx, lineIds)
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
			userInfoConfigTemp, err := s.buildGraphicsUserInfoConfigsByLowVoltageAreasInfo(ctx, api.LowVoltageAreasInfo{
				LowVoltageAreaId:         areaMrid,
				BelongToPowerTransformer: powerTransformerId,
			}, 2)
			if err != nil {
				log.Infof("获取专变用户信息异常：%v", err)
			}

			// 获取专变新能源设备配置信息
			newEnergyInfoConfigsTemp, err := s.buildNewEnergyInfoConfigs(ctx, powerTransformerId, 2)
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
func (s *topoGraphService) getAllShellBreaker(ctx context.Context, mrid string, t int) ([]*api2.EquipmentConfigs, error) {
	var equipmentConfigs []*api2.EquipmentConfigs

	allShellBreaker, err := yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetAllShellBreaker(ctx, mrid, t)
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
	// S1-3 整改：从 graphCfg 读取优先级顺序，默认值为 "TotW,TotVar,LinV_phsAB,A_phsA"
	priorityOrderStr := s.graphCfg.YtPriorityOrder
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
func (s *topoGraphService) buildGraphicsUserInfoConfigsByLowVoltageAreasInfo(ctx context.Context, lowVoltageAreasInfo api.LowVoltageAreasInfo, t int) ([]*api2.GraphicsUserInfoConfigs, error) {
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
		electricityUserGroupDTOs, err = yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetUserDetailByRadioAreaMrid(ctx, lowVoltageAreasInfo.LowVoltageAreaId, 1)
		if err != nil {
			return userInfoConfigs, err
		}

	} else if t == 2 {
		// 变压器
		psrId = lowVoltageAreasInfo.LowVoltageAreaId
		psrName = lowVoltageAreasInfo.LowVoltageAreaId
		// 变压器
		electricityUserGroupDTOs, err = yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetUserDetailByRadioAreaMrid(ctx, lowVoltageAreasInfo.BelongToPowerTransformer, 2)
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

	loadSetFlagRes, err := yfkclient.NewYfkHttpClient().SettingService().Page(ctx, 1, 10, "regular_load_set_flag", "", "", "")
	if err != nil {
		log.Infof("settingDubbo.page接口异常：%v", err)
	} else if len(loadSetFlagRes) > 0 && loadSetFlagRes[0].Value != "" {
		loadSetFlag, _ = strconv.ParseBool(loadSetFlagRes[0].Value)
	}

	// 添加常规负荷集合
	if loadSetFlag && len(electricityUserGroupDTOs) > 0 && electricityUserGroupDTOs[0] != nil && electricityUserGroupDTOs[0].PureEnergy != "1" {
		// 名称按请求语言输出（请求头 lang=en 时用英文，默认中文）；其余字段保持中文
		normalLoadUserName := "其他常规负荷集合"
		if locale.FromContext(ctx) == locale.English {
			normalLoadUserName = "Other Regular Load Group"
		}
		normalLoadUser := &api2.ElectricityUserGroupDTO{
			Mrid:         lowVoltageAreasInfo.LowVoltageAreaId + "_normalLoad",
			Box:          "",
			Name:         normalLoadUserName,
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
		userGroupsByPsrID[dto.PsrId] = append(userGroupsByPsrID[dto.PsrId], dto)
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
	if userInfoConfigs == nil || len(userInfoConfigs) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "台区下没有用户")
	}
	return userInfoConfigs, nil
}
func (s *topoGraphService) buildGraphicsUserInfoConfigs(ctx context.Context, lowVoltageAreaUserInfoMap map[string]*api2.LowVoltageAreaUserInfo) ([]*api2.GraphicsUserInfoConfigs, error) {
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
	electricityUserGroupDTOs, err := yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetUserDetail(ctx, allUserIds)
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

func (s *topoGraphService) buildNewEnergyInfoConfigs(ctx context.Context, id string, t int) ([]*api2.NewEnergyInfoConfigs, error) {
	var newEnergyInfoConfigs []*api2.NewEnergyInfoConfigs
	// 调用配置服务方法获取新能源设备配置信息
	newEnergyInfoConfigDTOs, err := yfkclient.NewYfkHttpClient().BaseElectricityUserService().GetUserAndEquipmentDetail(ctx, id, t)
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
				NewEnergyTypeName: mapNewEnergyTypeName(groupDTO.NewEnergyTypeName),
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
func (s *topoGraphService) executeAutoDraw(ctx context.Context, req *api.BatchUploadCIMFileReq) (map[string]*api2.DrawBatchResp, error) {
	params, err := s.buildDrawBatchApiRequestArgs(ctx, req)
	if err != nil {
		return nil, err
	}
	responseList, err := yuntuclient.NewYunTuHttpClient().DrawBatch(ctx, params)
	if err != nil {
		return nil, err
	}
	if len(responseList) == 0 {
		return nil, errors.WithCode(code.ErrCallApi, "云图自动成图dubbo接口：iDubboAutoDrawService.drawBatch返回为空")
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
func (s *topoGraphService) getModelFileWithUSFs(ctx context.Context, fr io.Reader, fileName, fileContent, usfContent string) (*api2.ModelFileWithUSF, error) {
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

	powerTransformerDTOS, err := yfkclient.NewYfkHttpClient().EquipmentService().QueryRadioAreaPTFList(ctx, lineIds)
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
		userInfoConfigTemp, err := s.buildGraphicsUserInfoConfigsByLowVoltageAreasInfo(ctx, api.LowVoltageAreasInfo{
			LowVoltageAreaId:         areaMrid,
			BelongToPowerTransformer: inServicePowerTransformId,
		}, 2)
		// 获取专变新能源设备配置信息
		newEnergyInfoConfigsTemp, err := s.buildNewEnergyInfoConfigs(ctx, inServicePowerTransformId, 2)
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

// usf文件转成 cim、svg 文件
func (s *topoGraphService) usfConverter(ctx context.Context, file *multipart.FileHeader, isGetCim, isGetSvg bool) ([]*multipart.FileHeader, error) {
	var multipartFiles []*multipart.FileHeader

	fileName := file.Filename
	dotIndex := strings.LastIndex(fileName, ".")
	if dotIndex == -1 {
		return nil, errors.WithCode(code.ErrValidation, "文件名缺少后缀")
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
	respData, err := yuntuclient.NewYunTuHttpClient().GenerateCim(ctx, &req)
	if err != nil {
		return nil, errors.WithCode(code.ErrCallApi, "云图dubbo接口CimTransService.generateCim()返回为空")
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
func (s *topoGraphService) drawLowVoltageAreas(ctx context.Context, fileName string, cimFile *multipart.FileHeader, useFile *multipart.FileHeader, drawType string) (*api2.DrawLowVoltageAreasVO, error) {
	// 编码
	fileContent, err := compressAndEncodeFile(cimFile)
	if err != nil {
		return nil, errors.Wrap(err, "压缩编码CIM文件失败")
	}
	usfContent, err := compressAndEncodeFile(useFile)
	if err != nil {
		return nil, errors.Wrap(err, "压缩编码USF文件失败")
	}
	measurementConfigs, err := s.buildMeasurementConfigArgs(ctx, cimFile, enums.DrawTypeEnum(drawType), false)
	if err != nil {
		return nil, errors.Wrap(err, "构造量测请求参数失败")
	}
	// 创建入参
	drawBatchArgs := &api2.DrawLowVoltageAreas{
		MeasurementConfigs: measurementConfigs,
		Configs: map[string]interface{}{
			"DONT_MERGE_COMBINE_SWITCH": s.graphCfg.YtDontMergeCombineSwitch,
			"SKIP_SHAPE_NAME":           s.graphCfg.YtSkipShapeName,
		},
	}
	fr, err := cimFile.Open()
	if err != nil {
		return nil, err
	}
	defer fr.Close()
	// 构建模型文件
	modelFile, err := s.getModelFileWithUSFs(ctx, fr, fileName, fileContent, usfContent)
	if err != nil {
		return nil, err
	}
	drawBatchArgs.ModelFile = modelFile

	// Dubbo 调用
	responseList, err := yuntuclient.NewYunTuHttpClient().DrawLowVoltageAreas(ctx, []*api2.DrawLowVoltageAreas{drawBatchArgs})
	if err != nil {
		log.Errorf("增量自动成图调用失败: %v", err)
		return nil, err
	}
	if len(responseList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "云图自动成图dubbo接口返回为空")
	}

	return responseList[0], nil
}

// buildDedicatedAreaModelFiles 获取专变变电站模型文件
func (s *topoGraphService) buildDedicatedAreaModelFiles(ctx context.Context, req *api.GenerateDedicatedAreaDiagramReq) ([]*api2.ModelFile, error) {
	modelFiles := make([]*api2.ModelFile, 0)
	modelFile := &api2.ModelFile{}
	modelFile.PsrId = req.RadioMrid
	// 设置变压器相关信息
	modelFile.LowVoltageAreasPowerTransformId = req.TransformerMrid
	modelFile.LowVoltageAreasPowerTransformName = req.TransformerName
	modelFile.LowVoltageAreasInfo = &api2.LowVoltageAreasInfo{
		LowVoltageAreaId:             req.RadioMrid,
		BelongToPowerTransformer:     req.TransformerMrid,
		BelongToPowerTransformerName: req.TransformerName,
		BelongToPowerTransformerType: "10001",
	}
	// 获取变压器上级开关信息
	temp := make(map[string]string)
	// 注意：这里需要根据实际的API调用进行调整
	// temp, err := s.graphOperationService.QueryStartBreakerByPowerTransformerId("FutureState", dedicatedTransformerId)
	// 如果有错误，记录日志但不中断流程
	// 在Go中我们假设s.graphOperationService有对应的方法，但可能需要调整
	// 目前先使用一个假的调用
	// 这里可能需要调用类似的方法，但需要根据实际的API设计来确定
	// temp = s.someService.QueryStartBreakerByPowerTransformerId("FutureState", dedicatedTransformerId)

	// 为了兼容可能的错误，这里暂时跳过调用
	// 实际应用中，这里应该调用相关服务获取数据
	collect := make(map[string]interface{})
	for k, v := range temp {
		collect[k] = v
	}
	modelFile.ParentLowVoltageAreasBreakerInfo = collect

	// 获取专变用户信息
	userInfoConfig, err := s.buildGraphicsUserInfoConfigsByLowVoltageAreasInfo(ctx, api.LowVoltageAreasInfo{
		LowVoltageAreaId:         req.RadioMrid,
		BelongToPowerTransformer: req.TransformerMrid,
	}, 1)
	if err != nil {
		return nil, err
	}

	// 获取专变新能源设备配置信息
	var newEnergyInfoConfigs []*api2.NewEnergyInfoConfigs
	if req.IsUpdateUserGraph {
		newEnergyInfoConfigs, err = s.buildNewEnergyInfoConfigs(ctx, req.RadioMrid, 1)
		if err != nil {
			return nil, err
		}
	}
	// 获取塑壳断路器连接关系
	allShellBreaker, err := s.getAllShellBreaker(ctx, req.RadioMrid, 1)
	if err != nil {
		return nil, err
	}
	modelFile.NewEnergyInfoConfigs = newEnergyInfoConfigs
	modelFile.UserInfoConfigs = userInfoConfig
	modelFile.EquipmentConfigs = allShellBreaker
	modelFiles = append(modelFiles, modelFile)

	return modelFiles, nil
}

// 构建专变台区成图参数
func (s *topoGraphService) buildDedicatedAreaDiagramParams(ctx context.Context, req *api.GenerateDedicatedAreaDiagramReq) ([]*api2.DrawBatchReq, error) {
	var drawBatchArgsList []*api2.DrawBatchReq

	// 为每个 CIM 文件创建参数
	args := &api2.DrawBatchReq{}
	// 设置 algorithmConfig
	algoConfig := map[string]interface{}{
		"DONT_MERGE_COMBINE_SWITCH": s.graphCfg.YtDontMergeCombineSwitch,
		"SKIP_SHAPE_NAME":           s.graphCfg.YtSkipShapeName,
	}
	args.AlgorithmConfig = algoConfig
	args.AlgorithmType = "FEEDER_LOWVOLTAGEAREAS"
	// 设置 drawType
	args.DrawType = "FEEDLOWVOLTAGEAREASUSER"

	// 设置 measurementConfigs
	measurementConfigs, err := s.buildCommonMeasurementConfigArgs(ctx, false)
	if err != nil {
		return nil, err
	}
	log.Infof("自动成图量测传参：%v", measurementConfigs)
	args.MeasurementConfigs = measurementConfigs

	// 设置 modelFiles
	modelFiles, err := s.buildDedicatedAreaModelFiles(ctx, req)
	if err != nil {
		return nil, err
	}
	args.ModelFiles = modelFiles

	// 设置返回选项
	args.ReturnOutput = true
	args.ReturnSvg = true
	args.ReturnCim = false

	drawBatchArgsList = append(drawBatchArgsList, args)
	return drawBatchArgsList, nil
}
