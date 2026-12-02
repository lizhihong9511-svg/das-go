package common_config

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"git.utapp.cn/das-go/internal/das-config-server/api/common_config"
	businesstext "git.utapp.cn/das-go/internal/das-config-server/biztext/business"
	configerr "git.utapp.cn/das-go/internal/das-config-server/errcode"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmcategory"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/businesslang"
	"git.utapp.cn/das-go/internal/pkg/messages"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type alarmCategoryConfigService struct {
	repo store.AlarmCategoryConfigRepository
	srv  srv_interface.Service
}

func NewAlarmCategoryConfigService(srv srv_interface.Service) srv_interface.AlarmCategoryConfigService {
	return &alarmCategoryConfigService{
		repo: srv.Store().AlarmCategoryConfigRepository(),
		srv:  srv,
	}
}

func (s *alarmCategoryConfigService) List(context *gin.Context) ([]*tbasealarmcategory.TBaseAlarmCategory, error) {
	return s.repo.List(context)
}

func (s *alarmCategoryConfigService) Save(context *gin.Context, dto common_config.AlarmCategoryDTO) (bool, error) {
	policy := bizerr.ResponsePolicy{HTTPStatus: http.StatusInternalServerError, Success: true}
	// 1. 构建实体
	alarmCategory := &tbasealarmcategory.TBaseAlarmCategory{}
	alarmCategory.ID = dto.Id

	//2. 执行 convert（核心逻辑，完全还原 Java）
	err := s.convert(context, &dto, alarmCategory)
	if err != nil {
		return false, err
	}

	// 3. 判断 category 非空才保存
	if alarmCategory != nil && strings.TrimSpace(alarmCategory.Category) != "" {
		success, err := s.repo.SaveOrUpdate(context, alarmCategory)
		if err != nil {
			return false, configerr.Migrate(err, configerr.AlarmErrCategorySaveFailed, policy)
		}
		if success {
			return true, nil
		}
	}

	return false, configerr.New(configerr.AlarmErrCategorySaveFailed, policy)
}

func (s *alarmCategoryConfigService) Delete(context *gin.Context, id string, category string) (bool, error) {
	policy := bizerr.ResponsePolicy{HTTPStatus: http.StatusInternalServerError, Success: true}
	newId, _ := strconv.Atoi(id)
	res, err := s.repo.GetById(context, newId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, configerr.Migrate(err, configerr.AlarmErrCategoryDeleteFailed, policy)
	}
	if res == nil {
		return false, configerr.New(configerr.AlarmErrCategoryNotFound, policy)
	}

	// 3. 判断 category 是否非空
	if category == "" {
		return false, configerr.New(configerr.AlarmErrCategoryDeleteFailed, policy)
	}
	if res.Category == "" {
		return false, configerr.New(configerr.AlarmErrCategoryDeleteFailed, policy)
	}

	categoryStr := res.Category

	// 4. 判断是否包含要删除的 category
	if !strings.Contains(categoryStr, category) {
		return false, configerr.New(configerr.AlarmErrCategoryNotFound, policy)
	}

	// 5. 按 Java 逻辑替换字符串
	if strings.HasPrefix(categoryStr, category+",") {
		// 以 category, 开头
		categoryStr = strings.Replace(categoryStr, category+",", "", 1)
	} else if strings.HasPrefix(categoryStr, category) {
		// 以 category 开头
		categoryStr = strings.Replace(categoryStr, category, "", 1)
	} else {
		// 其他情况：,category
		categoryStr = strings.Replace(categoryStr, ","+category, "", 1)
	}

	// 6. 执行更新：只更新 category 字段
	success, err := s.repo.UpdateCategoryById(context, newId, categoryStr)
	if err != nil {
		return false, configerr.Migrate(err, configerr.AlarmErrCategoryDeleteFailed, policy)
	}
	if !success {
		return false, configerr.New(configerr.AlarmErrCategoryDeleteFailed, policy)
	}
	return true, nil
}

