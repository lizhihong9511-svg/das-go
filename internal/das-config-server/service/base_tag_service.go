package service

import (
	"fmt"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasetag"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type baseTagService struct {
	srv srv_interface.Service
}

func newBaseTagService(srv srv_interface.Service) srv_interface.BaseTagService {
	return &baseTagService{
		srv: srv,
	}
}

// Add 新增自定义标识牌（持久化逻辑待 BaseTagRepository 就绪后接入）。
func (s *baseTagService) Add(c *gin.Context, t *tbasetag.TBaseTag) (bool, error) {
	if t == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "标识牌参数不能为空")
	}
	t.Mrid = utils.GenerateSnowflakeIDStr()
	zeroStr := "0"
	zeroInt := int32(0)
	t.TypeCode = &zeroStr
	if t.BuiltIn == nil {
		t.BuiltIn = &zeroInt
	}
	err := s.srv.Store().GetGORMDB().WithContext(c).Create(t).Error
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "操作数据库异常！请联系管理员！")
	}
	return true, nil
}

// Update 更新自定义标识牌（持久化逻辑待 BaseTagRepository 就绪后接入）。
func (s *baseTagService) Update(c *gin.Context, t *tbasetag.TBaseTag) (bool, error) {
	if t == nil || t.Mrid == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "标识牌 mrid 不能为空")
	}
	var existingTag tbasetag.TBaseTag
	err := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbasetag.TBaseTag{}).Where("mrid = ?", t.Mrid).First(&existingTag).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.WithCode(code.ErrBusinessCode, "该条记录不存在")
		} else {
			return false, errors.WithCode(code.ErrBusinessCode, "操作数据库异常！请联系管理员！")
		}
	}
	if existingTag.BuiltIn != nil && *existingTag.BuiltIn == 1 {
		return false, errors.WithCode(code.ErrBusinessCode, "固有标识牌不允许修改")
	}
	timeUnix := time.Now().UnixMilli()
	t.CreateTime = &timeUnix
	err = s.srv.Store().GetGORMDB().WithContext(c).Model(&tbasetag.TBaseTag{}).Save(t).Error
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "操作数据库异常！请联系管理员！")
	}
	return true, nil
}

// Delete 按 mrid 删除自定义标识牌。
// 业务规则：先按 mrid 查询；若记录存在且 built_in == 1（固有标识牌），拒绝删除。
// 否则调用 GORM Delete 物理删除，并返回删除结果。
func (s *baseTagService) Delete(c *gin.Context, mrid string) (bool, error) {
	if mrid == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "标识牌 mrid 不能为空")
	}

	db := s.srv.Store().GetGORMDB().WithContext(c)

	// 1. 查询待删除记录，确认存在并读取 built_in 标记。
	var existingTag tbasetag.TBaseTag
	err := db.Table(tbasetag.TableNameTBaseTag).Where("mrid = ?", mrid).First(&existingTag).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 不存在视为删除失败，与 Java 端 removeById 返回 false 语义一致。
			return false, errors.WithCode(code.ErrBusinessCode, "该条记录不存在")
		}
		return false, errors.WithCode(code.ErrBusinessCode, "操作数据库异常！请联系管理员！")
	}

	// 2. 固有标识牌不允许删除。
	if existingTag.BuiltIn != nil && *existingTag.BuiltIn == 1 {
		return false, errors.WithCode(code.ErrBusinessCode, "固有标识牌不允许删除")
	}

	// 3. 执行物理删除。
	if err := db.Table(tbasetag.TableNameTBaseTag).Where("mrid = ?", mrid).Delete(&tbasetag.TBaseTag{}).Error; err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "操作数据库异常！请联系管理员！")
	}
	return true, nil
}

// Page 分页查询标识牌。
// 入参：DTO 含 typeCode / keyword / logicFactorCode / builtIn + pageNo/pageSize。
// 行为：与 Java BaseTagController#page + BaseTagService#pageResult 对齐：
//  1. keyword 非空时自动包 % 实现模糊匹配（命中 type_name / type_code / description / fallback_custom_msg）；
//  2. typeCode / logicFactorCode / builtIn 精确匹配（nil 不过滤）；
//  3. 按 pageNo/pageSize 分页（缺省 1/20），返回总记录数。
func (s *baseTagService) Page(c *gin.Context, dto *tbasetag.TBaseTagQueryDTO) ([]*tbasetag.TBaseTag, int64, error) {
	if dto == nil {
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "分页查询参数不能为空")
	}

	db := s.srv.Store().GetGORMDB().WithContext(c).Table(tbasetag.TableNameTBaseTag)
	db = applyBaseTagFilters(db, dto)
	// 计算总数（用与列表相同的过滤条件）
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, errors.WithCode(code.ErrBusinessCode, "操作数据库异常！请联系管理员！")
	}

	pageNo := int64(1)
	pageSize := int64(20)
	if dto.Page != nil && *dto.Page > 0 {
		pageNo = *dto.Page
	}
	if dto.Rows != nil && *dto.Rows > 0 {
		pageSize = *dto.Rows
	}
	var list []*tbasetag.TBaseTag
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(&pageNo, &pageSize)
	if err := db.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("create_time DESC").
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return list, total, nil
}

