package service

// FileNameDelimiter 文件名分隔符
const FileNameDelimiter = "###"

var IgnoreRelations = map[string]struct{}{
	"PSRID":    {},
	"Terminal": {},
}

var IgnoreProperties = map[string]struct{}{
	"phases":         {},
	"EnergyType":     {},
	"connectionKind": {},
	"remoteUnitType": {},
}

// CimTypeLabels CIM 类型标签映射，key 为第一个 : 前面的字段，value 为完整字符串
var CimTypeLabels = map[string]string{
	"ProductAssetModel":          "ProductAssetModel:IdentifiedObject",
	"UsagePoint":                 "UsagePoint:IdentifiedObject",
	"PhotoVoltaicStation":        "PhotoVoltaicStation:EnergySource:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Contingency":                "Contingency:IdentifiedObject",
	"ProtectedSwitch":            "ProtectedSwitch:Switch:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"StorageDevice":              "StorageDevice:EnergySource:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Manufacturer":               "Manufacturer:IdentifiedObject",
	"Asset":                      "Asset:IdentifiedObject",
	"EnergySource":               "EnergySource:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"ContingencyEquipment":       "ContingencyEquipment:IdentifiedObject",
	"ChargingGun":                "ChargingGun:EnergyConsumer:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"CurrentFlow":                "CurrentFlow",
	"BusbarSection":              "BusbarSection:Connector:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Fuse":                       "Fuse:Switch:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"ChargingPile":               "ChargingPile:EnergyConsumer:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Substation":                 "Substation:EquipmentContainer:ConnectivityNodeContainer:PowerSystemResource:IdentifiedObject",
	"StorageStation":             "StorageStation:EnergySource:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"EnergyType":                 "EnergyType",
	"PowerTransformer":           "PowerTransformer:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"ConnectivityNodeContainer":  "ConnectivityNodeContainer:PowerSystemResource:IdentifiedObject",
	"Line":                       "Line:EquipmentContainer:ConnectivityNodeContainer:PowerSystemResource:IdentifiedObject",
	"SurgeArrester":              "SurgeArrester:Equipment:PowerSystemResource:IdentifiedObject",
	"Resistance":                 "Resistance",
	"Switch":                     "Switch:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Analog":                     "Analog:Measurement:PowerSystemResource:IdentifiedObject",
	"Conductor":                  "Conductor:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Discrete":                   "Discrete:Measurement:PowerSystemResource:IdentifiedObject",
	"ConnectivityNode":           "ConnectivityNode:IdentifiedObject",
	"Conductance":                "Conductance",
	"ContingencyElement":         "ContingencyElement:IdentifiedObject",
	"NormalEnergizingSubstation": "NormalEnergizingSubstation",
	"EnergyConnection":           "EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"PowerSystemResource":        "PowerSystemResource:IdentifiedObject",
	"IdentifiedObject":           "IdentifiedObject",
	"SubGeographicalRegion":      "SubGeographicalRegion:IdentifiedObject",
	"Measurement":                "Measurement:PowerSystemResource:IdentifiedObject",
	"TransformerEnd":             "TransformerEnd:IdentifiedObject",
	"Connector":                  "Connector:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"LoadBreakSwitch":            "LoadBreakSwitch:ProtectedSwitch:Switch:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"TempJump":                   "TempJump:Conductor:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"PSRType":                    "PSRType",
	"BiomassPowerDevice":         "BiomassPowerDevice:EnergySource:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"AssetInfo":                  "AssetInfo:IdentifiedObject",
	"Courts":                     "Courts:EnergyConsumer:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"NormalEnergizingFeeder":     "NormalEnergizingFeeder:IdentifiedObject",
	"PhotoVoltaicStationTotal":   "PhotoVoltaicStationTotal:EnergySource:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Assets":                     "Assets",
	"GroundDisconnector":         "GroundDisconnector:Switch:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"EnergyConsumer":             "EnergyConsumer:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"GeographicalRegion":         "GeographicalRegion:IdentifiedObject",
	"Voltage":                    "Voltage",
	"Junction":                   "Junction:Connector:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Feeder":                     "Feeder:EquipmentContainer:ConnectivityNodeContainer:PowerSystemResource:IdentifiedObject",
	"PowerTransformerEnd":        "PowerTransformerEnd:TransformerEnd:IdentifiedObject",
	"AssetDeployment":            "AssetDeployment:IdentifiedObject",
	"ConventionalLoad":           "ConventionalLoad:EnergyConsumer:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"BaseVoltage":                "BaseVoltage:IdentifiedObject",
	"ApparentPower":              "ApparentPower",
	"VoltageLevel":               "VoltageLevel:EquipmentContainer:ConnectivityNodeContainer:PowerSystemResource:IdentifiedObject",
	"RemoteUnit":                 "RemoteUnit:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Disconnector":               "Disconnector:Switch:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Breaker":                    "Breaker:ProtectedSwitch:Switch:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Terminal":                   "Terminal:IdentifiedObject",
	"EquipmentContainer":         "EquipmentContainer:ConnectivityNodeContainer:PowerSystemResource:IdentifiedObject",
	"BioenergyStation":           "BioenergyStation:EnergySource:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"TopologicalNode":            "TopologicalNode:IdentifiedObject",
	"ChargingStation":            "ChargingStation:EnergyConsumer:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Topologicallsland":          "Topologicallsland:IdentifiedObject",
	"ConductingEquipment":        "ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Equipment":                  "Equipment:PowerSystemResource:IdentifiedObject",
	"WindPowerDevice":            "WindPowerDevice:EnergySource:EnergyConnection:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
	"Length":                     "Length",
	"Seconds":                    "Seconds",
	"Bay":                        "Bay:IdentifiedObject",
	"ACLineSegment":              "ACLineSegment:Conductor:ConductingEquipment:Equipment:PowerSystemResource:IdentifiedObject",
}

// getMultiLabel 获取多标签
// 如果 CimTypeLabels 中存在该类型，则返回对应的完整标签；否则返回原始类型名
func getMultiLabel(simpleName string) string {
	if label, ok := CimTypeLabels[simpleName]; ok {
		return label
	}
	return simpleName
}
