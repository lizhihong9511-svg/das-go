package t_message_history

const TableNameTMessageHistory = "t_message_history"

const (
	ColId                = "id"
	ColHandleSuccessFlag = "handle_success_flag"
	ColMessage           = "message"
	ColCreateTime        = "create_time"
	ColMessageTime       = "message_time"
	ColFrequentAlarmId   = "frequent_alarm_id"
	ColActionTime        = "action_time"
)

// TMessageHistory mapped from table <t_message_history>
type TMessageHistory struct {
	// 消息的uuid
	// Required: true
	Id string `gorm:"column:id;primaryKey;size:255;type:varchar(255);not null;comment:消息的uuid" json:"id" valid:"id"`
	// 消息处理成功与否
	HandleSuccessFlag bool `gorm:"column:handle_success_flag;comment:消息处理成功与否" json:"handleSuccessFlag" valid:"handleSuccessFlag"`
	// 消息，一般错误入库
	Message string `gorm:"column:message;size:1024;type:varchar(1024);comment:消息，一般错误入库" json:"message" valid:"message"`
	// 记录入库时间
	CreateTime string `gorm:"column:create_time;size:64;type:varchar(64);comment:记录入库时间" json:"createTime" valid:"createTime"`
	// 消息时间
	MessageTime string `gorm:"column:message_time;size:64;type:varchar(64);comment:消息时间" json:"messageTime" valid:"messageTime"`
	// 频繁告警id（可能会清除）
	//FrequentAlarmId string `gorm:"column:frequent_alarm_id;comment:频繁告警id（可能会清除）" json:"frequentAlarmId" valid:"frequentAlarmId"`
	// 属于频繁告警链条里的第几次动作消息
	//ActionTime int `gorm:"column:action_time;comment:属于频繁告警链条里的第几次动作消息" json:"actionTime" valid:"actionTime"`
}

// TableName TMessageHistory's table name
func (*TMessageHistory) TableName() string {
	return TableNameTMessageHistory
}