func (s *alarmCategoryConfigService) ListAlarmCategoryById(context *gin.Context, id string) (*common_config.AlarmCategoryVO, error) {
	newId, _ := strconv.Atoi(id)
	alarmCategoryVO := &common_config.AlarmCategoryVO{}
	res, err := s.repo.GetById(context, newId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return alarmCategoryVO, err
	}
	if res == nil {
		return alarmCategoryVO, configerr.New(configerr.AlarmErrCategoryNotFound, bizerr.ResponsePolicy{HTTPStatus: http.StatusInternalServerError, Success: true})
	}
	alarmCategoryVOList := make([]*common_config.CategoryVO, 0)
	alarmCategoryVO.Id = int32(newId)
	// ===================== 加载字典并转 Map =====================

	// mridType Map
	mridTypeList, _ := s.srv.Store().MridTypeRepository().List(context)
	mridTypeMap := make(map[int]string)
	for _, item := range mridTypeList {
		mridTypeMap[int(item.ID)] = item.Name
	}

	// alarmType Map
	alarmTypeList, _ := s.srv.Store().AlarmTypeConfigRepository().List(context)
	alarmTypeMap := make(map[string]string)
	for _, item := range alarmTypeList {
		key := strconv.Itoa(int(item.MridType)) + ":" + strconv.Itoa(int(item.AlarmType))
		alarmTypeMap[key] = item.Name
	}

	// yxType Map
	yxTypeList, _ := s.srv.Store().ScadaYxTypeRepository().List(context, "")
	yxTypeMap := make(map[int]string)
	for _, item := range yxTypeList {
		yxTypeMap[int(item.ID)] = item.Name
	}

	// ycType Map
	ycTypeList, _ := s.srv.Store().ScadaYcTypeRepository().List(context, "")
	ycTypeMap := make(map[int]string)
	for _, item := range ycTypeList {
		ycTypeMap[int(item.ID)] = item.Name
	}

	// ===================== 解析 category 字符串 =====================
	categoryStr := res.Category
	if categoryStr != "" {
		// 调用 convertName 解析
		if err := s.convertName(
			&alarmCategoryVOList,
			mridTypeMap,
			alarmTypeMap,
			yxTypeMap,
			ycTypeMap,
			categoryStr,
		); err != nil {
			return nil, err
		}
	}

	// 赋值到VO
	alarmCategoryVO.AlarmCategoryList = alarmCategoryVOList

	return alarmCategoryVO, nil
}

func (s *alarmCategoryConfigService) convertName(
	alarmCategoryVOList *[]*common_config.CategoryVO,
	mridTypeMap map[int]string,
	alarmTypeMap map[string]string,
	yxTypeMap map[int]string,
	ycTypeMap map[int]string,
	categoryStr string,
) error {
	if categoryStr == "" {
		return nil
	}
	allLabel, found, err := messages.RenderBusiness(businesstext.AlarmCategoryAllLabel, businesslang.Current(), nil)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("alarm category all label is not registered")
	}

	// 按逗号切割
	categoryArr := strings.Split(categoryStr, ",")

	for _, category := range categoryArr {
		category = strings.TrimSpace(category)
		if category == "" {
			continue
		}

		// 按下划线切割：mridType_alarmType_measureType
		arr := strings.Split(category, "_")
		if len(arr) < 3 {
			continue
		}

		mridType, _ := strconv.Atoi(arr[0])
		alarmType := arr[1]
		measureType, _ := strconv.Atoi(arr[2])

		vo := &common_config.CategoryVO{}
		vo.Category = category
		vo.MridType = strconv.Itoa(mridType)
		vo.AlarmType = alarmType
		vo.MeasureType = strconv.Itoa(measureType)

		// 翻译名称
		//如果没有找到对应的使用"全部"
		vo.MridTypeName = mridTypeMap[mridType]
		if vo.MridTypeName == "" {
			vo.MridTypeName = allLabel
		}
		vo.AlarmTypeName = alarmTypeMap[strconv.Itoa(mridType)+":"+alarmType]
		if vo.AlarmTypeName == "" {
			vo.AlarmTypeName = allLabel
		}
		// 量测类型：遥信/YE 或 遥测/YC
		if mridType == 1 { // 遥信
			vo.MeasureTypeName = yxTypeMap[measureType]
		} else { // 遥测
			vo.MeasureTypeName = ycTypeMap[measureType]
		}
		if vo.MeasureTypeName == "" {
			vo.MeasureTypeName = allLabel
		}
		*alarmCategoryVOList = append(*alarmCategoryVOList, vo)
	}
	return nil
}

