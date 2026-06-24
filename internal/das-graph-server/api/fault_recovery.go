package api

// GraphFaData : ut.das.module.topo.api.toolbox.dto.GraphFaData
type GraphFaData struct {
	// 邻接表：SwitchDTO -> 下游设备集合
	Nodes        map[string]*SwitchDTO          `json:"nodes"`
	AdjacencyMap map[string]map[string]struct{} `json:"adjacencyMap"`
	// 父节点映射：子节点 -> 父节点
	ParentMap map[string]string `json:"parentMap"`
}
