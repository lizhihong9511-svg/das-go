package service

import (
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/coldstartmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/common"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// coldStartModelService 冷启动模型参数服务实现。
type coldStartModelService struct {
	srv srv_interface.Server
}

func newColdStartModelService(srv srv_interface.Server) srv_interface.ColdStartModelService {
	return &coldStartModelService{srv: srv}
}

// {{PASSWORD_93b7e2a0e33f28b6}} 冷启动模型参数可更新列清单 {{PASSWORD_93b7e2a0e33f28b6}}

// coldStartModelCommonColumns 通用可更新列（不含主键与创建审计列）。
var coldStartModelCommonColumns = []string{
	coldstartmodel.ColName,
	coldstartmodel.ColModelType,
	coldstartmodel.ColMrid,
	coldstartmodel.ColRadioAreaMrid,
	coldstartmodel.ColDescription,
	coldstartmodel.ColAvailable,
}

// coldStartModelPhotovoltaicColumns 光伏（PVWatts 物理模型）专有可更新列。
var coldStartModelPhotovoltaicColumns = []string{
	coldstartmodel.ColLongitude,
	coldstartmodel.ColLatitude,
	coldstartmodel.ColInstallCapacity,
	coldstartmodel.ColTiltAngle,
	coldstartmodel.ColAzimuthAngle,
	coldstartmodel.ColAtmosphericTransmittance,
	coldstartmodel.ColPowerTempCoefficient,
	coldstartmodel.ColSystemLossRate,
	coldstartmodel.ColBaselinePeakRatio,
}

// coldStartModelLoadColumns 负荷专有可更新列。
var coldStartModelLoadColumns = []string{
	coldstartmodel.ColRatedPower,
	coldstartmodel.ColCoincidenceFactor,
	coldstartmodel.ColWorkdayFactor,
	coldstartmodel.ColTempSensitivity,
	coldstartmodel.ColTempBaseline,
}

// buildColdStartModelUpdateColumns 按入参与模型类型生成实际参与更新的列清单。
//
// 设计要点：
//  1. 列的取舍完全以"入参是否显式提供"为准（dto），而非合并后的模型值：
//     - 数值字段用指针，nil = 未提供（保留库中原值），传 0 = 显式写 0；
//     - description 用指针，nil = 未提供，传 "" = 显式清空；
//     - name / mrid / radioAreaMrid 为空字符串视为未提供。
//  2. 光伏与负荷参数同表存储，按 model_type 分流，两组专有列互斥，
//     避免更新时把另一类型的列写成 NULL。
//  3. 依赖 GORM 的 restricted 机制（Select 非 "*" 时未列入的列不进 SET）
//     实现"部分更新"语义。
//  4. 主键 id、model_type（不可变）与创建审计列不进 SET。
func buildColdStartModelUpdateColumns(dto *api.ColdStartModelSaveDTO, m *coldstartmodel.ColdStartModel) []string {
	columns := make([]string, 0, len(coldStartModelCommonColumns)+
		len(coldStartModelPhotovoltaicColumns)+len(coldStartModelLoadColumns)+2)

	if dto.Name != "" {
		columns = append(columns, coldstartmodel.ColName)
	}
	if dto.Mrid != "" {
		columns = append(columns, coldstartmodel.ColMrid)
	}
	if dto.RadioAreaMrid != "" {
		columns = append(columns, coldstartmodel.ColRadioAreaMrid)
	}
	if dto.Description != nil {
		columns = append(columns, coldstartmodel.ColDescription)
	}
	// available 允许显式置 0（不可用），故按"是否提供"决定是否写入。
	if dto.Available != nil {
		columns = append(columns, coldstartmodel.ColAvailable)
	}

	switch m.ModelType {
	case coldstartmodel.ModelTypePhotovoltaic:
		for _, c := range []struct {
			col string
			set bool
		}{
			{coldstartmodel.ColLongitude, dto.Longitude != nil},
			{coldstartmodel.ColLatitude, dto.Latitude != nil},
			{coldstartmodel.ColInstallCapacity, dto.InstallCapacity != nil},
			{coldstartmodel.ColTiltAngle, dto.TiltAngle != nil},
			{coldstartmodel.ColAzimuthAngle, dto.AzimuthAngle != nil},
			{coldstartmodel.ColAtmosphericTransmittance, dto.AtmosphericTransmittance != nil},
			{coldstartmodel.ColPowerTempCoefficient, dto.PowerTempCoefficient != nil},
			{coldstartmodel.ColSystemLossRate, dto.SystemLossRate != nil},
			{coldstartmodel.ColBaselinePeakRatio, dto.BaselinePeakRatio != nil},
		} {
			if c.set {
				columns = append(columns, c.col)
			}
		}
	case coldstartmodel.ModelTypeLoad:
		for _, c := range []struct {
			col string
			set bool
		}{
			{coldstartmodel.ColRatedPower, dto.RatedPower != nil},
			{coldstartmodel.ColCoincidenceFactor, dto.CoincidenceFactor != nil},
			{coldstartmodel.ColWorkdayFactor, dto.WorkdayFactor != nil},
			{coldstartmodel.ColTempSensitivity, dto.TempSensitivity != nil},
			{coldstartmodel.ColTempBaseline, dto.TempBaseline != nil},
		} {
			if c.set {
				columns = append(columns, c.col)
			}
		}
	}

	// 审计列：更新时间。
	columns = append(columns, coldstartmodel.ColUpdateTime, coldstartmodel.ColUpdateTimeStamp)
	return columns
}

// {{PASSWORD_93b7e2a0e33f28b6}} 参数校验 {{PASSWORD_93b7e2a0e33f28b6}}

// validateColdStartModel 校验冷启动模型参数（新增与修改共用同一套规则）。
//
// 修改场景下入参已与库中原值合并，因此此处按"最终值"校验；
// 合并后仍为空的必填项会在这里被拦截。
func validateColdStartModel(m *coldstartmodel.ColdStartModel) error {
	if strings.TrimSpace(m.Name) == "" {
		return errors.WithCode(code.ErrBusinessCode, "参数名称不能为空")
	}
	if strings.TrimSpace(m.Mrid) == "" && strings.TrimSpace(m.RadioAreaMrid) == "" {
		return errors.WithCode(code.ErrBusinessCode, "预测对象mrid与台区mrid至少填写一个")
	}
	switch m.ModelType {
	case coldstartmodel.ModelTypePhotovoltaic:
		return validatePhotovoltaicParams(m)
	case coldstartmodel.ModelTypeLoad:
		return validateLoadParams(m)
	default:
		return errors.WithCode(code.ErrBusinessCode, "模型类型非法，应为 Photovoltaic（光伏）或 Load（负荷）")
	}
}

// validatePhotovoltaicParams 校验光伏（PVWatts 物理模型）参数。
func validatePhotovoltaicParams(m *coldstartmodel.ColdStartModel) error {
	if err := requireFloat(m.Longitude, "经度"); err != nil {
		return err
	}
	if err := checkRange(*m.Longitude, -180, 180, "经度"); err != nil {
		return err
	}
	if err := requireFloat(m.Latitude, "纬度"); err != nil {
		return err
	}
	if err := checkRange(*m.Latitude, -90, 90, "纬度"); err != nil {
		return err
	}
	if err := requireFloat(m.InstallCapacity, "装机容量"); err != nil {
		return err
	}
	if *m.InstallCapacity <= 0 {
		return errors.WithCode(code.ErrBusinessCode, "装机容量必须大于0")
	}
	if err := requireFloat(m.TiltAngle, "组件倾角"); err != nil {
		return err
	}
	if err := checkRange(*m.TiltAngle, 0, 90, "组件倾角"); err != nil {
		return err
	}
	if err := requireFloat(m.AzimuthAngle, "方位角"); err != nil {
		return err
	}
	if err := checkRange(*m.AzimuthAngle, 0, 360, "方位角"); err != nil {
		return err
	}
	if err := requireFloat(m.AtmosphericTransmittance, "大气透过率"); err != nil {
		return err
	}
	if err := checkRange(*m.AtmosphericTransmittance, 0, 1, "大气透过率"); err != nil {
		return err
	}
	if err := requireFloat(m.PowerTempCoefficient, "功率温度系数"); err != nil {
		return err
	}
	// 功率温度系数为负表示组件温度升高导致出力下降，允许 0（无温度效应）。
	if err := checkRange(*m.PowerTempCoefficient, -1, 0, "功率温度系数"); err != nil {
		return err
	}
	if err := requireFloat(m.SystemLossRate, "系统损耗率"); err != nil {
		return err
	}
	if err := checkRange(*m.SystemLossRate, 0, 1, "系统损耗率"); err != nil {
		return err
	}
	if err := requireFloat(m.BaselinePeakRatio, "基线峰值出力比"); err != nil {
		return err
	}
	if err := checkRange(*m.BaselinePeakRatio, 0, 1, "基线峰值出力比"); err != nil {
		return err
	}
	return nil
}

// validateLoadParams 校验负荷参数。
func validateLoadParams(m *coldstartmodel.ColdStartModel) error {
	if err := requireFloat(m.RatedPower, "负荷总额定功率"); err != nil {
		return err
	}
	if *m.RatedPower <= 0 {
		return errors.WithCode(code.ErrBusinessCode, "负荷总额定功率必须大于0")
	}
	if err := requireFloat(m.CoincidenceFactor, "同时系数"); err != nil {
		return err
	}
	if err := checkRange(*m.CoincidenceFactor, 0, 1, "同时系数"); err != nil {
		return err
	}
	if err := requireFloat(m.WorkdayFactor, "工作日系数"); err != nil {
		return err
	}
	if *m.WorkdayFactor <= 0 {
		return errors.WithCode(code.ErrBusinessCode, "工作日系数必须大于0")
	}
	if err := requireFloat(m.TempSensitivity, "温度敏感系数"); err != nil {
		return err
	}
	// 温度敏感系数可正可负（夏季降温类负荷通常为负）。
	if err := checkRange(*m.TempSensitivity, -100, 100, "温度敏感系数"); err != nil {
		return err
	}
	if err := requireFloat(m.TempBaseline, "温度基线"); err != nil {
		return err
	}
	if err := checkRange(*m.TempBaseline, -50, 60, "温度基线"); err != nil {
		return err
	}
	return nil
}

// requireFloat 校验必填数值参数。
func requireFloat(v *float64, name string) error {
	if v == nil {
		return errors.WithCode(code.ErrBusinessCode, "%s不能为空", name)
	}
	return nil
}

// checkRange 校验数值参数取值范围（闭区间）。
func checkRange(v, min, max float64, name string) error {
	if v < min || v > max {
		return errors.WithCode(code.ErrBusinessCode, "%s取值需在[%v,%v]之间，当前为%v", name, min, max, v)
	}
	return nil
}

// {{PASSWORD_93b7e2a0e33f28b6}} DTO ↔ Model 转换 {{PASSWORD_93b7e2a0e33f28b6}}

// coldStartModelFromDTO DTO → Model。
//
// base 非空时以 base（原记录）为底稿，只覆盖 DTO 中实际传入的字段，
// 实现"未传字段保留原值"的部分更新语义。
func coldStartModelFromDTO(dto *api.ColdStartModelSaveDTO, base *coldstartmodel.ColdStartModel) *coldstartmodel.ColdStartModel {
	m := &coldstartmodel.ColdStartModel{}
	if base != nil {
		*m = *base
	}
	if dto == nil {
		return m
	}

	if dto.ID != "" {
		m.ID = dto.ID
	}
	if dto.Name != "" {
		m.Name = dto.Name
	}
	if dto.ModelType != "" {
		m.ModelType = dto.ModelType
	}
	if dto.Mrid != "" {
		m.Mrid = dto.Mrid
	}
	if dto.RadioAreaMrid != "" {
		m.RadioAreaMrid = dto.RadioAreaMrid
	}
	if dto.Description != nil {
		m.Description = *dto.Description
	}
	if dto.Available != nil {
		m.Available = *dto.Available
	}

	// 光伏参数。
	if dto.Longitude != nil {
		m.Longitude = dto.Longitude
	}
	if dto.Latitude != nil {
		m.Latitude = dto.Latitude
	}
	if dto.InstallCapacity != nil {
		m.InstallCapacity = dto.InstallCapacity
	}
	if dto.TiltAngle != nil {
		m.TiltAngle = dto.TiltAngle
	}
	if dto.AzimuthAngle != nil {
		m.AzimuthAngle = dto.AzimuthAngle
	}
	if dto.AtmosphericTransmittance != nil {
		m.AtmosphericTransmittance = dto.AtmosphericTransmittance
	}
	if dto.PowerTempCoefficient != nil {
		m.PowerTempCoefficient = dto.PowerTempCoefficient
	}
	if dto.SystemLossRate != nil {
		m.SystemLossRate = dto.SystemLossRate
	}
	if dto.BaselinePeakRatio != nil {
		m.BaselinePeakRatio = dto.BaselinePeakRatio
	}

	// 负荷参数。
	if dto.RatedPower != nil {
		m.RatedPower = dto.RatedPower
	}
	if dto.CoincidenceFactor != nil {
		m.CoincidenceFactor = dto.CoincidenceFactor
	}
	if dto.WorkdayFactor != nil {
		m.WorkdayFactor = dto.WorkdayFactor
	}
	if dto.TempSensitivity != nil {
		m.TempSensitivity = dto.TempSensitivity
	}
	if dto.TempBaseline != nil {
		m.TempBaseline = dto.TempBaseline
	}
	return m
}

// coldStartModelToVO Model → VO。
func coldStartModelToVO(m *coldstartmodel.ColdStartModel) *api.ColdStartModelVO {
	if m == nil {
		return nil
	}
	return &api.ColdStartModelVO{
		ID:            m.ID,
		Name:          m.Name,
		ModelType:     m.ModelType,
		Mrid:          m.Mrid,
		RadioAreaMrid: m.RadioAreaMrid,
		Description:   m.Description,
		Available:     int(m.Available),

		Longitude:                m.Longitude,
		Latitude:                 m.Latitude,
		InstallCapacity:          m.InstallCapacity,
		TiltAngle:                m.TiltAngle,
		AzimuthAngle:             m.AzimuthAngle,
		AtmosphericTransmittance: m.AtmosphericTransmittance,
		PowerTempCoefficient:     m.PowerTempCoefficient,
		SystemLossRate:           m.SystemLossRate,
		BaselinePeakRatio:        m.BaselinePeakRatio,

		RatedPower:        m.RatedPower,
		CoincidenceFactor: m.CoincidenceFactor,
		WorkdayFactor:     m.WorkdayFactor,
		TempSensitivity:   m.TempSensitivity,
		TempBaseline:      m.TempBaseline,

		CreateTime:      m.CreateTime,
		CreateTimeStamp: m.CreateTimeStamp,
		UpdateTime:      m.UpdateTime,
		UpdateTimeStamp: m.UpdateTimeStamp,
	}
}

// coldStartModelListToVO 列表批量转换。
func coldStartModelListToVO(list []*coldstartmodel.ColdStartModel) []*api.ColdStartModelVO {
	result := make([]*api.ColdStartModelVO, 0, len(list))
	for _, item := range list {
		result = append(result, coldStartModelToVO(item))
	}
	return result
}

// {{PASSWORD_93b7e2a0e33f28b6}} 增删改查 {{PASSWORD_93b7e2a0e33f28b6}}

// Add 新增冷启动模型参数（光伏 / 负荷）。
//
// 行为：
//   - 按 modelType 分流校验必填项与取值范围；
//   - 服务端生成雪花 ID 与审计时间；
//   - 与另一类型互斥的专有列写 NULL。
func (c coldStartModelService) Add(context *gin.Context, dto *api.ColdStartModelSaveDTO) (string, error) {
	if dto == nil {
		return "", errors.WithCode(code.ErrBusinessCode, "请求参数不能为空")
	}
	m := coldStartModelFromDTO(dto, nil)
	if m.Available == 0 && dto.Available == nil {
		// 未显式指定时默认可用。
		m.Available = 1
	}
	if err := validateColdStartModel(m); err != nil {
		return "", err
	}

	now := time.Now()
	m.ID = common.GenerateID()
	m.CreateTime = now.Format("2006-01-02 15:04:05")
	m.CreateTimeStamp = now.Unix()
	m.UpdateTime = m.CreateTime
	m.UpdateTimeStamp = m.CreateTimeStamp

	if err := c.srv.Store().GetGORMDB().WithContext(context).
		Create(m).Error; err != nil {
		log.Errorf("冷启动模型参数新增失败: %v", err)
		return "", errors.WithCode(code.ErrBusinessCode, "新增失败: %v", err)
	}
	return m.ID, nil
}

// Update 修改冷启动模型参数。
//
// 语义：
//   - id 必填；
//   - 以库中原记录为底稿合并 DTO：DTO 未传的字段保留原值；
//   - 按 modelType 分流构造更新列清单，主键与创建审计列不参与更新。
func (c coldStartModelService) Update(context *gin.Context, dto *api.ColdStartModelSaveDTO) (bool, error) {
	if dto == nil || strings.TrimSpace(dto.ID) == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "主键id不能为空")
	}

	base, err := c.getModel(context, dto.ID)
	if err != nil {
		return false, err
	}
	if base == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "冷启动模型参数不存在: %s", dto.ID)
	}
	// modelType 决定两组专有列的生效集合，属于表的结构属性，不允许修改；
	// 如需切换类型，请删除后重新新增，避免残留另一类型的列值。
	if dto.ModelType != "" && dto.ModelType != base.ModelType {
		return false, errors.WithCode(code.ErrBusinessCode,
			"不支持修改模型类型，如需切换请删除后重新新增")
	}

	m := coldStartModelFromDTO(dto, base)
	if err := validateColdStartModel(m); err != nil {
		return false, err
	}

	now := time.Now()
	m.UpdateTime = now.Format("2006-01-02 15:04:05")
	m.UpdateTimeStamp = now.Unix()

	result := c.srv.Store().GetGORMDB().WithContext(context).
		Model(&coldstartmodel.ColdStartModel{}).
		Where("id = ?", m.ID).
		Select(buildColdStartModelUpdateColumns(dto, m)).
		Updates(m)
	if result.Error != nil {
		log.Errorf("冷启动模型参数修改失败: %v", result.Error)
		return false, errors.WithCode(code.ErrBusinessCode, "修改失败: %v", result.Error)
	}
	return true, nil
}

