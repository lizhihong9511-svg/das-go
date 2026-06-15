package dto

/**
 * @author wangshuo1
 * @time 2026/6/9 16:07
 * @desc 转供块和路径信息类 存储搜索结果
 * @version 1.0
 */

type RouteAndBlock struct {
	StartDevId              string                // 起始设备ID
	BlockNo                 int                   // 块编号
	PendingTransferAreaDesc string                // 待转供区域描述
	BlockEquipIds           map[string]struct{}   // 转供块设备集合（Go用map模拟Set）
	RouteEquipIds           map[string]struct{}   // 转供路径设备集合（联络开关）
	PathPowerSourceMap      map[string]string     // 路径电源映射
	InsEquipIds             map[string]struct{}   // 隔离开关集合
	AllEquipIds             map[string]struct{}   // 所有搜索到的设备集合
	MapRouteInfo            map[string]*RouteInfo // 路径连接关系：父设备 -> 子设备集合
	Fblockfuk               float64               // 块负荷
	RealOneFeedBlockfuk     float64               // 真实单馈线块负荷
}

// NewRouteAndBlock 构造函数：初始化所有集合
func NewRouteAndBlock() *RouteAndBlock {
	return &RouteAndBlock{
		BlockEquipIds:      make(map[string]struct{}),
		RouteEquipIds:      make(map[string]struct{}),
		InsEquipIds:        make(map[string]struct{}),
		AllEquipIds:        make(map[string]struct{}),
		MapRouteInfo:       make(map[string]*RouteInfo),
		PathPowerSourceMap: make(map[string]string),
	}
}

// RouteInfo 路径信息结构体
// 对应Java类：ut.pw.das.fault.service.FaLoadTransferServer.Dto.RouteInfo
type RouteInfo struct {
	StrFeederId       string  // 所属馈线ID
	StrSourceFeederId string  // 源馈线ID
	NDgFlag           int     // 电源点标志：1=电源侧，0=负荷侧
	FfdrMaxCur        float64 // 配电线最大允许电流
	Fcurfuk           float64 // 配电线当前电流
	Ffdryb            float64 // 配电线预备力（最大电流 - 当前电流）
	Fblockfuk         float64 // 转供块负荷
	StrRutDevId       string  // 联络开关ID
	StrRutDgDevId     string  // 电源点设备ID
	StrFeederName     string  // 配电线名称
}

// AddBlockEquip 添加转供块设备（对齐Java addBlockEquip）
func (r *RouteAndBlock) AddBlockEquip(equipId string) {
	r.BlockEquipIds[equipId] = struct{}{}
}

// AddRouteEquip 添加转供路径设备（对齐Java addRouteEquip）
func (r *RouteAndBlock) AddRouteEquip(equipId string) {
	r.RouteEquipIds[equipId] = struct{}{}
}

// AddMapRouteInfo 添加路径信息（对齐Java addMapRouteInfo）
func (r *RouteAndBlock) AddMapRouteInfo(equipId string, routeInfo *RouteInfo) {
	r.MapRouteInfo[equipId] = routeInfo
}

// IsEmpty 判断转供块是否为空（对齐Java isEmpty）
func (r *RouteAndBlock) IsEmpty() bool {
	return len(r.BlockEquipIds) == 0
}

// GetSetBlockEquip 获取转供块设备集合（对齐Java）
// 返回 slice 模拟 Set
func (r *RouteAndBlock) GetSetBlockEquip() []string {
	return setToSlice(r.BlockEquipIds)
}

// GetSetRouteEquip 获取转供路径设备集合（对齐Java）
func (r *RouteAndBlock) GetSetRouteEquip() []string {
	return setToSlice(r.RouteEquipIds)
}

// GetSetInsEquip 获取隔离开关集合（对齐Java）
func (r *RouteAndBlock) GetSetInsEquip() []string {
	return setToSlice(r.InsEquipIds)
}

// SetStartDevId
// ------------------- 以下是给上层搜索类使用的 Setter -------------------
func (r *RouteAndBlock) SetStartDevId(id string) {
	r.StartDevId = id
}

func (r *RouteAndBlock) SetAllEquipIds(ids []string) {
	r.AllEquipIds = sliceToSet(ids)
}

func (r *RouteAndBlock) SetInsEquipIds(ids []string) {
	r.InsEquipIds = sliceToSet(ids)
}

func (r *RouteAndBlock) SetPathPowerSourceMap(m map[string]string) {
	r.PathPowerSourceMap = m
}

// GetRouteEquipIds
// ------------------- 便捷 Getter（方便上层使用） -------------------
func (r *RouteAndBlock) GetRouteEquipIds() []string {
	return setToSlice(r.RouteEquipIds)
}

func (r *RouteAndBlock) GetBlockEquipIds() []string {
	return setToSlice(r.BlockEquipIds)
}

// ------------------- 工具函数：内部使用 -------------------
// setToSlice map[string]struct{} 转 []string
func setToSlice(s map[string]struct{}) []string {
	slice := make([]string, 0, len(s))
	for k := range s {
		slice = append(slice, k)
	}
	return slice
}

// sliceToSet []string 转 map[string]struct{}
func sliceToSet(s []string) map[string]struct{} {
	m := make(map[string]struct{}, len(s))
	for _, id := range s {
		m[id] = struct{}{}
	}
	return m
}

// BlockInfo 块信息
type BlockInfo struct {
	BlockNo                 int                 // 转供块编号，唯一id
	TransferFlag            int                 // 是否已转供 =0 未计算 =1 已转供 =2 已被排除转供 3= 预备力不足无法转供
	FinalTransferRouteDevId string              // 最终转供路径设备，记录对应转供路径的联络开关id
	MinRouteEquipIds        map[string]struct{} // 该小块的联络开关
	UserCount               int                 // 用户数
	MajorUserCount          int                 // 重要用户数
	MinBlockLoad            float64             // 块负荷
	MinBlockEquipIds        map[string]struct{} // 块设备
	AutoDevIds              map[string]struct{} // 可以遥控的围成设备
	TransferRouteCount      int                 // 转供的路径数
	TransferRouteDevIds     map[string]struct{} // 转供的路径key
	ExcludedRouteDevIds     map[string]struct{} // 排除的路径key
}

// NewBlockInfo 创建 BlockInfo 并初始化集合字段
func NewBlockInfo() *BlockInfo {
	return &BlockInfo{
		MinRouteEquipIds:    make(map[string]struct{}),
		MinBlockEquipIds:    make(map[string]struct{}),
		AutoDevIds:          make(map[string]struct{}),
		TransferRouteDevIds: make(map[string]struct{}),
		ExcludedRouteDevIds: make(map[string]struct{}),
	}
}
