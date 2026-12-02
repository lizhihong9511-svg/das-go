package utils

import (
	"strings"

	"git.utapp.cn/das-go/internal/pkg/locale"
	"github.com/gin-gonic/gin"
)

// excelTextEn 中文表头 / 工作表名的英文对照。
//
// 导出时按请求语言（lang 头 / Accept-Language）自动替换表头与 sheet 名；
// 未收录的文本原样保留中文，因此漏配只影响该列，不会导致导出失败。
// 新增导出列时在此补一条即可，不需要改各业务 controller。
var excelTextEn = map[string]string{
	// ========== 通用 ==========
	"唯一标识":    "MRID",
	"唯一编号":    "Unique No.",
	"名称":      "Name",
	"别名":      "Alias",
	"描述":      "Description",
	"类型":      "Type",
	"序号":      "No.",
	"前缀":      "Prefix",
	"型号":      "Model",
	"厂家":      "Manufacturer",
	"时间":      "Time",
	"值":       "Value",
	"创建时间":    "Create Time",
	"更新时间":    "Update Time",
	"状态名称":    "Status Name",
	"启用标志":    "Enabled Flag",
	"扩展预留":    "Reserved Extension",
	"资产id":    "Asset ID",
	"实物ID":    "Physical ID",
	"生产厂家":    "Manufacturer",
	"生产国家":    "Country of Origin",
	"出厂编号":    "Factory No.",
	"出厂日期":    "Manufacture Date",
	"相对空间位置x": "Relative Position X",
	"相对空间位置y": "Relative Position Y",

	// ========== 设备 / 台区 / 馈线 / 变电站 ==========
	"设备ID":        "Device ID",
	"设备sn":        "Device SN",
	"设备名称":        "Device Name",
	"设备类型":        "Device Category",
	"设备类型别名":      "Device Category Alias",
	"设备大类":        "Device Major Category",
	"设备小类":        "Device Minor Category",
	"设备小类类型":      "Device Minor Category Type",
	"设备型号":        "Device Model",
	"设备属性":        "Device Property",
	"设备在线状态":      "Device Online Status",
	"设备额定功率":      "Rated Power",
	"是否在线":        "Online",
	"是否正常运行":      "Normal Operation",
	"是否正反向隔离":     "Forward/Reverse Isolation",
	"是否为聚合体":      "Is Aggregator",
	"是否为子RTU":     "Is Sub-RTU",
	"汇聚模型":        "Convergence Model",
	"所属父设备":       "Owning Parent Device",
	"所属节点":        "Owning Node",
	"所属间隔":        "Owning Bay",
	"所属屏柜":        "Owning Cabinet",
	"所属网格":        "Owning Grid",
	"所属网格单元":      "Owning Grid Unit",
	"所属供区":        "Owning Supply Area",
	"所属责任区":       "Owning Responsibility Area",
	"所属业务类型id":    "Owning Business Type ID",
	"所属的子区域":      "Owning Sub-region",
	"所属子区域":       "Owning Sub-region",
	"所属子区域名称":     "Owning Sub-region Name",
	"所属电压等级":      "Owning Voltage Level",
	"所属厂站":        "Owning Plant/Station",
	"所属采集节点":      "Owning Acquisition Node",
	"采集服务个数":      "Acquisition Service Count",
	"基础电压":        "Base Voltage",
	"基准电压":        "Base Voltage",
	"基准电压等级":      "Base Voltage Level",
	"电压等级(kV)":    "Voltage Level(kV)",
	"供电范围":        "Power Supply Scope",
	"拓扑上级序列号":     "Topology Parent Sequence No.",
	"上级单元设备Mrid":  "Parent Unit Device MRID",
	"上级单元设备名称":    "Parent Unit Device Name",
	"模型模板变化标识":    "Model Template Change Flag",
	"台账模板变化标识":    "Ledger Template Change Flag",
	"主变id":        "Main Transformer ID",
	"主接线图名称":      "Main Wiring Diagram Name",
	"监视图":         "Monitoring Diagram",
	"主动平衡图":       "Active Balance Diagram",
	"无功功率控制图":     "Reactive Power Control Diagram",
	"常规负荷图":       "Normal Load Diagram",
	"储能图":         "Energy Storage Diagram",
	"光伏图":         "Photovoltaic Diagram",
	"风力发电图":       "Wind Power Diagram",
	"沼气图":         "Biogas Diagram",
	"充电桩图":        "Charging Pile Diagram",
	"充电枪类型":       "Charging Gun Type",
	"台区ID":        "Radio Area ID",
	"台区名称":        "Radio Area Name",
	"台区总览图":       "Radio Area Overview Diagram",
	"所属台区":        "Owning Radio Area",
	"馈线ID":        "Feeder ID",
	"馈线名称":        "Feeder Name",
	"所属馈线":        "Owning Feeder",
	"所属母线":        "Owning Busbar",
	"所属变电站":       "Owning Substation",
	"所属区域":        "Owning Region",
	"所属用户":        "Owning User",
	"变电站类型":       "Substation Type",
	"变电容量(兆伏安)":   "Transformation Capacity(MVA)",
	"变压器容量(kVA)":  "Transformer Capacity(kVA)",
	"光伏运行容量(kW)":  "PV Operating Capacity(kW)",
	"光伏装机容量(kW)":  "PV Installed Capacity(kW)",
	"系统变电站MRID":   "System Substation MRID",
	"系统变电站名称":     "System Substation Name",
	"系统子区域MRID":   "System Sub-region MRID",
	"系统子区域名称":     "System Sub-region Name",
	"系统馈线MRID":    "System Feeder MRID",
	"系统馈线名称":      "System Feeder Name",
	"系统类型":        "System Type",
	"主站系统设备MRID":  "Master System Device MRID",
	"主站系统设备名称":    "Master System Device Name",
	"主站系统变压器MRID": "Master System Transformer MRID",
	"主站系统变压器名称":   "Master System Transformer Name",
	"用户等级":        "User Level",
	"用户类型":        "User Type",
	"用户类型别名":      "User Type Alias",
	"用电用户MRID":    "Electricity User MRID",
	"用电用户名称":      "Electricity User Name",
	"电能表条形码":      "Meter Barcode",

	// ========== 终端 / RTU / 通道 ==========
	"终端ip地址":  "Terminal IP Address",
	"终端识别码":   "Terminal Identifier",
	"本机IP":    "Local IP",
	"本机监听端口":  "Local Listen Port",
	"节点IP地址":  "Node IP Address",
	"节点名":     "Node Name",
	"远端设备IP":  "Remote Device IP",
	"远端设备端口":  "Remote Device Port",
	"ip":      "IP",
	"端口":      "Port",
	"协议ID":    "Protocol ID",
	"串口参数":    "Serial Port Parameter",
	"通道的id":   "Channel ID",
	"通道名称":    "Channel Name",
	"通道类型":    "Channel Type",
	"通道描述":    "Channel Description",
	"通道状态":    "Channel Status",
	"通道规约参数":  "Channel Protocol Parameter",
	"主通道":     "Main Channel",
	"备通道1":    "Standby Channel 1",
	"备通道2":    "Standby Channel 2",
	"备通道3":    "Standby Channel 3",
	"备通道4":    "Standby Channel 4",
	"备通道5":    "Standby Channel 5",
	"连接次数":    "Connection Count",
	"上线时间":    "Online Time",
	"离线时间":    "Offline Time",
	"在离线状态":   "Online/Offline Status",
	"投运时间":    "Commissioning Time",
	"停运时间":    "Outage Time",
	"投运状态":    "In-service Status",
	"调试状态":    "Commissioning Status",
	"RTU类型":   "RTU Type",
	"RTU地址":   "RTU Address",
	"RTU名称":   "RTU Name",
	"RTU描述":   "RTU Description",
	"RTU唯一编号": "RTU Unique No.",
	"RTU链路状态": "RTU Link Status",
	"RTU状态名称": "RTU Status Name",
	"rtu的id":  "RTU ID",
	"sn编号":    "SN No.",
	"SN编号":    "SN No.",
	"SN号":     "SN No.",
	"esn编号":   "ESN Code",
	"关联RTU":   "Associated RTU",
	"所属RTU":   "Owning RTU",
	"所属RTU组":  "Owning RTU Group",
	"父节点（终端）": "Parent Node(Terminal)",

	// ========== 遥信 / 遥测 / 遥控 / 电度 / 设置 / 防误 ==========
	"遥信点名称":          "Telesignal Point Name",
	"遥信点名称前缀":        "Telesignal Point Name Prefix",
	"遥信点描述":          "Telesignal Point Description",
	"遥信点唯一标识":        "Telesignal Point MRID",
	"遥信点序号":          "Telesignal Point No.",
	"遥信点实时值":         "Telesignal Point Real-time Value",
	"遥信点质量码":         "Telesignal Point Quality Code",
	"遥信点更新时间(时间戳)":   "Telesignal Point Update Time(Timestamp)",
	"遥信点更新时间(字符串时间)": "Telesignal Point Update Time(Text)",
	"遥信RTU名称":        "Telesignal RTU Name",
	"遥信RTU唯一编号":      "Telesignal RTU Unique No.",
	"遥测点名称":          "Telemetry Point Name",
	"遥测点名称前缀":        "Telemetry Point Name Prefix",
	"遥测点描述":          "Telemetry Point Description",
	"遥测点唯一标识":        "Telemetry Point MRID",
	"遥测点序号":          "Telemetry Point No.",
	"遥测点实时值":         "Telemetry Point Real-time Value",
	"遥测点质量码":         "Telemetry Point Quality Code",
	"遥测点更新时间(时间戳)":   "Telemetry Point Update Time(Timestamp)",
	"遥测点更新时间(字符串时间)": "Telemetry Point Update Time(Text)",
	"遥测RTU名称":        "Telemetry RTU Name",
	"遥测RTU唯一编号":      "Telemetry RTU Unique No.",
	"遥控点名称":          "Telecontrol Point Name",
	"遥控点名称前缀":        "Telecontrol Point Name Prefix",
	"遥控点描述":          "Telecontrol Point Description",
	"遥控点唯一标识":        "Telecontrol Point MRID",
	"遥控点序号":          "Telecontrol Point No.",
	"遥控RTU唯一编号":      "Telecontrol RTU Unique No.",
	"电度点名称":          "Meter Point Name",
	"电度点名称前缀":        "Meter Point Name Prefix",
	"电度点描述":          "Meter Point Description",
	"电度点唯一标识":        "Meter Point MRID",
	"电度点序号":          "Meter Point No.",
	"电度点RTU唯一编号":     "Meter Point RTU Unique No.",
	"设置点名称":          "Set Point Name",
	"设置点名称前缀":        "Set Point Name Prefix",
	"设置点描述":          "Set Point Description",
	"设置点唯一标识":        "Set Point MRID",
	"设置点序号":          "Set Point No.",
	"设置点RTU唯一编号":     "Set Point RTU Unique No.",
	"防误点唯一标识":        "Anti-misoperation Point MRID",
	"防误校验标志":         "Anti-misoperation Check Flag",
	"点ID":            "Point ID",
	"点名称":            "Point Name",
	"点名称前缀":          "Point Name Prefix",
	"点序号":            "Point No.",
	"点值":             "Point Value",

	// ========== 路径 / SCADA 术语 ==========
	"路径名":  "Path Name",
	"路径别名": "Path Alias",
	"类型名称": "Type Name",
	"类型说明": "Type Description",
	"类型ID": "Type ID",
	"术语":   "Term",
	"告警类型": "Alarm Type",
}

