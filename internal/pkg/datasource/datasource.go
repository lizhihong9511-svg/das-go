package datasource

import (
	"fmt"
	"sync"

	"git.utapp.cn/das-go/internal/pkg/options"
	"github.com/mitchellh/mapstructure"
	"github.com/spf13/viper"
)

var (
	dataSources map[string]*options.MySQLOptions
	once        sync.Once
	mutex       sync.RWMutex
)

// NamedDataSource 命名的数据源配置
type NamedDataSource struct {
	Name string `mapstructure:"name"`
	options.MySQLOptions
}

// InitDataSource 初始化数据源配置
func InitDataSource() {
	once.Do(func() {
		dataSources = make(map[string]*options.MySQLOptions)

		data := viper.Get("datasource")
		if data == nil {
			fmt.Println("警告: 未配置 datasource")
			return
		}

		switch v := data.(type) {
		case []interface{}:
			initFromArray(v)
		case map[string]interface{}:
			initFromMap(v)
		default:
			fmt.Printf("错误: 不支持的 datasource 类型: %T\n", v)
		}

		fmt.Printf("成功初始化 %d 个数据源\n", len(dataSources))
		for name := range dataSources {
			fmt.Printf("  - 数据源 [%s]\n", name)
		}
	})
}

// initFromArray 从数组初始化
func initFromArray(items []interface{}) {
	for i, item := range items {
		var namedDS NamedDataSource

		if err := decodeMapStructure(item, &namedDS); err != nil {
			fmt.Printf("解析第 %d 个数据源配置失败: %v\n", i+1, err)
			continue
		}

		name := namedDS.Name
		if name == "" {
			name = fmt.Sprintf("datasource-%d", i+1)
		}

		opts := namedDS.MySQLOptions
		dataSources[name] = &opts
	}
}

// initFromMap 从映射初始化
func initFromMap(m map[string]interface{}) {
	var namedDS NamedDataSource

	if err := decodeMapStructure(m, &namedDS); err != nil {
		fmt.Printf("解析数据源配置失败: %v\n", err)
		return
	}

	name := namedDS.Name
	if name == "" {
		name = "default"
	}

	opts := namedDS.MySQLOptions
	dataSources[name] = &opts
}

// decodeMapStructure 使用 mapstructure 解码配置
func decodeMapStructure(input interface{}, output interface{}) error {
	config := &mapstructure.DecoderConfig{
		Metadata:         nil,
		Result:           output,
		WeaklyTypedInput: true,
		TagName:          "mapstructure",
	}

	decoder, err := mapstructure.NewDecoder(config)
	if err != nil {
		return err
	}

	return decoder.Decode(input)
}

// GetDataSource 获取指定名称的数据源配置
func GetDataSource(name string) (*options.MySQLOptions, bool) {
	mutex.RLock()
	defer mutex.RUnlock()

	ds, ok := dataSources[name]
	return ds, ok
}

// GetAllDataSources 获取所有数据源配置
func GetAllDataSources() map[string]*options.MySQLOptions {
	mutex.RLock()
	defer mutex.RUnlock()

	result := make(map[string]*options.MySQLOptions)
	for k, v := range dataSources {
		result[k] = v
	}

	return result
}

// GetDefaultDataSource 获取默认数据源
func GetDefaultDataSource() (*options.MySQLOptions, bool) {
	if ds, ok := GetDataSource("default"); ok {
		return ds, true
	}

	// 如果没有 default，返回第一个
	for _, ds := range dataSources {
		return ds, true
	}

	return nil, false
}
