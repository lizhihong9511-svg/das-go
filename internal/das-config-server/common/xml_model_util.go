package common

import (
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// XML 节点名称常量
const (
	NodeNameModelIndex               = "modelIndex"
	NodeNameMeasType                 = "measType"
	NodeNameName                     = "name"
	NodeNameDataType                 = "dataType"
	NodeNameSymbol                   = "symbol"
	NodeNameDisplay                  = "display"
	NodeNameFirstTag                 = "firstTag"
	NodeNameSecondTag                = "secondTag"
	NodeNameUnit                     = "unit"
	NodeNameAccuracy                 = "accuracy"
	NodeNameModulus                  = "modulus"
	NodeNameMaxEnginerrunit          = "maxEnginerrunit"
	NodeNameMinEngineerunit          = "minEngineerunit"
	NodeNameAlarmFlag                = "alarmFlag"
	NodeNameDesc                     = "desc"
	NodeNameMrid                     = "mrid"
	NodeNamePointNo                  = "pointNo"
	NodeNameAcqFlag                  = "acqFlag"
	NodeNameSavePeriod               = "savePeriod"
	NodeNameMridName                 = "mridName"
	NodeNameItems                    = "items"
	NodeNameDigital                  = "Digital"
	NodeNameAnalog                   = "Analog"
	NodeNameAccumulate               = "Accumulate"
	NodeNameCalculate                = "Calculate"
	NodeNameStatics                  = "Statics"
	NodeNameControl                  = "Control"
	NodeNameSetting                  = "Setting"
	NodeNameUtmodel                  = "UTMODEL"
	NodeNameLedger                   = "ledger"
	NodeNameStatisticsCfg            = "statisticsCfg"
	NodeNameLogicCalculationTemplate = "logicCalculationTemplate"
)

// XmlModelUtil XML 模型工具类
type XmlModelUtil struct{}

// NewXmlModelUtil 创建新的 XmlModelUtil 实例
func NewXmlModelUtil() *XmlModelUtil {
	return &XmlModelUtil{}
}

// ==================== XML 生成方法 ====================

// TypeToObjectModel 设备小类对象转换为 XML
func (u *XmlModelUtil) TypeToObjectModel(smalltype *XmlTypeDto) (string, error) {
	var builder strings.Builder
	encoder := xml.NewEncoder(&builder)

	if err := encoder.EncodeToken(xml.StartElement{Name: xml.Name{Local: NodeNameUtmodel}}); err != nil {
		return "", fmt.Errorf("encode start element failed: %w", err)
	}

	// 按顺序编码各类型节点
	nodeMappings := []struct {
		name  string
		items []*ModelXML
	}{
		{NodeNameDigital, smalltype.ObjectModelDigital},
		{NodeNameAnalog, smalltype.ObjectModelAnalog},
		{NodeNameCalculate, smalltype.ObjectModelCalculate},
		{NodeNameStatics, smalltype.ObjectModelStatics},
		{NodeNameControl, smalltype.ObjectModelControl},
		{NodeNameSetting, smalltype.ObjectModelSetting},
		{NodeNameAccumulate, smalltype.ObjectModelAccumulate},
	}

	for _, mapping := range nodeMappings {
		if len(mapping.items) > 0 {
			if err := u.encodeObjectList(encoder, mapping.items, mapping.name); err != nil {
				return "", err
			}
		}
	}

	if err := encoder.EncodeToken(xml.EndElement{Name: xml.Name{Local: NodeNameUtmodel}}); err != nil {
		return "", fmt.Errorf("encode end element failed: %w", err)
	}

	if err := encoder.Flush(); err != nil {
		return "", fmt.Errorf("flush encoder failed: %w", err)
	}

	return builder.String(), nil
}

// SmalltypeToLedgerModel 设备小类转化为台账模型 XML
func (u *XmlModelUtil) SmalltypeToLedgerModel(smalltype *XmlTypeDto) (string, error) {
	var builder strings.Builder
	encoder := xml.NewEncoder(&builder)

	if err := encoder.EncodeToken(xml.StartElement{Name: xml.Name{Local: NodeNameUtmodel}}); err != nil {
		return "", fmt.Errorf("encode start element failed: %w", err)
	}

	if len(smalltype.ObjectModelLedger) > 0 {
		if err := u.encodeObjectList(encoder, smalltype.ObjectModelLedger, NodeNameLedger); err != nil {
			return "", err
		}
	}

	if err := encoder.EncodeToken(xml.EndElement{Name: xml.Name{Local: NodeNameUtmodel}}); err != nil {
		return "", fmt.Errorf("encode end element failed: %w", err)
	}

	if err := encoder.Flush(); err != nil {
		return "", fmt.Errorf("flush encoder failed: %w", err)
	}

	return builder.String(), nil
}

// TypeLedgerModel 设备类型转化为台账模型 XML（别名方法）
func (u *XmlModelUtil) TypeLedgerModel(smalltype *XmlTypeDto) (string, error) {
	return u.SmalltypeToLedgerModel(smalltype)
}

// encodeObjectList 编码对象列表为 XML 节点
func (u *XmlModelUtil) encodeObjectList(encoder *xml.Encoder, items []*ModelXML, nodeName string) error {
	start := xml.StartElement{Name: xml.Name{Local: nodeName}}
	if err := encoder.EncodeToken(start); err != nil {
		return fmt.Errorf("encode node start failed: %w", err)
	}

	for _, item := range items {
		elem := u.buildItemElement(item)
		if err := encoder.EncodeToken(elem); err != nil {
			return fmt.Errorf("encode item failed: %w", err)
		}
		if err := encoder.EncodeToken(xml.EndElement{Name: elem.Name}); err != nil {
			return fmt.Errorf("encode item end failed: %w", err)
		}
	}

	if err := encoder.EncodeToken(xml.EndElement{Name: start.Name}); err != nil {
		return fmt.Errorf("encode node end failed: %w", err)
	}

	return nil
}

// buildItemElement 构建单个 item 元素的 XML 开始标签
func (u *XmlModelUtil) buildItemElement(item *ModelXML) xml.StartElement {
	attrs := []xml.Attr{
		{Name: xml.Name{Local: NodeNameModelIndex}, Value: strconv.Itoa(item.ModelIndex)},
	}

	// 按顺序添加属性
	u.addIntAttr(&attrs, NodeNameMeasType, item.MeasType)
	u.addStringAttr(&attrs, NodeNameName, item.Name)
	u.addStringAttr(&attrs, NodeNameDesc, item.Desc)
	u.addStringAttr(&attrs, NodeNameDataType, item.DataType)
	u.addBoolAttr(&attrs, NodeNameDisplay, item.Display)
	u.addStringAttr(&attrs, NodeNameUnit, item.Unit)
	u.addIntAttr(&attrs, NodeNameAccuracy, item.Accuracy)
	u.addFloatAttr(&attrs, NodeNameModulus, item.Modulus)
	u.addBoolAttr(&attrs, NodeNameAcqFlag, item.AcqFlag)
	u.addIntAttr(&attrs, NodeNameSavePeriod, item.SavePeriod)
	u.addIntAttr(&attrs, NodeNamePointNo, item.PointNo)
	u.addFloatAttr(&attrs, NodeNameMaxEnginerrunit, item.MaxEnginerrunit)
	u.addFloatAttr(&attrs, NodeNameMinEngineerunit, item.MinEngineerunit)
	u.addBoolAttr(&attrs, NodeNameAlarmFlag, item.AlarmFlag)
	u.addStringAttr(&attrs, NodeNameSymbol, item.Symbol)
	u.addStringAttr(&attrs, NodeNameFirstTag, item.FirstTag)
	u.addStringAttr(&attrs, NodeNameSecondTag, item.SecondTag)
	u.addStringAttr(&attrs, NodeNameMrid, item.Mrid)
	u.addStringAttr(&attrs, NodeNameMridName, item.MridName)

	// JSON 编码的属性
	u.addJSONAttr(&attrs, NodeNameStatisticsCfg, item.StatisticsCfg)
	u.addJSONAttr(&attrs, NodeNameLogicCalculationTemplate, item.LogicCalculationTemplate)

	return xml.StartElement{Name: xml.Name{Local: NodeNameItems}, Attr: attrs}
}

// ==================== 属性添加辅助方法 ====================

func (u *XmlModelUtil) addStringAttr(attrs *[]xml.Attr, name, value string) {
	if value != "" {
		*attrs = append(*attrs, xml.Attr{Name: xml.Name{Local: name}, Value: value})
	}
}

func (u *XmlModelUtil) addIntAttr(attrs *[]xml.Attr, name string, value *int) {
	if value != nil {
		*attrs = append(*attrs, xml.Attr{Name: xml.Name{Local: name}, Value: strconv.Itoa(*value)})
	}
}

func (u *XmlModelUtil) addBoolAttr(attrs *[]xml.Attr, name string, value *bool) {
	if value != nil {
		*attrs = append(*attrs, xml.Attr{Name: xml.Name{Local: name}, Value: strconv.FormatBool(*value)})
	}
}

func (u *XmlModelUtil) addFloatAttr(attrs *[]xml.Attr, name string, value *float64) {
	if value != nil {
		*attrs = append(*attrs, xml.Attr{Name: xml.Name{Local: name}, Value: fmt.Sprintf("%f", *value)})
	}
}

func (u *XmlModelUtil) addJSONAttr(attrs *[]xml.Attr, name string, value interface{}) {
	if value != nil {
		jsonBytes, err := json.Marshal(value)
		if err == nil {
			hexStr := hex.EncodeToString(jsonBytes)
			*attrs = append(*attrs, xml.Attr{Name: xml.Name{Local: name}, Value: hexStr})
		}
	}
}

// ==================== XML 解析方法 ====================

// ParseXMLToModel XML 转换为 Model
func (u *XmlModelUtil) ParseXMLToModel(xmlStr string, result *XmlTypeDto) error {
	decoder := xml.NewDecoder(strings.NewReader(xmlStr))
	// Legacy seed templates also use the UTF-8 alias "utf8". Their bytes are
	// already UTF-8; accepting this alias preserves the original SQL content.
	decoder.CharsetReader = func(label string, input io.Reader) (io.Reader, error) {
		if strings.EqualFold(label, "utf8") {
			return input, nil
		}
		return nil, fmt.Errorf("unsupported XML encoding: %s", label)
	}

	var currentList []*ModelXML
	var currentNodeName string

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("decode token failed: %w", err)
		}

		switch t := token.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case NodeNameDigital, NodeNameAnalog, NodeNameStatics,
				NodeNameControl, NodeNameSetting, NodeNameCalculate,
				NodeNameAccumulate, NodeNameLedger:
				currentNodeName = t.Name.Local
				currentList = make([]*ModelXML, 0)
			case NodeNameItems:
				model := u.parseItemAttributes(&t)
				currentList = append(currentList, model)
			}

		case xml.EndElement:
			switch t.Name.Local {
			case NodeNameDigital:
				result.ObjectModelDigital = currentList
			case NodeNameAnalog:
				result.ObjectModelAnalog = currentList
			case NodeNameStatics:
				result.ObjectModelStatics = currentList
			case NodeNameControl:
				result.ObjectModelControl = currentList
			case NodeNameSetting:
				result.ObjectModelSetting = currentList
			case NodeNameCalculate:
				result.ObjectModelCalculate = currentList
			case NodeNameAccumulate:
				result.ObjectModelAccumulate = currentList
			case NodeNameLedger:
				result.ObjectModelLedger = currentList
			}
			// 重置当前节点名
			if t.Name.Local == currentNodeName {
				currentNodeName = ""
			}
		}
	}

	return nil
}

