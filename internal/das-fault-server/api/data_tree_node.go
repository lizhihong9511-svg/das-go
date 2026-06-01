package api

/**
 * @author 周伟成
 * @description 数据树节点对象
 * @date 2021/8/2
 */

// DataTreeNode 数据树节点对象
type DataTreeNode struct {
	Assign    bool            `json:"assign" gorm:"-"`    // 是否分配
	ID        string          `json:"id" gorm:"-"`        // Id
	Label     string          `json:"label" gorm:"-"`     // 名称
	Type      string          `json:"type" gorm:"-"`      // 类型
	ParentID  string          `json:"parentId" gorm:"-"`  // 父Id
	OtherInfo interface{}     `json:"otherInfo" gorm:"-"` // 其他信息
	HasChild  bool            `json:"hasChild" gorm:"-"`  // 是否有子节点
	Children  []*DataTreeNode `json:"children" gorm:"-"`  // 子节点
}