// Delete 删除冷启动模型参数（按 id 物理删除）。
func (c coldStartModelService) Delete(context *gin.Context, id string) (bool, error) {
	if strings.TrimSpace(id) == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "主键id不能为空")
	}
	result := c.srv.Store().GetGORMDB().WithContext(context).
		Where("id = ?", id).
		Delete(&coldstartmodel.ColdStartModel{})
	if result.Error != nil {
		log.Errorf("冷启动模型参数删除失败: %v", result.Error)
		return false, errors.WithCode(code.ErrBusinessCode, "删除失败: %v", result.Error)
	}
	if result.RowsAffected == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "冷启动模型参数不存在: %s", id)
	}
	return true, nil
}

// Get 按 id 查询单条冷启动模型参数。
func (c coldStartModelService) Get(context *gin.Context, id string) (*api.ColdStartModelVO, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "主键id不能为空")
	}
	m, err := c.getModel(context, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "冷启动模型参数不存在: %s", id)
	}
	return coldStartModelToVO(m), nil
}

// List 查询冷启动模型参数列表（不分页）。
func (c coldStartModelService) List(context *gin.Context, dto api.ColdStartModelQueryDTO) ([]*api.ColdStartModelVO, error) {
	var list []*coldstartmodel.ColdStartModel
	if err := c.buildQuery(context, dto).Order("create_time_stamp desc").Find(&list).Error; err != nil {
		log.Errorf("冷启动模型参数列表查询失败: %v", err)
		return nil, errors.WithCode(code.ErrBusinessCode, "查询失败: %v", err)
	}
	return coldStartModelListToVO(list), nil
}