// excelSheetEn 工作表名的英文对照（按整名匹配，避免把 "馈线数据" 之类的词拆开翻译）。
var excelSheetEn = map[string]string{
	"馈线数据":      "Feeder Data",
	"台区数据":      "Radio Area Data",
	"变电站数据":     "Substation Data",
	"变电站类型数据":   "Substation Type Data",
	"设备数据":      "Device Data",
	"终端数据":      "Terminal Data",
	"遥测类型":      "Telemetry Type",
	"术语配置":      "Term Configuration",
	"台账导出":      "Terminal Ledger",
	"台区收资数据":    "Radio Area Asset Data",
	"专变收资数据":    "Dedicated Transformer Asset Data",
	"acqNode数据": "acqNode Data",
	"acqRTU数据":  "acqRTU Data",
	"acqYx数据":   "acqYx Data",
	"acqYx实时数据": "acqYx Real-time Data",
	"acqYc数据":   "acqYc Data",
	"acqYc实时数据": "acqYc Real-time Data",
	"acqYk数据":   "acqYk Data",
	"acqSet数据":  "acqSet Data",
	"acqDd数据":   "acqDd Data",
	"acqCch数据":  "acqCch Data",
	"转发Yx数据":    "Forward Yx Data",
	"转发Yc数据":    "Forward Yc Data",
	"转发Yk数据":    "Forward Yk Data",
	"转发Set数据":   "Forward Set Data",
	"转发Dd数据":    "Forward Dd Data",
}