// parseItemAttributes 解析 items 元素的属性
func (u *XmlModelUtil) parseItemAttributes(elem *xml.StartElement) *ModelXML {
	dataBean := &ModelXML{}

	for _, attr := range elem.Attr {
		u.parseAttribute(dataBean, attr.Name.Local, attr.Value)
	}

	return dataBean
}

// parseAttribute 解析单个属性
func (u *XmlModelUtil) parseAttribute(bean *ModelXML, name, value string) {
	switch name {
	case NodeNameName:
		bean.Name = value
	case NodeNameDataType:
		bean.DataType = value
	case NodeNameMrid:
		bean.Mrid = value
	case NodeNameMridName:
		bean.MridName = value
	case NodeNameDesc:
		bean.Desc = value
	case NodeNameSymbol:
		bean.Symbol = value
	case NodeNameFirstTag:
		bean.FirstTag = value
	case NodeNameSecondTag:
		bean.SecondTag = value
	case NodeNameUnit:
		bean.Unit = value
	case NodeNamePointNo:
		if v, err := strconv.Atoi(value); err == nil {
			bean.PointNo = &v
		}
	case NodeNameDisplay:
		if v, err := strconv.ParseBool(value); err == nil {
			bean.Display = &v
		}
	case NodeNameAcqFlag:
		if v, err := strconv.ParseBool(value); err == nil {
			bean.AcqFlag = &v
		}
	case NodeNameAlarmFlag:
		if v, err := strconv.ParseBool(value); err == nil {
			bean.AlarmFlag = &v
		}
	case NodeNameSavePeriod:
		if v, err := strconv.Atoi(value); err == nil {
			bean.SavePeriod = &v
		}
	case NodeNameAccuracy:
		if v, err := strconv.Atoi(value); err == nil {
			bean.Accuracy = &v
		}
	case NodeNameMeasType:
		if v, err := strconv.Atoi(value); err == nil {
			bean.MeasType = &v
		}
	case NodeNameModelIndex:
		if v, err := strconv.Atoi(value); err == nil {
			bean.ModelIndex = v
		}
	case NodeNameModulus:
		if v, err := strconv.ParseFloat(value, 64); err == nil {
			bean.Modulus = &v
		}
	case NodeNameMaxEnginerrunit:
		if v, err := strconv.ParseFloat(value, 64); err == nil {
			bean.MaxEnginerrunit = &v
		}
	case NodeNameMinEngineerunit:
		if v, err := strconv.ParseFloat(value, 64); err == nil {
			bean.MinEngineerunit = &v
		}
	case NodeNameStatisticsCfg:
		u.parseJSONAttribute(value, &bean.StatisticsCfg)
	case NodeNameLogicCalculationTemplate:
		u.parseJSONAttribute(value, &bean.LogicCalculationTemplate)
	}
}