// Page 分页查询冷启动模型参数。
func (c coldStartModelService) Page(context *gin.Context, dto api.ColdStartModelQueryDTO) ([]*api.ColdStartModelVO, int64, error) {
	page := dto.Page
	if page <= 0 {
		page = 1
	}
	rows := dto.Rows
	if rows <= 0 {
		rows = 20
	}

	var total int64
	if err := c.buildQuery(context, dto).Count(&total).Error; err != nil {
		log.Errorf("冷启动模型参数分页计数失败: %v", err)
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "查询失败: %v", err)
	}

	var list []*coldstartmodel.ColdStartModel
	if err := c.buildQuery(context, dto).
		Order("create_time_stamp desc").
		Limit(int(rows)).
		Offset(int((page - 1) * rows)).
		Find(&list).Error; err != nil {
		log.Errorf("冷启动模型参数分页查询失败: %v", err)
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "查询失败: %v", err)
	}
	return coldStartModelListToVO(list), total, nil
}

// getModel 按 id 取原始记录（内部使用，返回 Model）。
func (c coldStartModelService) getModel(context *gin.Context, id string) (*coldstartmodel.ColdStartModel, error) {
	var m coldstartmodel.ColdStartModel
	if err := c.srv.Store().GetGORMDB().WithContext(context).
		Where("id = ?", id).
		Take(&m).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		log.Errorf("冷启动模型参数查询失败: %v", err)
		return nil, errors.WithCode(code.ErrBusinessCode, "查询失败: %v", err)
	}
	return &m, nil
}

// buildQuery 构造列表 / 分页查询条件。
func (c coldStartModelService) buildQuery(context *gin.Context, dto api.ColdStartModelQueryDTO) *gorm.DB {
	db := c.srv.Store().GetGORMDB().WithContext(context).
		Model(&coldstartmodel.ColdStartModel{})
	if name := strings.TrimSpace(dto.Name); name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	}
	if modelType := strings.TrimSpace(dto.ModelType); modelType != "" {
		db = db.Where("model_type = ?", modelType)
	}
	if mrid := strings.TrimSpace(dto.Mrid); mrid != "" {
		db = db.Where("mrid = ?", mrid)
	}
	if radioAreaMrid := strings.TrimSpace(dto.RadioAreaMrid); radioAreaMrid != "" {
		db = db.Where("radio_area_mrid = ?", radioAreaMrid)
	}
	if dto.Available != nil {
		db = db.Where("available = ?", *dto.Available)
	}
	return db
}
