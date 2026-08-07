package uiot_yx_consumer

import (
	"context"
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

func HandleMessage(ctx context.Context, srv srv_interface.Service, body []byte) error {
	message := string(body)
	log.Infof("收到遥信变位数据！数据详情：: %s", message)
	return handleUIOTYXCHG(ctx, srv, message)
}

type OperationWrapper struct {
	Code      string `json:"code"`      // 类型代码
	Timestamp int64  `json:"timestamp"` // 时间戳
	DeviceId  string `json:"deviceId"`  // 设备ID
	OtherId   string `json:"otherId"`   // 牌ID, 遥测遥信点位ID, 跳接线ID
	Operator  string `json:"operator"`  // 操作人
	Value     int    `json:"value"`     // 操作后的值
}

const (
	SwitchChangeYX = 5 // 开关变位遥信类型
	QualityValid   = 1 // 质量码有效
	SignalOn       = 1 // 信号开
	SignalOff      = 0 // 信号关
	SwitchGridYX   = 6 // 开关并网遥信类型
)

func handleUIOTYXCHG(ctx context.Context, srv srv_interface.Service, message string) error {
	// 解析消息
	var yxChangeWrapper *api.YxChangeWrapper
	if err := json.Unmarshal([]byte(message), &yxChangeWrapper); err != nil {
		log.Errorf("解析消息失败! 消息=%s, 错误=%v", message, err)
		return nil
	}
	if yxChangeWrapper != nil && len(yxChangeWrapper.Data) != 0 {
		if "YXCHG" == yxChangeWrapper.Code {
			//先发给前端遥信变位消息在进行黑启动判断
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
			//在进行黑启动判断
			var gridConnectedSwitchs []*tbaseequipment.TBaseEquipment
			//查询所有FTU，是否为聚合体来判断是否是并网开关
			srv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_type = ?", 20004).Where("aggregate = ?", 1).Find(&gridConnectedSwitchs)
			if gridConnectedSwitchs == nil || len(gridConnectedSwitchs) == 0 {
				log.Errorf("没有找到并网FTU开关,无法进行储能黑启动！")
				return nil
			}
			haveGridConnectedSwitch := make(map[string]tbaseequipment.TBaseEquipment)
			var blackStartOffGridSwitch []string
			var blackStartOnGridSwitch []string
			for _, gridConnectedSwitch := range gridConnectedSwitchs {
				haveGridConnectedSwitch[gridConnectedSwitch.Mrid] = *gridConnectedSwitch
			}
			for _, yxChange := range yxChangeWrapper.Data {
				//SwitchChangeYX是开关变位的遥信类型
				//判断质量码是否有效QualityValid
				//判断是否是开关分信号SignalOff，如果是开关分信号则进行黑启动判断
				if yxChange != nil && yxChange.Type == SwitchChangeYX && yxChange.Quality == QualityValid && yxChange.Value == SignalOff {
					pointMrid := yxChange.Mrid
					if pointMrid == "" {
						log.Errorf("遥信变位数据点Mrid为空, %s", message)
						continue
					}
					equipmentMrid := yxChange.EquipmentMrid
					if _, ok := haveGridConnectedSwitch[equipmentMrid]; !ok {
						log.Errorf("遥信变位数据点Mrid对应的设备不是并网FTU开关, %s", message)
						continue
					} else {
						blackStartOffGridSwitch = append(blackStartOffGridSwitch, equipmentMrid)
					}
				} else if yxChange != nil && yxChange.Type == SwitchGridYX && yxChange.Quality == QualityValid && yxChange.Value == SignalOn {
					//6是开关变位的遥信类型
					//判断质量码是否有效QualityValid
					//判断是否是开关构网信号出现，如果是则进行黑启动并网判断
					pointMrid := yxChange.Mrid
					if pointMrid == "" {
						log.Errorf("遥信变位数据点Mrid为空, %s", message)
						continue
					}
					equipmentMrid := yxChange.EquipmentMrid
					if _, ok := haveGridConnectedSwitch[equipmentMrid]; !ok {
						log.Errorf("遥信变位数据点Mrid对应的设备不是并网FTU开关, %s", message)
						continue
					} else {
						blackStartOnGridSwitch = append(blackStartOnGridSwitch, equipmentMrid)
					}
				}
			}
			if len(blackStartOffGridSwitch) != 0 {
				log.Infof("存在并网FTU开关变位数据: %v，开始进行黑启动离网流程判断", blackStartOffGridSwitch)
				go func() {
					for _, equipmentMrid := range blackStartOffGridSwitch {
						// 进行黑启动离网流程判断
						srv.BlackStartService().OfflineProcess(&gin.Context{}, equipmentMrid)
					}
				}()
			}
			if len(blackStartOnGridSwitch) != 0 {
				log.Infof("存在并网FTU开关变位数据: %v，开始进行黑启动并网流程判断", blackStartOnGridSwitch)
				go func() {
					for _, equipmentMrid := range blackStartOnGridSwitch {
						// 进行黑启动并网流程判断
						srv.BlackStartService().OnlineProcess(&gin.Context{}, equipmentMrid)
					}
				}()
			}
		}
	}
	return nil
}
