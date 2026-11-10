package uiot_yx_consumer

import (
	"context"
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"runtime/debug"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

func HandleMessage(ctx context.Context, srv srv_interface.Service, body []byte) error {
	message := string(body)
	log.Infof("收到黑启动遥信变位数据！数据详情：: %s", message)
	return handleUIOTYXCHG(ctx, srv, message)
}

func HandleUIOTMessage(ctx context.Context, srv srv_interface.Service, body []byte) error {
	message := string(body)
	return handleUIOTYXCHGToWeb(ctx, srv, message)
}

// OperationWrapper 前端运行操作MQTT消息体（与 Java OperationMQTTReqDTO 结构对齐）
type OperationWrapper struct {
	Code      string               `json:"code"`      // 类型代码
	Timestamp int64                `json:"timestamp"` // 时间戳(毫秒)
	Data      OperationWrapperData `json:"data"`      // 操作数据
}

// OperationWrapperData 操作数据体
type OperationWrapperData struct {
	DeviceId string `json:"deviceId"` // 设备ID
	OtherId  string `json:"otherId"`  // 牌ID, 遥测遥信点位ID, 跳接线ID
}

const (
	SwitchChangeYX = 5 // 开关变位遥信类型
	QualityValid   = 1 // 质量码有效
	SignalOff      = 0 // 信号关
	SignalOn       = 1 // 信号开
)

func handleUIOTYXCHGToWeb(ctx context.Context, srv srv_interface.Service, message string) error {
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
				if yxChange == nil {
					continue
				}
				mqttMsg := OperationWrapper{
					Code:      "MANUAL_SET_YX",
					Timestamp: yxChangeWrapper.Time,
					Data: OperationWrapperData{
						DeviceId: yxChange.EquipmentMrid,
						OtherId:  yxChange.Mrid,
					},
				}
				ms, _ := json.Marshal(mqttMsg)
				log.Infof("推送前端遥信变位数据！数据详情：: %s", string(ms))
				if publishJSON := utils.MqttPublishJSON(mqttclient.Cli, "/UIOT/T30/OPERATION", 0, false, mqttMsg); !publishJSON {
					log.Errorf("推送前端遥信变位数据失败！数据详情：: %s", string(ms))
				}
				//mqttclient.SendMessage("/UIOT/HB/T30/OPERATION", ms)
			}
		}
	}
	return nil
}
func handleUIOTYXCHG(ctx context.Context, srv srv_interface.Service, message string) error {
	// 解析消息
	var yxChangeWrapper *api.YxChangeWrapper
	if err := json.Unmarshal([]byte(message), &yxChangeWrapper); err != nil {
		log.Errorf("解析消息失败! 消息=%s, 错误=%v", message, err)
		return nil
	}
	if yxChangeWrapper != nil && len(yxChangeWrapper.Data) != 0 {
		if "YXCHG" == yxChangeWrapper.Code {
			//在进行黑启动判断
			var gridConnectedSwitchs []*tbaseequipment.TBaseEquipment
			//查询所有FTU，是否为聚合体来判断是否是并网开关
			err := srv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_type = ?", 10007).Where("aggregate = ?", 1).Find(&gridConnectedSwitchs).Error
			if err != nil {
				log.Errorf("查询并网开关失败: %v", err)
				return err
			}
			if gridConnectedSwitchs == nil || len(gridConnectedSwitchs) == 0 {
				log.Errorf("没有找到并网开关,无法进行储能黑启动！")
				return nil
			}
			haveGridConnectedSwitch := make(map[string]tbaseequipment.TBaseEquipment)
			var blackStartOffGridSwitch []string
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
						log.Errorf("遥信变位数据点Mrid对应的设备不是并网开关, %s", message)
						continue
					} else {
						blackStartOffGridSwitch = append(blackStartOffGridSwitch, equipmentMrid)
					}
				}
			}
			if len(blackStartOffGridSwitch) != 0 {
				log.Infof("存在并网开关变位数据: %v，开始进行黑启动离网流程判断", blackStartOffGridSwitch)
				// 黑启动服务初始化失败时跳过本次触发，避免后续离网流程 nil 解引用；
				// 流程本身有运行期异常保护，这里仅记录日志并放弃本次触发。
				bs, bsErr := srv.BlackStartService()
				if bsErr != nil || bs == nil {
					log.Errorf("获取黑启动服务实例失败，本次离网流程跳过: %v", bsErr)
				} else {
					// 关键修复：
					//   - 不能沿用外层 ctx：调用方传入的 ctx 寿命可能远短于黑启动流程
					//   （日志中"context canceled [0.000ms]"即 ctx 触发取消时 DB 查询被 GORM 直接回绝）。
					//   - 每个 equipmentMrid 启一个独立 goroutine，避免前一个 mrid 阻塞 10 分钟
					//     影响同批后续 mrid 的处理。
					//   - 使用 context.Background() + 30min 超时，独立于 NATS handler ctx。
					//
					// 设计上：把"启动 N 个 mrid 并 wait 全部完成"包装进一个独立的 goroutine，
					// 这样 NATS handler 可以立刻返回不阻塞，但又能确保 ctx 在所有黑启动流程
					// 跑完之后才被 cancel。
					go func() {
						bgCtx, bgCancel := context.WithTimeout(context.Background(), 30*time.Minute)
						defer bgCancel()
						var wg sync.WaitGroup
						wg.Add(len(blackStartOffGridSwitch))
						for _, equipmentMrid := range blackStartOffGridSwitch {
							go func(mrid string) {
								defer wg.Done()
								// panic 兜底：单点 panic 不能拖垮进程，也不能再通过 wg 传播。
								defer func() {
									if r := recover(); r != nil {
										log.Errorf("黑启动离网流程 panic: equipmentMrid=%s, panic=%v, stack=%s",
											mrid, r, debug.Stack())
									}
								}()
								bs.OfflineProcess(bgCtx, mrid)
							}(equipmentMrid)
						}
						wg.Wait() // 这里等所有离线流程跑完，确保 ctx 寿命期间启动的流程能完成。
					}()
				}
			}
		}
	}
	return nil
}