func (s *alarmCategoryConfigService) ListAlarmCategoryByCategory(context *gin.Context, category string) ([]*common_config.CategoryVO, error) {
	alarmCategoryVOList := make([]*common_config.CategoryVO, 0)
	if category == "" {
		return alarmCategoryVOList, configerr.New(configerr.AlarmErrCategoryRequired, bizerr.ResponsePolicy{HTTPStatus: http.StatusInternalServerError, Success: true})
	}
	// ===================== 加载所有字典并转 Map =====================

	// 1. mridType => Map<Integer, String>
	mridTypeList, _ := s.srv.Store().MridTypeRepository().List(context)
	mridTypeMap := make(map[int]string)
	for _, item := range mridTypeList {
		mridTypeMap[int(item.ID)] = item.Name
	}

	// 2. alarmType => Map<String, String> (key: mridType:alarmType)
	alarmTypeList, _ := s.srv.Store().AlarmTypeConfigRepository().List(context)
	alarmTypeMap := make(map[string]string)
	for _, item := range alarmTypeList {
		key := fmt.Sprintf("%d:%d", item.MridType, item.AlarmType)
		alarmTypeMap[key] = item.Name
	}

	// 3. yxType => Map<Integer, String>
	yxTypeList, _ := s.srv.Store().ScadaYxTypeRepository().List(context, "")
	yxTypeMap := make(map[int]string)
	for _, item := range yxTypeList {
		yxTypeMap[int(item.ID)] = item.Name
	}

	// 4. ycType => Map<Integer, String>
	ycTypeList, _ := s.srv.Store().ScadaYcTypeRepository().List(context, "")
	ycTypeMap := make(map[int]string)
	for _, item := range ycTypeList {
		ycTypeMap[int(item.ID)] = item.Name
	}

	// ===================== 调用 convertName 解析 =====================
	if err := s.convertName(&alarmCategoryVOList, mridTypeMap, alarmTypeMap, yxTypeMap, ycTypeMap, category); err != nil {
		return nil, err
	}

	return alarmCategoryVOList, nil
}

func (s *alarmCategoryConfigService) UpdateWebUseFlag(context *gin.Context, dto common_config.UpdateAlarmCategoryWebUserFlagDTO) (bool, error) {
	return s.repo.UpdateWebUseFlag(context, dto.Id, dto.WebUseFlag)
}

func (s *alarmCategoryConfigService) UpdateCUseFlag(context *gin.Context, dto common_config.UpdateAlarmCategoryClientUserFlagDTO) (bool, error) {
	return s.repo.UpdateCUseFlag(context, dto.Id, dto.ClientUseFlag)
}

const AlarmCategoryAll = "*" // AlarmCategoryConstant 告警分类常量

