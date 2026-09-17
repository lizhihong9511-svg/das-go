package service

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/FalkorDB/falkordb-go/v2"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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
	return createMultipartFileByPathCtx(context.Background(), filePath)
}

// createMultipartFileByPathCtx S2.2 整改：ctx 入参，调用方透传以支持取消/超时/链路 ID
func createMultipartFileByPathCtx(ctx context.Context, filePath string) (*multipart.FileHeader, error) {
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

	req, _ := http.NewRequestWithContext(ctx, "POST", "", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	_, fh, err := req.FormFile("file")
	if err != nil {
		return nil, err
	}
	return fh, nil
}
func createMultipartFile(prefix, suffix, fileContent string) (*multipart.FileHeader, error) {
	return createMultipartFileCtx(context.Background(), prefix, suffix, fileContent)
}

// createMultipartFileCtx S2.2 整改：ctx 入参，调用方透传以支持取消/超时/链路 ID
func createMultipartFileCtx(ctx context.Context, prefix, suffix, fileContent string) (*multipart.FileHeader, error) {
	fileName := prefix + suffix
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	part.Write([]byte(fileContent))
	writer.Close() //切记关闭

	req, _ := http.NewRequestWithContext(ctx, "POST", "", body)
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
	return nil, errors.WithCode(code.ErrDecodingJSON, "无法将节点数据转换为GraphNode对象")
}

// FileSecurityValidator 文件安全校验工具
type FileSecurityValidator struct{}

// IsFileSafe 检查文件是否包含恶意代码
// fileBytes: 文件字节数据
// fileName: 文件名(可选，用于特定类型检查)
// 返回: true表示文件安全，false表示包含恶意代码
func (v *FileSecurityValidator) IsFileSafe(fileBytes []byte, fileName string) bool {
	if len(fileBytes) == 0 {
		return false
	}

	content := string(fileBytes)

	// 检查常见的恶意PHP代码模式
	if v.containsMaliciousPhpCode(content) {
		return false
	}

	// 检查其他常见webshell特征
	if v.containsWebShellSignatures(content) {
		return false
	}

	// 检查文件头是否被篡改(针对特定文件类型)
	if !v.isFileHeaderValid(fileBytes, fileName) {
		return false
	}

	return true
}

// containsMaliciousPhpCode 检查是否包含恶意PHP代码
func (v *FileSecurityValidator) containsMaliciousPhpCode(content string) bool {
	lowerContent := strings.ToLower(content)

	// 常见的恶意代码模式
	maliciousPatterns := []string{
		"eval($_post",
		"eval($_get",
		"eval($_request",
		"assert($_post",
		"assert($_get",
		"assert($_request",
		"system($_post",
		"system($_get",
		"system($_request",
		"exec($_post",
		"exec($_get",
		"exec($_request",
		"shell_exec($_post",
		"shell_exec($_get",
		"shell_exec($_request",
		"passthru($_post",
		"passthru($_get",
		"passthru($_request",
		"base64_decode(",
		"gzinflate(",
		"str_rot13(",
		"<?php @eval(",
		"<?php eval(",
		"<?php evall(",
		"assert(base64_decode",
		"eval(base64_decode",
		"create_function(",
	}

	for _, pattern := range maliciousPatterns {
		if strings.Contains(lowerContent, pattern) {
			return true
		}
	}

	return false
}

// ... existing code ...

// ... existing code ...

// containsWebShellSignatures 检查是否包含WebShell特征
func (v *FileSecurityValidator) containsWebShellSignatures(content string) bool {
	lowerContent := strings.ToLower(content)

	// WebShell常见函数和关键字
	webShellKeywords := []string{
		"eval", "evall", "assert", "system", "exec", "shell_exec", "passthru",
		"proc_open", "popen", "curl_exec", "curl_multi_exec",
		"parse_ini_file", "show_source", "highlight_file",
		"file_get_contents", "file_put_contents", "fwrite",
	}

	// 检查是否存在可疑组合: <?php + 危险函数
	if strings.Contains(lowerContent, "<?php") || strings.Contains(lowerContent, "<?") {
		for _, keyword := range webShellKeywords {
			if strings.Contains(lowerContent, keyword) {
				// 检查危险函数是否在PHP标记内
				keywordPos := strings.Index(lowerContent, keyword)

				// 边界检查：确保keywordPos有效
				if keywordPos <= 0 {
					continue
				}

				// 检查关键词前的内容
				beforeKeyword := lowerContent[:keywordPos]

				phpTagPos1 := strings.LastIndex(beforeKeyword, "<?php")
				phpTagPos2 := strings.LastIndex(beforeKeyword, "<?")

				phpTagPos := phpTagPos1
				if phpTagPos2 > phpTagPos1 {
					phpTagPos = phpTagPos2
				}

				if phpTagPos >= 0 {
					// 验证找到的<?不是XML声明(<?xml)
					tagStart := phpTagPos
					if tagStart+2 < len(lowerContent) {
						afterTag := strings.TrimSpace(lowerContent[tagStart+2:])
						// 如果是<?xml开头，则跳过（这是合法的XML声明）
						if strings.HasPrefix(afterTag, "xml") || strings.HasPrefix(afterTag, "xml ") {
							continue
						}
					}

					// 确认是PHP标记而非XML声明
					return true
				}
			}
		}
	}

	return false
}

// ... existing code ...

// ... existing code ...

// isFileHeaderValid 验证文件头部是否合法(基础验证)
func (v *FileSecurityValidator) isFileHeaderValid(fileBytes []byte, fileName string) bool {
	if fileName == "" || len(fileBytes) < 10 {
		return true // 无法验证的文件默认通过
	}

	lowerFileName := strings.ToLower(fileName)

	// 检查PHP文件头部
	if strings.HasSuffix(lowerFileName, ".php") ||
		strings.HasSuffix(lowerFileName, ".php3") ||
		strings.HasSuffix(lowerFileName, ".php4") ||
		strings.HasSuffix(lowerFileName, ".php5") {

		headerLen := 5
		if len(fileBytes) < headerLen {
			headerLen = len(fileBytes)
		}
		header := strings.TrimSpace(string(fileBytes[:headerLen]))

		// PHP文件不应该以纯文本开头（除非是纯PHP代码）
		if strings.HasPrefix(header, "<") || strings.HasPrefix(header, "<?") {
			return true
		}
		// 如果不是PHP标记开头，则可能是被篡改
		return false
	}

	return true
}

// ValidateXMLFileContent 校验XML文件内容安全性和格式
// 适用于: .xml (CIM模型) 和 .usf (USF文件)
func (v *FileSecurityValidator) ValidateXMLFileContent(content []byte, fileName string) error {
	// 移除 UTF-8 BOM (如果存在)
	content = removeBOM(content)
	// 1. 安全检查
	if !v.IsFileSafe(content, fileName) {
		return errors.WithCode(code.ErrBusinessCode, "文件安全检查未通过: %s,文件可能包含恶意代码", fileName)
	}

	// 2. 格式检查: XML文件应以 <?xml 或 < 开头
	textContent := strings.TrimSpace(string(content))
	if !strings.HasPrefix(textContent, "<?xml") && !strings.HasPrefix(textContent, "<") {
		return errors.WithCode(code.ErrBusinessCode, "XML文件格式错误: %s,文件应以 <?xml 或 < 开头", fileName)
	}

	return nil
}

// removeBOM 移除UTF-8 BOM标记
// UTF-8 BOM: EF BB BF (3字节)
func removeBOM(content []byte) []byte {
	if len(content) >= 3 && content[0] == 0xEF && content[1] == 0xBB && content[2] == 0xBF {
		return content[3:]
	}
	return content
}

// ValidateSVGFileContent 校验SVG文件内容安全性和格式
// 适用于: .svg (SVG图形文件)
func (v *FileSecurityValidator) ValidateSVGFileContent(content []byte, fileName string) error {
	// 1. 安全检查
	if !v.IsFileSafe(content, fileName) {
		return errors.WithCode(code.ErrBusinessCode, "文件安全检查未通过: %s,文件可能包含恶意代码", fileName)
	}

	// 2. 格式检查: SVG文件应包含 <svg 标签
	textContent := strings.TrimSpace(string(content))
	if !strings.Contains(textContent, "<svg") {
		return errors.WithCode(code.ErrBusinessCode, "SVG文件格式错误: %s,文件应包含 <svg> 标签", fileName)
	}

	return nil
}
