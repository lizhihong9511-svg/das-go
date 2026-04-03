package service

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/FalkorDB/falkordb-go/v2"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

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
func createMultipartFileByPath(filePath string) (*multipart.FileHeader, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	fileName := filepath.Base(filePath)
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(part, file)
	if err != nil {
		return nil, err
	}
	writer.Close() //切记关闭

	req, _ := http.NewRequest("POST", "", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	_, fh, err := req.FormFile("file")
	if err != nil {
		return nil, err
	}
	return fh, nil
}
func createMultipartFile(prefix, suffix, fileContent string) (*multipart.FileHeader, error) {
	fileName := prefix + suffix
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	part.Write([]byte(fileContent))
	writer.Close() //切记关闭

	req, _ := http.NewRequest("POST", "", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	_, fh, err := req.FormFile("file")
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return fh, nil
}
func decodeBase64AndUnzip(encodedString string) (string, error) {
	// Base64解码
	decodedBytes, err := base64.StdEncoding.DecodeString(encodedString)
	if err != nil {
		return "", err
	}
	// Gzip解压
	reader, err := gzip.NewReader(bytes.NewReader(decodedBytes))
	if err != nil {
		return "", err
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
func encodeBase64AndZip(data []byte) (string, error) {
	var buf bytes.Buffer

	// Gzip压缩
	gzipWriter := gzip.NewWriter(&buf)
	if _, err := gzipWriter.Write(data); err != nil {
		return "", err
	}
	if err := gzipWriter.Close(); err != nil {
		return "", err
	}
	// Base64编码
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
func compressAndEncodeFile(file *multipart.FileHeader) (string, error) {
	// 打开文件
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// 读取文件内容
	data, err := io.ReadAll(src)
	if err != nil {
		return "", err
	}

	return encodeBase64AndZip(data)
}

// convertToGraphNode 将数据库查询结果转换为GraphNode对象
func convertToGraphNode(node interface{}) (*model.GraphNode, error) {
	// 这里需要根据实际的数据库结构实现转换逻辑
	// 假设nodeValue是一个包含节点信息的map
	if nodeValue, ok := node.(*falkordb.Node); ok {
		nodeMap := nodeValue.Properties
		id, _ := nodeMap["id"].(string)
		name, _ := nodeMap["name"].(string)
		typ, _ := nodeMap["type"].(string)
		node := model.NewGraphNode(id, name, typ)
		
		for _, label := range nodeValue.Labels {
			node.AddLabel(label)
		}
		// 设置其他属性
		for key, value := range nodeMap {
			if stringValue, ok := value.(string); ok {
				node.SetProperty(key, stringValue)
			}
		}
		return node, nil
	}
	return nil, errors.New("无法将节点数据转换为GraphNode对象")
}