// ===================== 你要补全的 convert 方法 =====================
func (s *alarmCategoryConfigService) convert(context *gin.Context, dto *common_config.AlarmCategoryDTO, alarmCategory *tbasealarmcategory.TBaseAlarmCategory) error {
	policy := bizerr.ResponsePolicy{HTTPStatus: http.StatusInternalServerError, Success: true}
	if dto == nil {
		return nil
	}

	// 1. 获取参数
	mridType := strings.TrimSpace(dto.MridType)
	alarmType := strings.TrimSpace(dto.AlarmType)
	measureType := strings.TrimSpace(dto.MeasureType)

	// 赋值基础字段
	alarmCategory.ClientUseFlag = dto.ClientUseFlag
	alarmCategory.WebUseFlag = dto.WebUseFlag

	// 2. 非空校验
	if mridType == "" || alarmType == "" || measureType == "" {
		return configerr.Migrate(fmt.Errorf("传入参数存在空值,点类型:%s,告警类型:%s,量测类型:%s", mridType, alarmType, measureType), configerr.AlarmErrCategoryDimensionsRequired, policy)
	}

	// 3. 生成 category 字符串
	result := s.getAlarmCategory(mridType, alarmType, measureType)
	if result == "" {
		return nil
	}

	// 4. 根据ID查询数据库记录
	category, err := s.repo.GetById(context, int(alarmCategory.ID))
	if err != nil || category == nil {
		// 无记录 → 直接设置
		alarmCategory.Category = result
		return nil
	}

	// 5. 已有记录处理
	categoryFromDb := strings.TrimSpace(category.Category)
	alarmCategory.Name = category.Name

	// 数据库 category 为空
	if categoryFromDb == "" {
		alarmCategory.Category = result
		return nil
	}

	// ===================== 各种匹配规则 =====================
	mridTypeStart := mridType + "_"
	hasMridTypeStart := strings.HasPrefix(categoryFromDb, mridTypeStart) ||
		strings.Contains(categoryFromDb, ","+mridTypeStart)

	mridTypeAndAlarmTypeStart := mridType + "_" + alarmType + "_"
	hasMridTypeAndAlarmTypeStart := strings.HasPrefix(categoryFromDb, mridTypeAndAlarmTypeStart) ||
		strings.Contains(categoryFromDb, ","+mridTypeAndAlarmTypeStart)

	allAlarmTypeAndMeasureTypeStart := mridType + "_*_*"
	hasAllAlarmTypeAndMeasureTypeStart := strings.HasPrefix(categoryFromDb, allAlarmTypeAndMeasureTypeStart) ||
		strings.Contains(categoryFromDb, ","+allAlarmTypeAndMeasureTypeStart)

	allAlarmTypeStart := mridType + "_*_"
	hasAllAlarmTypeStart := strings.HasPrefix(categoryFromDb, allAlarmTypeStart) ||
		strings.Contains(categoryFromDb, ","+allAlarmTypeStart)

	allMeasureTypeEnd := mridType + "_" + alarmType + "_*"
	hasAllMeasureTypeEnd := strings.HasSuffix(categoryFromDb, allMeasureTypeEnd) ||
		strings.Contains(categoryFromDb, allMeasureTypeEnd+",")

	measureTypeEnd := "_" + measureType
	hasMeasureTypeEnd := strings.HasSuffix(categoryFromDb, measureTypeEnd) ||
		strings.Contains(categoryFromDb, measureTypeEnd+",")

	// ===================== 查询名称 =====================
	allAlarmTypeAndMeasureTypeName := ""
	if list, _ := s.getAlarmCategoryNameByCategory(context, allAlarmTypeAndMeasureTypeStart); len(list) > 0 {
		allAlarmTypeAndMeasureTypeName = list[0].CategoryName
	}

	allMeasureTypeName := ""
	if list, _ := s.getAlarmCategoryNameByCategory(context, allAlarmTypeStart+measureType); len(list) > 0 {
		allMeasureTypeName = list[0].CategoryName
	}

	allAlarmTypeName := ""
	if list, _ := s.getAlarmCategoryNameByCategory(context, allMeasureTypeEnd); len(list) > 0 {
		allAlarmTypeName = list[0].CategoryName
	}

	resultName := ""
	if list, _ := s.getAlarmCategoryNameByCategory(context, result); len(list) > 0 {
		resultName = list[0].CategoryName
	}

	// ===================== 核心业务判断（完全和Java一致） =====================
	if hasAllAlarmTypeAndMeasureTypeStart {
		return configerr.Migrate(fmt.Errorf("已存在记录(%s),因此(%s)不能添加", allAlarmTypeAndMeasureTypeName, resultName), configerr.AlarmErrCategoryConflict, policy)
	}

	if hasAllAlarmTypeStart && alarmType == AlarmCategoryAll && measureType == AlarmCategoryAll {
		s.filterCategory(alarmCategory, result, categoryFromDb, allAlarmTypeStart)
		return nil
	}

	if !hasAllAlarmTypeStart && alarmType == AlarmCategoryAll && measureType == AlarmCategoryAll {
		s.filterCategory(alarmCategory, result, categoryFromDb, mridTypeStart)
		return nil
	}

	if strings.Contains(categoryFromDb, result) {
		return configerr.Migrate(fmt.Errorf("此记录(%s)已经存在", resultName), configerr.AlarmErrCategoryDuplicate, policy)
	}

	if hasAllMeasureTypeEnd && alarmType != AlarmCategoryAll && measureType != AlarmCategoryAll {
		return configerr.Migrate(fmt.Errorf("已存在记录(%s),因此(%s)不能添加", allMeasureTypeName, resultName), configerr.AlarmErrCategoryConflict, policy)
	}

	if hasAllAlarmTypeStart && alarmType != AlarmCategoryAll && hasMeasureTypeEnd {
		return configerr.Migrate(fmt.Errorf("已存在记录(%s),因此(%s)不能添加", allAlarmTypeName, resultName), configerr.AlarmErrCategoryConflict, policy)
	}

	if !hasAllAlarmTypeStart && hasMridTypeStart && alarmType == AlarmCategoryAll {
		s.filterCategory(alarmCategory, result, categoryFromDb, mridTypeStart)
		return nil
	}

	if hasMridTypeAndAlarmTypeStart && alarmType != AlarmCategoryAll && measureType == AlarmCategoryAll {
		s.filterCategory(alarmCategory, result, categoryFromDb, mridTypeAndAlarmTypeStart)
		return nil
	}

	// 最后：拼接
	if !strings.Contains(categoryFromDb, result) {
		alarmCategory.Category = categoryFromDb + "," + result
	} else {
		return configerr.Migrate(fmt.Errorf("此记录(%s)已经存在", resultName), configerr.AlarmErrCategoryDuplicate, policy)
	}
	return nil
}

