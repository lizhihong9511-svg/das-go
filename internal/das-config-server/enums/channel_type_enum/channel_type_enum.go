package channel_type_enum

// ChannelTypeEnum 通道类型枚举
type ChannelTypeEnum struct {
	Description string
}

// 预定义的通道类型枚举值
var (
	FILE_CHANNEL = ChannelTypeEnum{Description: "文件通道"}
	TCP_CHANNEL  = ChannelTypeEnum{Description: "TCP通道"}
	Unknown      = ChannelTypeEnum{Description: "未知通道"}
)

// GetByTransferType 根据传输类型字符串获取通道类型枚举
func GetByTransferType(transferType string) *ChannelTypeEnum {
	if transferType == "" {
		return &Unknown
	}
	if transferType == "TcpChannel" {
		return &TCP_CHANNEL
	} else if transferType == "FileChannel" {
		return &FILE_CHANNEL
	}
	return &Unknown
}