// ExcelLang 返回当前请求的导出语言（中文/英文）。
func ExcelLang(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return locale.Chinese
	}
	return locale.FromContext(c)
}

// LocalizeExcelText 把中文表头/表名翻译成目标语言。
// 英文模式下先按整名匹配工作表字典，再按表头字典匹配；保留模板表头的前导 "*"。
// 未收录时原样返回，保证不出现空表头。
func LocalizeExcelText(text, lang string) string {
	if text == "" || !strings.EqualFold(strings.TrimSpace(lang), locale.English) {
		return text
	}
	if en, ok := excelSheetEn[text]; ok {
		return en
	}
	star := ""
	key := text
	if strings.HasPrefix(key, "*") {
		star = "*"
		key = strings.TrimLeft(key, "*")
	}
	if en, ok := excelTextEn[strings.TrimSpace(key)]; ok {
		return star + en
	}
	return text
}

// localizeExcelConfig 在英文请求下返回一份翻译后的配置副本，不修改调用方传入的配置。
func localizeExcelConfig(c *gin.Context, config *ExcelConfig) *ExcelConfig {
	if config == nil || !strings.EqualFold(ExcelLang(c), locale.English) {
		return config
	}
	lang := locale.English
	out := *config
	out.SheetName = LocalizeExcelText(config.SheetName, lang)
	if len(config.Headers) > 0 {
		headers := make([]ExcelHeader, len(config.Headers))
		copy(headers, config.Headers)
		for i := range headers {
			headers[i].Title = LocalizeExcelText(headers[i].Title, lang)
		}
		out.Headers = headers
	}
	return &out
}

// HeaderTitleMatched 判断 Excel 中的表头是否与期望表头一致。
// 中英文表头都接受，保证英文模板填好后导入时仍然能通过校验。
func HeaderTitleMatched(actual, expected string) bool {
	if actual == expected {
		return true
	}
	return actual == LocalizeExcelText(expected, locale.English)
}