// List 全量/条件查询标识牌（不分页）。
// 入参：DTO 含 typeCode / keyword / logicFactorCode。
// 行为：与 Java BaseTagController#list + BaseTagService#listResult 对齐。
func (s *baseTagService) List(c *gin.Context, dto *tbasetag.TBaseTagQueryDTO) ([]*tbasetag.TBaseTag, error) {
	if dto == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询参数不能为空")
	}

	db := s.srv.Store().GetGORMDB().WithContext(c).Table(tbasetag.TableNameTBaseTag)
	db = applyBaseTagFilters(db, dto)

	var list []*tbasetag.TBaseTag
	if err := db.Order("create_time DESC, mrid ASC").Find(&list).Error; err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "操作数据库异常！请联系管理员！")
	}
	return list, nil
}

// GetById 按 mrid 查询单条标识牌（对齐 Java BaseTagController#getById）。
func (s *baseTagService) GetById(c *gin.Context, mrid string) (*tbasetag.TBaseTag, bool, error) {
	if mrid == "" {
		return nil, false, errors.WithCode(code.ErrBusinessCode, "标识牌 mrid 不能为空")
	}

	var tag tbasetag.TBaseTag
	err := s.srv.Store().GetGORMDB().WithContext(c).
		Table(tbasetag.TableNameTBaseTag).
		Where("mrid = ?", mrid).
		First(&tag).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}
		return nil, false, errors.WithCode(code.ErrBusinessCode, "操作数据库异常！请联系管理员！")
	}
	return &tag, true, nil
}

// GetBatchByIds 批量按 mrid 查询标识牌（对齐 Java BaseTagController#getBatchByIds）。
// 空入参返回空切片，不报错。
func (s *baseTagService) GetBatchByIds(c *gin.Context, mrids []string) ([]*tbasetag.TBaseTag, error) {
	if len(mrids) == 0 {
		return []*tbasetag.TBaseTag{}, nil
	}

	var list []*tbasetag.TBaseTag
	err := s.srv.Store().GetGORMDB().WithContext(c).
		Table(tbasetag.TableNameTBaseTag).
		Where("mrid IN ?", mrids).
		Order("create_time DESC").
		Find(&list).Error
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "操作数据库异常！请联系管理员！")
	}
	return list, nil
}

// applyBaseTagFilters 通用过滤：与 Java BaseTagMapper.xml 中 pageResult 对齐：
//
//	typeCode（精确） / keyword（模糊命中 type_name / description） /
//	logicFactorCode（choose 多分支：LOCK_REMOTE_CONTROL/LOCK_CLOSING/LOCK_OPENING/
//	SUPPRESS_ALARM/ENABLE_TEST_MODE/STATE_GROUNDED/FORCE_CONFIRM 各自映射到对应列=1） /
//	builtIn（精确）。
//
// keyword 自动包 %，与 Java MyBatis #{keyword} 等价。
func applyBaseTagFilters(db *gorm.DB, dto *tbasetag.TBaseTagQueryDTO) *gorm.DB {
	if dto.TypeCode != nil && *dto.TypeCode != "" {
		db = db.Where("type_code = ?", *dto.TypeCode)
	}
	if dto.Keyword != nil && *dto.Keyword != "" {
		kw := "%" + *dto.Keyword + "%"
		// MyBatis 原句：type_name LIKE #{keyword} OR description LIKE #{keyword}（含 ESCAPE '\'，LIKE 无特殊字符可忽略）
		db = db.Where("(type_name LIKE ? OR description LIKE ?)", kw, kw)
	}
	if dto.LogicFactorCode != nil && *dto.LogicFactorCode != "" {
		// 对齐 Java MyBatis <choose>/<when> 多分支。
		switch *dto.LogicFactorCode {
		case "LOCK_REMOTE_CONTROL":
			db = db.Where("lock_remote_control = ?", 1)
		case "LOCK_CLOSING":
			db = db.Where("lock_closing = ?", 1)
		case "LOCK_OPENING":
			db = db.Where("lock_opening = ?", 1)
		case "SUPPRESS_ALARM":
			db = db.Where("suppress_alarm = ?", 1)
		case "ENABLE_TEST_MODE":
			db = db.Where("enable_test_mode = ?", 1)
		case "STATE_GROUNDED":
			db = db.Where("state_grounded = ?", 1)
		case "FORCE_CONFIRM":
			db = db.Where("force_confirm = ?", 1)
		default:
			// 未知 logicFactorCode：与 Java 端语义一致，不报错、不加条件（等价于 <otherwise/> 不存在）
		}
	}
	if dto.BuiltIn != nil {
		db = db.Where("built_in = ?", *dto.BuiltIn)
	}
	return db
}
