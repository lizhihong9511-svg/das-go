package api

// CalculationReqDTO 潮流计算请求DTO
type CalculationReqDTO struct {
	Property  *CalculationPropertyDTO          `json:"property"`
	Relation  map[string]*CalculationRelationDTO `json:"relation"`
}

// CalculationPropertyDTO 潮流计算属性DTO
type CalculationPropertyDTO struct {
	Grid        []*CalculationGridDTO        `json:"grid"`
	Bus         []*CalculationBusDTO         `json:"bus"`
	SwitchX     []*CalculationSwitchDTO      `json:"switch"`
	Line        []*CalculationLineDTO        `json:"line"`
	Transformer []*CalculationTransformerDTO `json:"transformer"`
	Load        []*CalculationLoadDTO        `json:"load"`
	Storage     []*CalculationStorageDTO     `json:"storage"`
}

// CalculationGridDTO 外部电网DTO
type CalculationGridDTO struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	VmPu     float64 `json:"vm_pu"`
	VaDegree float64 `json:"va_degree"`
}

// CalculationBusDTO 母线DTO
type CalculationBusDTO struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Type string  `json:"type"`
	VnKv float64 `json:"vn_kv"`
}

// CalculationSwitchDTO 开关DTO
type CalculationSwitchDTO struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Et      string `json:"et"`
	Closed  bool   `json:"closed"`
}

// CalculationLineDTO 线路DTO
type CalculationLineDTO struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	ROhmPerKm   float64 `json:"r_ohm_per_km"`
	XOhmPerKm   float64 `json:"x_ohm_per_km"`
	CNfPerKm    float64 `json:"c_nf_per_km"`
	MaxIKa      float64 `json:"max_i_ka"`
	LengthKm    float64 `json:"length_km"`
}

// CalculationTransformerDTO 变压器DTO
type CalculationTransformerDTO struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	SnMva       float64 `json:"sn_mva"`
	VnHvKv      float64 `json:"vn_hv_kv"`
	VnLvKv      float64 `json:"vn_lv_kv"`
	VkPercent   float64 `json:"vk_percent"`
	VkrPercent  float64 `json:"vkr_percent"`
	PfeKw       float64 `json:"pfe_kw"`
	I0Percent   float64 `json:"i0_percent"`
	ShiftDegree float64 `json:"shift_degree"`
}

// CalculationLoadDTO 负荷DTO
type CalculationLoadDTO struct {
	ID string `json:"id"`
}

// CalculationStorageDTO 储能DTO
type CalculationStorageDTO struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Scaling float64 `json:"scaling"`
	MaxEMwh float64 `json:"max_e_mwh"`
	PMw     float64 `json:"p_mw"`
	QMvar   float64 `json:"q_mvar"`
}

// CalculationRelationDTO 连接关系DTO
type CalculationRelationDTO struct {
	From string `json:"from"`
	To   string `json:"to"`
}