// ===================== filterCategory（Java 原版逻辑） =====================
func (s *alarmCategoryConfigService) filterCategory(
	alarmCategory *tbasealarmcategory.TBaseAlarmCategory,
	result string,
	categoryFromDb string,
	prefix string,
) {
	var newCategories []string
	items := strings.Split(categoryFromDb, ",")

	for _, item := range items {
		if !strings.HasPrefix(strings.TrimSpace(item), prefix) {
			newCategories = append(newCategories, item)
		}
	}

	newCategories = append(newCategories, result)
	alarmCategory.Category = strings.Join(newCategories, ",")
}
func (s *alarmCategoryConfigService) getAlarmCategory(mridType, alarmType, measureType string) string {
	mridType = strings.TrimSpace(mridType)
	alarmType = strings.TrimSpace(alarmType)
	measureType = strings.TrimSpace(measureType)

	// 全部不为空才拼接
	if mridType != "" && alarmType != "" && measureType != "" {
		return strings.Join([]string{mridType, alarmType, measureType}, "_")
	}
	return ""
}

// getAlarmCategoryNameByCategory 根据分类字符串获取分类名称
func (s *alarmCategoryConfigService) getAlarmCategoryNameByCategory(context *gin.Context, category string) ([]*common_config.CategoryVO, error) {
	categoryVOList := make([]*common_config.CategoryVO, 0)

	if category == "" {
		return categoryVOList, nil
	}

	// ===================== 加载字典并转Map =====================

	// MridType
	mridTypeList, _ := s.srv.Store().MridTypeRepository().List(context)
	mridTypeMap := make(map[int]string)
	for _, item := range mridTypeList {
		mridTypeMap[int(item.ID)] = item.Name
	}

	// AlarmType
	alarmTypeList, _ := s.srv.Store().AlarmTypeConfigRepository().List(context)
	alarmTypeMap := make(map[string]string)
	for _, item := range alarmTypeList {
		key := fmt.Sprintf("%d:%d", item.MridType, item.AlarmType)
		alarmTypeMap[key] = item.Name
	}

	// YxType
	yxTypeList, _ := s.srv.Store().ScadaYxTypeRepository().List(context, "")
	yxTypeMap := make(map[int]string)
	for _, item := range yxTypeList {
		yxTypeMap[int(item.ID)] = item.Name
	}

	// YcType
	ycTypeList, _ := s.srv.Store().ScadaYcTypeRepository().List(context, "")
	ycTypeMap := make(map[int]string)
	for _, item := range ycTypeList {
		ycTypeMap[int(item.ID)] = item.Name
	}

	// ===================== 转换名称 =====================
	if err := s.convertName(&categoryVOList, mridTypeMap, alarmTypeMap, yxTypeMap, ycTypeMap, category); err != nil {
		return nil, err
	}

	return categoryVOList, nil
}
