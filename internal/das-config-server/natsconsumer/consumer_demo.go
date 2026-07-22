package natsconsumer

import (
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
)

func handleBasicAlarm(msg *nats.Msg) {
	log.Infof("[基础告警] 收到消息 - Subject: %s, 内容: %s", msg.Subject, string(msg.Data))
}

func handleFrequentAlarm(msg *nats.Msg) {
	log.Infof("[频繁告警] 收到消息 - Subject: %s, 内容: %s", msg.Subject, string(msg.Data))
}

type OperationWrapper struct {
	Code      string `json:"code"`      // 类型代码
	Timestamp int64  `json:"timestamp"` // 时间戳
	DeviceId  string `json:"deviceId"`  // 设备ID
	OtherId   string `json:"otherId"`   // 牌ID, 遥测遥信点位ID, 跳接线ID
	Operator  string `json:"operator"`  // 操作人
	Value     int    `json:"value"`     // 操作后的值
}

func handleBlackStartOffGrid(msg *nats.Msg) {
	var srv = service.NewService()
	var context = gin.Context{}
	log.Infof("[黑启动遥信变位] 收到消息 - Subject: %s, 内容: %s", msg.Subject, string(msg.Data))
	// 解析消息
	var yxChangeWrapper *api.YxChangeWrapper
	if err := json.Unmarshal(msg.Data, &yxChangeWrapper); err != nil {
		log.Errorf("解析消息失败! 消息=%s, 错误=%v", msg.Data, err)
		return
	}
	if yxChangeWrapper != nil && len(yxChangeWrapper.Data) != 0 {
		if "YXCHG" == yxChangeWrapper.Code {
			var gridConnectedSwitchs []*tbaseequipment.TBaseEquipment
			//查询所有FTU，是否为聚合体来判断是否是并网开关
			srv.Store().GetGORMDB().Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_type = ?", 20004).Where("aggregate = ?", 1).Find(&gridConnectedSwitchs)
			if gridConnectedSwitchs == nil || len(gridConnectedSwitchs) == 0 {
				log.Errorf("没有找到并网FTU开关,无法进行储能黑启动！")
				return
			}
			haveGridConnectedSwitch := make(map[string]tbaseequipment.TBaseEquipment)
			var blackStartOffGridSwitch []string
			for _, gridConnectedSwitch := range gridConnectedSwitchs {
				haveGridConnectedSwitch[gridConnectedSwitch.Mrid] = *gridConnectedSwitch
			}
			for _, yxChange := range yxChangeWrapper.Data {
				//5是开关变位的遥信类型
				//判断质量码是否有效
				if yxChange == nil || yxChange.Type != 5 || yxChange.Quality != 1 || yxChange.Value != 0 {
					continue
				}
				pointMrid := yxChange.Mrid
				if pointMrid == "" {
					log.Errorf("遥信变位数据点Mrid为空, %s", msg.Data)
					continue
				}
				equipmentMrid := yxChange.EquipmentMrid
				if _, ok := haveGridConnectedSwitch[equipmentMrid]; !ok {
					log.Errorf("遥信变位数据点Mrid对应的设备不是并网FTU开关, %s", msg.Data)
					continue
				} else {
					blackStartOffGridSwitch = append(blackStartOffGridSwitch, equipmentMrid)
				}
			}
			if len(blackStartOffGridSwitch) != 0 {
				log.Infof("存在并网FTU开关变位数据: %v，开始进行黑启动离网流程判断", blackStartOffGridSwitch)
				// 进行黑启动离网流程判断
				srv.BlackStartService().OfflineProcess(&context, blackStartOffGridSwitch)
			}
		}
	}
}

func handleUIOTYXCHG(msg *nats.Msg) {
	log.Infof("[推送前端遥信变位主题] 收到消息 - Subject: %s, 内容: %s", msg.Subject, string(msg.Data))
	// 解析消息
	var yxChangeWrapper *api.YxChangeWrapper
	if err := json.Unmarshal(msg.Data, &yxChangeWrapper); err != nil {
		log.Errorf("解析消息失败! 消息=%s, 错误=%v", msg.Data, err)
		return
	}
	if yxChangeWrapper != nil && len(yxChangeWrapper.Data) != 0 {
		if "YXCHG" == yxChangeWrapper.Code {
			for _, yxChange := range yxChangeWrapper.Data {
				mqttMsg := OperationWrapper{
					Code:      "MANUAL_SET_YX",
					Timestamp: yxChangeWrapper.Time,
					DeviceId:  yxChange.EquipmentMrid,
					OtherId:   yxChange.Mrid,
					Operator:  "云辅控实时库同步置位",
					Value:     yxChange.Value,
				}
				ms, _ := json.Marshal(mqttMsg)
				mqttclient.SendMessage("/UIOT/HB/T30/OPERATION", ms)
			}
		}
	}
}
