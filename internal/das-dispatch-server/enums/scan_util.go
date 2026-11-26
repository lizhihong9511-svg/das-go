package enums

// scanString 把数据库驱动返回的值统一转成字符串。
// 必要性：sqlite 驱动对 TEXT 列返回 string，而 MySQL/DM 等驱动返回 []byte，
// 只判断 string 会导致 "无法扫描 xxxEnum: [69 88 ...]" 的扫描错误。
func scanString(value interface{}) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case []byte:
		return string(v), true
	default:
		return "", false
	}
}