// parseJSONAttribute 解析 JSON 编码的属性
func (u *XmlModelUtil) parseJSONAttribute(hexStr string, target interface{}) {
	hexBytes, err := hex.DecodeString(hexStr)
	if err != nil {
		return
	}
	_ = json.Unmarshal(hexBytes, target)
}

// ==================== 过滤方法 ====================

// FilterAcqFlag 筛选出需要生成的采集点
func (u *XmlModelUtil) FilterAcqFlag(dto *BaseEquipmentSmalltypeDto) *BaseEquipmentSmalltypeDto {
	if dto == nil {
		return nil
	}

	result := &BaseEquipmentSmalltypeDto{}

	// 过滤各类型模型
	result.ObjectModelAnalog = u.filterByAcqFlag(dto.ObjectModelAnalog)
	result.ObjectModelDigital = u.filterByAcqFlag(dto.ObjectModelDigital)
	result.ObjectModelAccumulate = u.filterByAcqFlag(dto.ObjectModelAccumulate)
	result.ObjectModelControl = u.filterByAcqFlag(dto.ObjectModelControl)
	result.ObjectModelSetting = u.filterByAcqFlag(dto.ObjectModelSetting)

	return result
}

// filterByAcqFlag 根据 AcqFlag 过滤模型列表
func (u *XmlModelUtil) filterByAcqFlag(models []*ModelXML) []*ModelXML {
	if models == nil {
		return nil
	}

	filtered := make([]*ModelXML, 0, len(models))
	for _, model := range models {
		if model != nil && (model.AcqFlag == nil || *model.AcqFlag) {
			filtered = append(filtered, model)
		}
	}
	return filtered
}
