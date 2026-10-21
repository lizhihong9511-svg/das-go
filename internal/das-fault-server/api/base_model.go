package api

import (
	"context"
	"time"

	"gorm.io/gorm"
)

/**
 * @author wangshuo1
 * @time 2026/5/21 13:49
 * @desc 基础实体
 * @version 1.0
 */

// defaultOperator 默认操作人（系统自动触发时使用）
const defaultOperator = "System"

type operatorKey struct{}

// WithOperator 向 context 中写入当前操作人
func WithOperator(ctx context.Context, operator string) context.Context {
	if operator == "" {
		return ctx
	}
	return context.WithValue(ctx, operatorKey{}, operator)
}

// OperatorFromContext 从 context 中读取当前操作人，未设置时返回默认值
func OperatorFromContext(ctx context.Context) string {
	if ctx != nil {
		if v, ok := ctx.Value(operatorKey{}).(string); ok && v != "" {
			return v
		}
	}
	return defaultOperator
}

// BaseModel 基础实体
type BaseModel struct {
	CreateBy   string     `gorm:"column:create_by;comment:创建人" json:"createBy,omitempty"`
	CreateTime *time.Time `gorm:"column:create_time;comment:创建时间" json:"createTime,omitempty"`
	UpdateTime *time.Time `gorm:"column:update_time;comment:更新时间" json:"updateTime,omitempty"`
	UpdateBy   string     `gorm:"column:update_by;comment:更新人" json:"updateBy,omitempty"`
}

// BeforeCreate 创建时自动补充创建人/创建时间（已有值不覆盖），并补充更新人/更新时间
func (b *BaseModel) BeforeCreate(tx *gorm.DB) error {
	now := time.Now()
	if b.CreateTime == nil {
		b.CreateTime = &now
	}
	if b.CreateBy == "" {
		b.CreateBy = OperatorFromContext(tx.Statement.Context)
	}
	if b.UpdateTime == nil {
		b.UpdateTime = &now
	}
	if b.UpdateBy == "" {
		b.UpdateBy = OperatorFromContext(tx.Statement.Context)
	}
	return nil
}

// BeforeUpdate 更新时自动补充更新人/更新时间
func (b *BaseModel) BeforeUpdate(tx *gorm.DB) error {
	now := time.Now()
	if b.UpdateTime == nil {
		b.UpdateTime = &now
	}
	if b.UpdateBy == "" {
		b.UpdateBy = OperatorFromContext(tx.Statement.Context)
	}
	return nil
}
