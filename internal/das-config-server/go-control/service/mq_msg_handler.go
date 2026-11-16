package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	myMqtt "git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	util2 "git.utapp.cn/das-go/internal/das-config-server/go-control/util"
)

// MQMsgHandler 针对从网关代理服务转发的消息（流程为：客户端界面-》网关代理-》控制服务）的处理器
type MQMsgHandler struct {
	MQProducer     *myMqtt.Client
	RedisUtil      *redis.Client
	YKPointLocker  *YKPointLocker
	TaskManager    *YKTaskListManager
	TaskSubmitter  *TaskSubmitter
	UserRpcService UserRpcService
}

// permissionURLForReq 根据消息标签与请求码映射对应的权限 URL(#5)。
// 此前 CheckUserPermission 被误传消息自报的 operator 作 apiUrl,权限校验退化为
// "operator 是否系统前缀",可被自报冒充绕过;权限常量也因此沦为死代码。
// 现按消息类型映射真实权限 URL,接入真实用户RPC后即可直接生效。
func permissionURLForReq(mqTagType, code string) string {
	switch mqTagType {
	case conf.MQTagTypeSetpoint:
		return conf.PermissionYfkControlSetpoint
	case conf.MQTagTypeManset:
		return conf.PermissionYfkControlManset
	case conf.MQTagTypeHangtag:
		return conf.PermissionYfkControlHangtag
	case conf.MQTagTypeControl:
		if code == conf.YkCodeYtReq {
			return conf.PermissionYfkControlYt
		}
		return conf.PermissionYfkControlYk
	default:
		return conf.PermissionYfkControlYk
	}
}

// clampOutTime 将请求自带的 OutTime 钳制到合法区间 [TimeoutRangeMin, TimeoutRangeMax](#6)。
// OutTime 会成为遥控点锁的 TTL:用户可控且无上界时,一条消息即可把遥控点锁死任意长时间(DoS);
// 过短则锁形同虚设。<=0 视为未指定,保持原值走默认超时逻辑。
func clampOutTime(outTime int, mrid string) int {
	if outTime <= 0 {
		return outTime
	}
	if outTime < conf.TimeoutRangeMin || outTime > conf.TimeoutRangeMax {
		log.Printf("[安全钳制] 请求 OutTime=%d 超出合法区间 [%d,%d],已钳制。mrid=%s",
			outTime, conf.TimeoutRangeMin, conf.TimeoutRangeMax, mrid)
		if outTime < conf.TimeoutRangeMin {
			return conf.TimeoutRangeMin
		}
		return conf.TimeoutRangeMax
	}
	return outTime
}

// NewMQMsgHandler 创建新的消息处理器
func NewMQMsgHandler(
	mqProducer *myMqtt.Client,
	redisUtil *redis.Client,
	ykPointLocker *YKPointLocker,
	taskManager *YKTaskListManager,
	taskSubmitter *TaskSubmitter,
	userRpcService UserRpcService,
) *MQMsgHandler {
	return &MQMsgHandler{
		MQProducer:     mqProducer,
		RedisUtil:      redisUtil,
		YKPointLocker:  ykPointLocker,
		TaskManager:    taskManager,
		TaskSubmitter:  taskSubmitter,
		UserRpcService: userRpcService,
	}
}

// HandleMsg 处理消息
func (h *MQMsgHandler) HandleMsg(mqTagType string, msg string) {
	log.Printf("handle msg, mqTagType:%s", mqTagType)

	// 解析从网关代理服务接收到的MQ信息体,转换成遥控请求对象
	var reqInfo model.ReqInfoInterface
	var err error

	switch mqTagType {
	case conf.MQTagTypeControl:
		var ctrlReqInfo model.CtrlReqInfo
		err = json.Unmarshal([]byte(msg), &ctrlReqInfo)
		reqInfo = &ctrlReqInfo
	case conf.MQTagTypePwcall:
		var pwCallReqInfo model.PWCallReqInfo
		err = json.Unmarshal([]byte(msg), &pwCallReqInfo)
		reqInfo = &pwCallReqInfo
	case conf.MQTagTypePwparam:
		var pwParamReqInfo model.PWParamReqInfo
		err = json.Unmarshal([]byte(msg), &pwParamReqInfo)
		reqInfo = &pwParamReqInfo
	case conf.MQTagTypeSetpoint:
		var setpointReqInfo model.SetpointReqInfo
		err = json.Unmarshal([]byte(msg), &setpointReqInfo)
		reqInfo = &setpointReqInfo
	default:
		log.Printf("未知 mqTagType值：'%s'", mqTagType)
		h.sendToGWProxy(nil, model.YKRspResultFailed, "未知 mqTagType值")
		return
	}

	if err != nil {
		log.Printf("解析消息失败! mqTagType=%s, 错误=%v", mqTagType, err)
		h.sendToGWProxy(nil, model.YKRspResultFailed, fmt.Sprintf("解析请求消息失败: 出现异常->%s", err.Error()))
		return
	}

	if reqInfo == nil {
		log.Printf("解析请求消息失败: 转成的请求对象为空！ mqTagType=%s", mqTagType)
		h.sendToGWProxy(nil, model.YKRspResultFailed, "解析请求消息失败: 转成的请求对象为空！")
		return
	}

	// 指令载荷摘要必须在任何"归一化/补全"之前算出来:
	// 后面 convertRequestInfoToTaskList 会按 type 把 dec/int/float/str 归一成 Value、
	// 从 Redis 补 Name 等。虽然它当前只操作副本,但把摘要钉在解析后的原始载荷上,
	// 可以从根本上杜绝"因后续改写导致收发两侧摘要不一致 → 合法消息被误拒"。
	// 篡改检测同样成立:摘要对应的是 MQ 上真实收到的载荷。
	dataDigest := requestDataDigest(mqTagType, reqInfo)

	// 检查收到的请求是否已经超过最大有效时间
	if h.isRequestExpired(reqInfo) {
		log.Printf("请求消息已过期(超过 %d 秒)！过滤掉！ operator=%s, uuid=%s, code=%s", conf.MaxTaskExpireTime, reqInfo.GetOperator(), reqInfo.GetUUID(), reqInfo.GetCode())
		h.sendToGWProxy(reqInfo, model.YKRspResultFailed, fmt.Sprintf("请求消息已过期(超过%d秒),已忽略！", conf.MaxTaskExpireTime))
		return
	}

	// 校验请求参数是否有效
	resultReason := h.checkRequestParams(reqInfo)
	if resultReason.YKResult != model.YKRspResultSuccess {
		log.Printf("校验请求参数,结果：失败! 原因: %s, mqTagType=%s", resultReason.Reason, mqTagType)
		h.sendToGWProxy(reqInfo, model.YKRspResultFailed, resultReason.Reason)
		return
	}

	// 将遥控请求对象转换成任务列表
	taskList := make([]YKTask, 0)
	resultReason = h.convertRequestInfoToTaskList(mqTagType, reqInfo, &taskList)
	if resultReason.YKResult != model.YKRspResultSuccess {
		log.Printf("将请求转换成任务列表失败! 原因:%s, mqTagType=%s", resultReason.Reason, mqTagType)
		h.sendToGWProxy(reqInfo, model.YKRspResultFailed, resultReason.Reason)
		return
	}

	if len(taskList) == 0 {
		log.Printf("下发的消息有误：没有解析出任何可用的任务！ ")
		h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "下发的消息有误：没有解析出任何可用的任务！")
		return
	}

	/*检查用户操作权限*/
	ykCommonUtil := util2.NewYKCommonUtil()
	if !ykCommonUtil.SkipAllUserCheck() {
		// 系统身份(@@XXX@@)消息必须 HMAC 验签通过(密钥仅走 env DAS_GO_CONTROL_SYSTEM_SECRET,不外发)。
		// 消息只携带 signTs+signature(密文+时间戳),无法截获重放;密钥明文永远不出现在消息里。
		isSystem := ykCommonUtil.SkipUserCheck(reqInfo.GetOperator())
		if isSystem {
			secret, ok := util2.SystemSecret()
			if !ok {
				log.Printf("系统身份消息验签失败:共享密钥未配置(须设 env DAS_GO_CONTROL_SYSTEM_SECRET),operator=%s", reqInfo.GetOperator())
				h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "系统身份消息验签失败:共享密钥未配置")
				return
			}
			// F2 修复:系统身份消息必走 HMAC 验签(密钥仅走 env,不外发)。
			// v2 签名覆盖 taskId/nonce/code/time/载荷摘要 —— 改测点、改控制值、改类型、
			// 换 taskId/nonce 绕幂等、改 time 续期,任一动作都会让验签失败。
			// 开关:env DAS_GO_CONTROL_AUTH_MODE=legacy 时跳过(业务方改造期临时用,生产严禁);默认 strict 必走。
			if util2.IsHmacCheckEnabled() {
				if !util2.VerifyRequestHMAC(secret, util2.VerifyPayload{
					Operator:   reqInfo.GetOperator(),
					UUID:       reqInfo.GetUUID(),
					SignTs:     reqInfo.GetSignTs(),
					TaskID:     reqInfo.GetTaskID(),
					Nonce:      reqInfo.GetNonce(),
					Code:       reqInfo.GetCode(),
					Time:       reqInfo.GetTime(),
					DataDigest: dataDigest,
					Signature:  reqInfo.GetSignature(),
				}) {
					log.Printf("系统身份消息 HMAC 验签未通过,拒绝 operator=%s, uuid=%s", reqInfo.GetOperator(), reqInfo.GetUUID())
					h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "系统身份消息 HMAC 验签未通过,拒绝")
					return
				}
			} else {
				log.Printf("[F2-legacy] 系统身份消息 HMAC 验签已跳过(AUTH_MODE=legacy),operator=%s, uuid=%s, signTs=%d",
					reqInfo.GetOperator(), reqInfo.GetUUID(), reqInfo.GetSignTs())
			}
			// F6 修复:系统身份消息必走 TaskID+Nonce 幂等去重(在 L2 HMAC 验签通过之后,
			// 防止"截获合法消息后 30s 预置锁外的 90s 残留窗口重发"以及 MQTT QoS1 "至少一次"重投)。
			//   - 业务方发新任务(TaskID+Nonce 新)→ Redis 首次记录 → 受理
			//   - 业务方重试(同 TaskID 复用)→ 已记录 → 拒(接收方应返"已处理"语义,业务方按重试结果对待)
			//   - 攻击者截获合法消息原样重发(TaskID+Nonce 同)→ 已记录 → 拒
			//   - 攻击者改 Nonce 重发 → Nonce 参与 v2 签名 → 上面 HMAC 验签已拒(到不了这一步)
			// TTL = conf.MaxTaskExpireTime(120s, 业务过期窗),覆盖 F2 HMAC 5 分钟窗内的"同消息重发"场景。
			// 开关:env DAS_GO_CONTROL_AUTH_MODE=legacy 时跳过(注意:此时同一消息可重投,业务方需自行去重);默认 strict 必走。
			if util2.IsNonceCheckEnabled() {
				taskID := reqInfo.GetTaskID()
				nonce := reqInfo.GetNonce()
				if taskID == "" || nonce == "" {
					log.Printf("[F6] 系统身份消息缺少 TaskID+Nonce,拒绝 operator=%s, taskID=%q, nonce=%q", reqInfo.GetOperator(), taskID, nonce)
					h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "系统身份消息必须携带 TaskID+Nonce(业务方 helper 应自动填,HTTP 客户端必须自填)")
					return
				}
				dedupKey := fmt.Sprintf("yk:dedup:%s:%s:%s", reqInfo.GetOperator(), taskID, nonce)
				acquired, err := h.RedisUtil.SetDeduplicationIfAbsent(dedupKey, int(conf.MaxTaskExpireTime))
				if err != nil {
					log.Printf("[F6] 幂等去重 Redis 错误: %v,降级 fail-closed 拒绝,operator=%s, taskID=%s", err, reqInfo.GetOperator(), taskID)
					h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "幂等去重服务异常,拒绝(降级 fail-closed)")
					return
				}
				if !acquired {
					log.Printf("[F6] 重复消息拒,operator=%s, taskID=%s, nonce=%s", reqInfo.GetOperator(), taskID, nonce)
					h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "重复消息,已处理过")
					return
				}
			} else {
				log.Printf("[F6-legacy] 系统身份消息 TaskID+Nonce 幂等去重已跳过(AUTH_MODE=legacy),operator=%s", reqInfo.GetOperator())
			}
		} else {
			if reqInfo.GetToken() == "" {
				log.Printf("解析请求消息失败: 消息中的token值为空！")
				h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "解析请求消息失败: 消息中的token值为空！")
				return
			}

			/*查询当前用户信息*/
			userInfo := h.UserRpcService.GetUserInfo(reqInfo.GetToken())
			if userInfo == nil {
				log.Printf("从用户服务获取用户信息失败！用户信息为空!")
				h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "通过用户服务获取用户信息失败！")
				return
			}
			// 当前仅校验 token 非空,用户信息里没有 UserID/UserName,
			// 用消息 operator 补齐:否则锁竞争分支会因 UserID 为空误报"获取用户详细信息失败"。
			// operator 本来就是本消息的锁归属标识,这里不引入新的信任面。
			if userInfo.UserID == "" {
				userInfo.UserID = reqInfo.GetOperator()
			}
			if userInfo.UserName == "" {
				userInfo.UserName = reqInfo.GetOperator()
			}
			for _, task := range taskList {
				task.GetTaskInfo().UserInfo = *userInfo
			}
			/*校验用户是否有控制权限*/
			// (#5) 权限URL必须按消息类型映射(permissionURLForReq),不能把消息自报的
			// operator 当作 apiUrl——否则权限校验退化为前缀匹配,可被自报冒充绕过。
			resultReason = h.UserRpcService.CheckUserPermission(permissionURLForReq(mqTagType, reqInfo.GetCode()), reqInfo.GetToken())
			if resultReason.YKResult != model.YKRspResultSuccess {
				reason := "无权限,不允许操作！具体原因：" + resultReason.Reason
				log.Printf("%s operator=%s, uuid=%s, code=%s", reason, reqInfo.GetOperator(), reqInfo.GetUUID(), reqInfo.GetCode())
				h.sendToGWProxy(reqInfo, model.YKRspResultFailed, reason)
				return
			}
		}
	}

	// 当前进程ID
	ykCommonUtil = util2.NewYKCommonUtil()
	var curProcessId int
	if mqTagType == conf.MQTagTypeControl || mqTagType == conf.MQTagTypeSetpoint {
		curProcessId = ykCommonUtil.GetProcessId()
	}

	var tasksToAdd []YKTask // 收集需要加入监控列表的任务，循环结束后批量添加（减少锁竞争）
	for _, task := range taskList {
		// 如果遥控类型为遥控执行,则需要判断之前是否操作过遥控预置
		taskInfo := task.GetTaskInfo()
		if mqTagType == conf.MQTagTypeControl || mqTagType == conf.MQTagTypeSetpoint {
			// 批量同发任务的 TaskInfo.YKData 为空（真实遥控点存放在 BatchYKData 中），
			// 因此统一通过 GetEffectiveMRIDs 获取本次任务实际要操作的全部遥控点，
			// 避免"只对空 mrid 加锁/校验"造成批量任务之间不互斥、且批量执行必然被拒绝。
			mrids := task.GetEffectiveMRIDs()
			if len(mrids) == 0 {
				reason := "任务未包含有效的遥控点！"
				log.Printf("%s 任务信息=%+v", reason, taskInfo)
				task.SendToGWProxy(model.YKRspResultFailed, reason)
				continue // 此任务失败,继续其它任务
			}

			if taskInfo.YKType == model.Execute {
				// 逐点校验：是否已预置 / 锁定类型是否为预置 / 是否同一进程
				failReason := ""
				silentSkip := false
				selectTaskIDs := make([]string, 0, len(mrids))
				seenTaskID := make(map[string]struct{}, len(mrids))
				// (#9) 记录每个点当前预置锁的归属 TaskID,供后续原子改写时逐点校验锁归属
				selectTaskIDByMrid := make(map[string]string, len(mrids))
				for _, mrid := range mrids {
					ykLockInfo, err := h.YKPointLocker.GetYKLockInfo(mrid)
					if err != nil {
						log.Printf("获取锁定信息失败: mrid=%s, err=%v", mrid, err)
					}
					if ykLockInfo == nil {
						failReason = "执行 " + ykCommonUtil.GetOperateTypeDesc(int(model.Execute)) + " 操作前,请先执行完 " + ykCommonUtil.GetOperateTypeDesc(int(model.Select)) + " 操作！"
						break
					}
					if ykLockInfo.YKType != int(model.Select) {
						failReason = "正在执行 " + ykCommonUtil.GetOperateTypeDesc(ykLockInfo.YKType) + " 操作！请稍等！"
						break
					}

					// 检查此次任务与之前的遥控预置任务是否是在同一个进程执行,如果不在同一个进程执行,则将本次遥控执行任务过滤掉
					if ykLockInfo.ProcessID != curProcessId {
						log.Printf("遥控执行与预置不在同一个服务进程中执行!! 过滤掉!!! mrid=%s, ykLockInfo.ProcessID=%d, curProcessId=%d, taskInfo=%+v",
							mrid, ykLockInfo.ProcessID, curProcessId, taskInfo)
						silentSkip = true
						break
					}

					// (#9) 该点预置锁归属已校验通过,记录 TaskID 供原子改写
					selectTaskIDByMrid[mrid] = ykLockInfo.TaskID

					if _, ok := seenTaskID[ykLockInfo.TaskID]; !ok {
						seenTaskID[ykLockInfo.TaskID] = struct{}{}
						selectTaskIDs = append(selectTaskIDs, ykLockInfo.TaskID)
					}
				}
				if silentSkip {
					continue // 此任务被过滤掉,继续其它任务
				}
				if failReason != "" {
					log.Printf("%s 任务信息=%+v", failReason, taskInfo)
					task.SendToGWProxy(model.YKRspResultFailed, failReason)
					continue // 此任务失败,继续其它任务
				}

				// 检查之前的遥控预置操作是否已经完成了。
				// 注意：批量同发的预置任务由组内多个遥控点共用同一个 TaskID，
				// 必须按 TaskID 去重后再校验，否则校验完第一个点就会把该预置任务从监控列表中移除，
				// 后续点会因"查不到任务"而被误判为"预置未完成"，导致批量执行必然失败。
				allSelectCompleted := true
				for _, selectTaskID := range selectTaskIDs {
					runStatus := h.TaskManager.GetYKTaskRunStatusByTaskId(selectTaskID)
					if runStatus != model.YKTaskRunStatusEnd {
						allSelectCompleted = false
						break
					}
					// 将之前的【遥控预置】任务移除掉
					h.TaskManager.RemoveYKTaskByTaskId(selectTaskID)
				}
				if !allSelectCompleted {
					reason := "请先完成 遥控预置 操作！"
					log.Printf("%s 任务信息=%+v", reason, taskInfo)
					task.SendToGWProxy(model.YKRspResultFailed, reason)
					continue // 此任务失败,继续其它任务
				}

				// Execute 流程:预置校验已通过(Select 任务已完成、进程一致、锁类型为 Select)。
				// (#9) 不再"先删预置锁再重加执行锁"——两步之间预置锁已消失,第三方可抢锁(TOCTOU)。
				// 改为原子改写:锁归属校验(expectSelectTaskID+预置类型)与执行锁写入在同一 Lua 脚本内完成。
				rewriteFailReason := ""
				rewrittenMRIDs := make([]string, 0, len(mrids))
				for _, mrid := range mrids {
					rewritten, err := h.YKPointLocker.RewriteLockForExecute(task, mrid, selectTaskIDByMrid[mrid])
					if err != nil {
						rewriteFailReason = fmt.Sprintf("预置锁原子改写为执行锁失败! mrid=%s, err=%v", mrid, err)
						break
					}
					if !rewritten {
						rewriteFailReason = fmt.Sprintf("预置锁已失效,无法改写为执行锁! mrid=%s, selectTaskID=%s", mrid, selectTaskIDByMrid[mrid])
						break
					}
					rewrittenMRIDs = append(rewrittenMRIDs, mrid)
				}
				if rewriteFailReason != "" {
					// 回滚:删除本次已改写的执行锁。预置锁已无法恢复,本任务按失败处理,
					// 操作人需重新预置;残留的执行锁若不删会锁死该点直到 TTL 过期。
					for _, mrid := range rewrittenMRIDs {
						h.YKPointLocker.DelLockInfo(mrid)
					}
					log.Printf("%s 任务信息=%+v", rewriteFailReason, taskInfo)
					task.SendToGWProxy(model.YKRspResultFailed, rewriteFailReason)
					continue // 此任务失败,继续其它任务
				}
			} else {
				// 逐点检查该遥控任务下遥控点是否被其他用户锁定
				lockReason := ""
				for _, mrid := range mrids {
					isLocked, err := h.YKPointLocker.CheckPointIsLockByMRID(task, mrid, getMRIDDataType(taskInfo, mrid))
					if err != nil {
						// 检查出错 fail-closed,按已被锁定处理,避免"查不到就以为没锁"的提权链
						lockReason = fmt.Sprintf("检查遥控点锁定状态失败! mrid=%s, err=%v", mrid, err)
						log.Printf("%s 任务信息=%+v", lockReason, taskInfo)
						break
					}
					if isLocked {
						lockReason = "该遥控点已经被锁定！"
						break
					}
				}
				if lockReason != "" {
					log.Printf("%s 任务信息=%+v", lockReason, taskInfo)
					task.SendToGWProxy(model.YKRspResultFailed, lockReason)
					continue // 此任务失败,继续其它任务
				}
			}

			// (#9) 逐点锁定本次任务涉及的所有遥控点；任一失败则回滚已加的锁，避免锁残留。
			// Execute 任务的锁已在上方原子改写为执行锁,跳过本加锁流程(NX 会撞自己的锁)。
			if taskInfo.YKType != model.Execute {
				lockedMRIDs := make([]string, 0, len(mrids))
				lockFailReason := ""
				for _, mrid := range mrids {
					locked, err := h.YKPointLocker.LockPointByMRID(task, mrid)
					if err != nil {
						if errors.Is(err, ErrYKPointAlreadyLocked) {
							lockFailReason = fmt.Sprintf("该遥控点已被其他任务锁定! mrid=%s", mrid)
						} else {
							lockFailReason = fmt.Sprintf("锁定遥控点失败! mrid=%s, err=%v", mrid, err)
						}
						log.Printf("%s 任务信息=%+v", lockFailReason, taskInfo)
						break
					}
					if !locked {
						// 双保险:即便 err==nil 也不允许继续(避免上层漏判)
						lockFailReason = fmt.Sprintf("锁定遥控点失败! mrid=%s", mrid)
						log.Printf("%s 任务信息=%+v", lockFailReason, taskInfo)
						break
					}
					lockedMRIDs = append(lockedMRIDs, mrid)
				}
				if lockFailReason != "" {
					for _, mrid := range lockedMRIDs {
						h.YKPointLocker.DelLockInfo(mrid)
					}
					log.Printf("%s 任务信息=%+v", lockFailReason, taskInfo)
					task.SendToGWProxy(model.YKRspResultFailed, lockFailReason)
					continue // 此任务失败,继续其它任务
				}
			}

			// 收集到批量添加列表（循环结束后一次性加入监控列表，减少锁竞争）
			tasksToAdd = append(tasksToAdd, task)
		}

		log.Printf("准备执行任务! 任务信息=%+v", taskInfo)

		// 设置任务开始时间
		task.SetRunStatus(model.YKTaskRunStatusDoing)
		if baseTask, ok := task.(interface{ SetStartTime(int64) }); ok {
			baseTask.SetStartTime(time.Now().UnixMilli())
		}

		// 转换特殊操作人
		taskInfo.Operator = ykCommonUtil.GetOperator(reqInfo.GetOperator())

		// 提交任务
		err := h.TaskSubmitter.SubmitTask(task)
		if err != nil {
			log.Printf("提交任务失败: %v, 任务信息=%+v", err, taskInfo)
			// 提交失败：回滚该任务已加的锁，避免锁残留导致后续请求被误判为"已锁定"
			if mqTagType == conf.MQTagTypeControl || mqTagType == conf.MQTagTypeSetpoint {
				for _, mrid := range task.GetEffectiveMRIDs() {
					h.YKPointLocker.DelLockInfo(mrid)
				}
			}
			task.SendToGWProxy(model.YKRspResultFailed, "提交任务失败："+err.Error())
			continue // 跳过当前任务，继续处理剩余任务
		}
	}

	// 批量加入定时监测任务（减少 YKTaskListManager 锁竞争）
	if len(tasksToAdd) > 0 {
		h.TaskManager.AddYKTasks(tasksToAdd)
	}
}

// requestDataDigest 按消息类型计算指令载荷摘要（参与 v2 HMAC 验签）
//
// 必须与发送侧 signSystemMsgIfNeeded 的调用传入完全同一套归一化：
//
//	control  → util2.ControlDataDigest
//	setpoint → util2.SetpointDataDigest
//	pwcall   → util2.PWCallDataDigest
//	pwparam  → util2.PWParamDataDigest
//
// 类型无法识别时返回占位摘要 → 与发方摘要必然不一致 → 验签失败（fail-closed）。
func requestDataDigest(mqTagType string, reqInfo model.ReqInfoInterface) string {
	switch mqTagType {
	case conf.MQTagTypeControl:
		if v, ok := reqInfo.(*model.CtrlReqInfo); ok {
			return util2.ControlDataDigest(v.Data)
		}
	case conf.MQTagTypeSetpoint:
		if v, ok := reqInfo.(*model.SetpointReqInfo); ok {
			return util2.SetpointDataDigest(v.Data)
		}
	case conf.MQTagTypePwcall:
		if v, ok := reqInfo.(*model.PWCallReqInfo); ok {
			return util2.PWCallDataDigest(v.Data)
		}
	case conf.MQTagTypePwparam:
		if v, ok := reqInfo.(*model.PWParamReqInfo); ok {
			return util2.PWParamDataDigest(v.Data)
		}
	}
	log.Printf("验签无法识别载荷类型,按 fail-closed 处理: mqTagType=%s, operator=%s", mqTagType, reqInfo.GetOperator())
	return util2.NoDataDigest()
}

// getMRIDDataType 获取本次任务中指定遥控点的点位类型（锁定校验时用于区分"取消"等类型）
// 批量同发任务的点位数据存放在 BatchYKData 中，单点任务则直接取 YKData。
func getMRIDDataType(taskInfo *model.YKTaskInfo, mrid string) int {
	if taskInfo == nil {
		return 0
	}
	if len(taskInfo.BatchYKData) > 0 {
		for _, data := range taskInfo.BatchYKData {
			if data.MRID == mrid {
				return data.Type
			}
		}
		return 0
	}
	return taskInfo.YKData.Type
}

// isRequestExpired 判断请求是否过期
//
// 除"超过 MaxTaskExpireTime 秒过期"外,也将"远超未来的时间戳"判为非法。
// 背景：原实现 diffTime = curTime - taskTime,taskTime 为远期未来值时 diff 为负、
// 永不触发 > MaxTaskExpireTime*1000 的判断,伪造消息时间戳可绕过过期检查。
// 现在如果 taskTime 比 curTime 多出超过一个 MaxTaskExpireTime 窗口,也视为非法。
func (h *MQMsgHandler) isRequestExpired(reqInfo model.ReqInfoInterface) bool {
	curTime := time.Now().UnixMilli()
	taskTime := reqInfo.GetTime()
	diffTime := curTime - taskTime
	log.Printf("isRequestExpired: curTime=%d, taskTime=%d, diffTime=%d", curTime, taskTime, diffTime)

	// 毫秒
	windowMs := int64(conf.MaxTaskExpireTime) * 1000
	// 1) 超过 MaxTaskExpireTime 秒(过去太久) — 过期
	if diffTime > windowMs {
		return true
	}
	// 2) 远超未来(伪造时间戳) — 非法
	if diffTime < -windowMs {
		return true
	}
	return false
}

// checkRequestParams 请求参数校验
func (h *MQMsgHandler) checkRequestParams(reqInfo model.ReqInfoInterface) *model.YKResultReason {
	if reqInfo.GetOperator() == "" {
		return &model.YKResultReason{
			YKResult: model.YKRspResultFailed,
			Reason:   "解析请求消息失败: 消息中的operator值为空！",
		}
	}

	if reqInfo.GetUUID() == "" {
		return &model.YKResultReason{
			YKResult: model.YKRspResultFailed,
			Reason:   "解析请求消息失败: 消息中的uuid值为空！",
		}
	}

	if reqInfo.GetCode() == "" {
		return &model.YKResultReason{
			YKResult: model.YKRspResultFailed,
			Reason:   "解析请求消息失败: 消息中的code值为空！",
		}
	}
	return &model.YKResultReason{
		YKResult: model.YKRspResultSuccess,
		Reason:   "",
	}
}

// convertRequestInfoToTaskList 遥控请求对象, 封装成任务队列
func (h *MQMsgHandler) convertRequestInfoToTaskList(mqTagType string, reqInfo model.ReqInfoInterface, taskList *[]YKTask) *model.YKResultReason {
	log.Printf("convertRequestInfoToTaskList: operator=%s, uuid=%s, code=%s", reqInfo.GetOperator(), reqInfo.GetUUID(), reqInfo.GetCode())

	switch mqTagType {
	case conf.MQTagTypeControl:
		ctrlReqInfo, ok := reqInfo.(*model.CtrlReqInfo)
		if !ok {
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "请求类型转换失败",
			}
		}

		// 按 BatchGroupID 分组：同 BatchGroupID 且同 type 的 data 装 1 个批量任务
		//   - 未填 BatchGroupID 或组内仅 1 个 → 走原逐点下发（向后兼容）
		//   - 同组 ≥2 个 → 装 1 条 MQTT 同时下发到数采（满足 ≤20ms 间隔）
		batchGroups := groupCtrlDataByBatchID(ctrlReqInfo.Data)
		for _, groupItems := range batchGroups {
			if !groupItems.isBatchable() {
				// 走原逐点下发逻辑（每个 data 独立 Task）
				for _, data := range groupItems.DataList {
					singleTask := h.createSingleCtrlTask(data, ctrlReqInfo, reqInfo)
					if singleTask != nil {
						*taskList = append(*taskList, singleTask)
					}
				}
				continue
			}

			// 批量同发：1 个 Task 内 N 个 mrid 装 1 条 MQTT 同时下发
			batchTask := h.createBatchCtrlTask(groupItems.DataList, ctrlReqInfo, reqInfo)
			if batchTask != nil {
				*taskList = append(*taskList, batchTask)
			}
		}
	case conf.MQTagTypeManset:
		// TODO: 实现人工置数任务转换
	case conf.MQTagTypeHangtag:
		// TODO: 实现挂牌任务转换
	case conf.MQTagTypeSetpoint:
		setpointReqInfo, ok := reqInfo.(*model.SetpointReqInfo)
		if !ok {
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "请求类型转换失败",
			}
		}

		// 先统一做类型校验/值归一/名称填充，得到与遥控一致的数据结构，供逐点与批量两条路径复用
		setpointDataList := make([]model.CtrlReqData, 0, len(setpointReqInfo.Data))
		for _, data := range setpointReqInfo.Data {
			// 校验设点类型：0=小数,1=整型,2=浮点,3=位串
			if data.Type != 0 && data.Type != 1 && data.Type != 2 && data.Type != 3 {
				log.Printf("无效输入参数 type:%d!, mrid=%s", data.Type, data.MRID)
				return &model.YKResultReason{
					YKResult: model.YKRspResultFailed,
					Reason:   "消息中的type值无效！",
				}
			}

			// 根据 type 将对应值转换到 Value
			switch data.Type {
			case 0: // Dec
				data.Value = data.DecValue
			case 1: // Int
				data.Value = float64(data.IntValue)
			case 2: // Float
				data.Value = float64(data.FloatValue)
			case 3: // Str
				if data.StrValue != "" {
					if v, err := strconv.ParseFloat(data.StrValue, 64); err == nil {
						data.Value = v
					} else {
						log.Printf("位串值无法解析为数字，mrid=%s, strValue=%s", data.MRID, data.StrValue)
						data.Value = 0
					}
				} else {
					data.Value = 0
				}
			}

			// 设置设点名,后续保存操作历史记录时用
			if data.Name == "" {
				scadaSet, _ := h.RedisUtil.GetTScadaSet(data.MRID)
				if scadaSet != nil {
					data.Name = scadaSet.Name
				}
			}

			setpointDataList = append(setpointDataList, model.CtrlReqData{
				MRID:          data.MRID,
				Value:         data.Value,
				Type:          data.Type,
				Name:          data.Name,
				EquipmentMRID: data.EquipmentMRID,
				Extend:        data.Extend,
				BatchGroupID:  data.BatchGroupID,
			})
		}

		// 按 BatchGroupID 分组：
		//   - 未填 BatchGroupID 或组内仅 1 个点 → 走原逐点下发（向后兼容）
		//   - 同 BatchGroupID 且 ≥2 个点 → 装 1 条 MQTT 同时下发到数采（满足 ≤20ms 间隔）
		for _, groupItems := range groupSetpointDataByBatchID(setpointDataList) {
			if !groupItems.isBatchable() {
				for _, data := range groupItems.DataList {
					*taskList = append(*taskList, h.createSingleSetpointTask(data, reqInfo))
				}
				continue
			}

			batchTask := h.createBatchSetpointTask(groupItems.DataList, reqInfo)
			if batchTask == nil {
				continue
			}
			*taskList = append(*taskList, batchTask)
		}
	case conf.MQTagTypeFangwu:
		// TODO: 实现防误任务转换
	case conf.MQTagTypePwcall:
		pwCallReqInfo, ok := reqInfo.(*model.PWCallReqInfo)
		if !ok {
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "请求类型转换失败",
			}
		}
		var reqType model.YKReqType
		callTimeout := h.RedisUtil.GetCALLTimeout()
		switch pwCallReqInfo.Code {
		case conf.YkCodePwCallYxReq:
			reqType = model.PWCallYx
		case conf.YkCodePwCallYcReq:
			reqType = model.PWCallYc
		default:
			log.Printf("不支持 code '%s'! operator=%s, uuid=%s", pwCallReqInfo.Code, reqInfo.GetOperator(), reqInfo.GetUUID())
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "不支持的功能码'code' ！",
			}
		}
		taskInfo := h.createTaskInfo(reqType, reqInfo, callTimeout)
		taskInfo.PwBaseData = pwCallReqInfo.Data
		pwCallTask := NewPWCallTask()
		pwCallTask.SetMQTTProducer(h.MQProducer)
		pwCallTask.SetRedisUtil(h.RedisUtil)
		pwCallTask.SetTaskManager(h.TaskManager)
		pwCallTask.SetPointLocker(h.YKPointLocker)
		pwCallTask.SetTaskInfo(taskInfo)
		*taskList = append(*taskList, pwCallTask)
	case conf.MQTagTypePwparam:
		pwParamReqInfo, ok := reqInfo.(*model.PWParamReqInfo)
		if !ok {
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "请求类型转换失败",
			}
		}
		var reqType model.YKReqType
		callTimeout := h.RedisUtil.GetCALLTimeout()
		switch pwParamReqInfo.Code {
		case conf.YkCodePwParamGetReq:
			reqType = model.PWParamGet
		case conf.YkCodePwParamSetReq:
			reqType = model.PWParamSet
		case conf.YkCodePwParamActivateReq:
			reqType = model.PWParamActivate
		case conf.YkCodePwParamCancelReq:
			reqType = model.PWParamCancel
		default:
			log.Printf("不支持 code '%s'! operator=%s, uuid=%s", pwParamReqInfo.Code, reqInfo.GetOperator(), reqInfo.GetUUID())
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "不支持的功能码'code' ！",
			}
		}
		taskInfo := h.createTaskInfo(reqType, reqInfo, callTimeout)
		taskInfo.PwBaseData = pwParamReqInfo.Data
		pwParamTask := NewPWParamTask()
		pwParamTask.SetMQTTProducer(h.MQProducer)
		pwParamTask.SetRedisUtil(h.RedisUtil)
		pwParamTask.SetTaskManager(h.TaskManager)
		pwParamTask.SetPointLocker(h.YKPointLocker)
		pwParamTask.SetTaskInfo(taskInfo)
		*taskList = append(*taskList, pwParamTask)
	default:
		log.Printf("未知 mqTagType '%s'! operator=%s, uuid=%s", mqTagType, reqInfo.GetOperator(), reqInfo.GetUUID())
		return &model.YKResultReason{
			YKResult: model.YKRspResultFailed,
			Reason:   "未知 'mqTagType' ！",
		}
	}

	return &model.YKResultReason{
		YKResult: model.YKRspResultSuccess,
		Reason:   "",
	}
}

// createTaskInfo 创建任务信息
func (h *MQMsgHandler) createTaskInfo(ykType model.YKReqType, reqInfo model.ReqInfoInterface, timeout int) *model.YKTaskInfo {
	taskInfo := &model.YKTaskInfo{}
	taskInfo.Code = reqInfo.GetCode()
	taskInfo.Time = reqInfo.GetTime()
	taskInfo.Operator = reqInfo.GetOperator()
	taskInfo.UUID = reqInfo.GetUUID()
	taskInfo.FaultID = reqInfo.GetFaultID() // 透传 faultId，供响应回带给发起方（如故障自愈）
	taskInfo.Token = reqInfo.GetToken()
	taskInfo.YKType = ykType
	taskInfo.Timeout = timeout
	taskInfo.TaskID = util2.GenerateUUID()

	return taskInfo
}

// batchCtrlGroup 批量同发分组（同 BatchGroupID 且同 type 的 data 装 1 个分组）
type batchCtrlGroup struct {
	BatchGroupID string
	YKType       model.YKReqType // 同组必须同 type（Select/Execute/DirectCtrl/Cancel）
	DataList     []model.CtrlReqData
}

// isBatchable 是否可以批量同发
//   - BatchGroupID 非空
//   - 组内 mrid 数 ≥ 2（避免单点也走批量逻辑）
//   - type 必须是单阶段遥控（Select/Execute/Cancel），DirectCtrl 由 BatchDirectCtrlTask 单独处理
func (g batchCtrlGroup) isBatchable() bool {
	if g.BatchGroupID == "" || len(g.DataList) < 2 {
		return false
	}
	switch g.YKType {
	case model.Select, model.Execute, model.Cancel, model.Directctrl:
		return true
	default:
		return false
	}
}

// groupCtrlDataByBatchID 按 BatchGroupID 分组，同组必须同 type
// 未填 BatchGroupID 或同 BatchGroupID 但 type 不同的，拆为独立分组（退回逐点下发）
func groupCtrlDataByBatchID(dataList []model.CtrlReqData) []batchCtrlGroup {
	// groupKey -> group
	groupMap := make(map[string]*batchCtrlGroup)
	// 单点/未标记分组：按 type 再拆
	singleGroups := make(map[model.YKReqType]*batchCtrlGroup)

	buildSingleGroup := func(t model.YKReqType) *batchCtrlGroup {
		if g, ok := singleGroups[t]; ok {
			return g
		}
		g := &batchCtrlGroup{YKType: t}
		singleGroups[t] = g
		return g
	}

	for _, data := range dataList {
		ykType := model.YKReqType(data.Type)
		if data.BatchGroupID == "" {
			// 未标记 → 走原逐点下发逻辑（每 data 独立 Task）
			g := buildSingleGroup(ykType)
			g.DataList = append(g.DataList, data)
			continue
		}

		// 已标记 → 按 (BatchGroupID + Type) 复合 key 分组
		compositeKey := data.BatchGroupID + "|" + ykType.String()
		if g, ok := groupMap[compositeKey]; ok {
			g.DataList = append(g.DataList, data)
			continue
		}
		groupMap[compositeKey] = &batchCtrlGroup{
			BatchGroupID: data.BatchGroupID,
			YKType:       ykType,
			DataList:     []model.CtrlReqData{data},
		}
	}

	// 合并：批量组 + 单点组
	all := make([]batchCtrlGroup, 0, len(groupMap)+len(singleGroups))
	for _, g := range groupMap {
		all = append(all, *g)
	}
	for _, g := range singleGroups {
		all = append(all, *g)
	}
	return all
}

// createSingleCtrlTask 创建单点遥控任务（保持原逐点下发逻辑）
func (h *MQMsgHandler) createSingleCtrlTask(data model.CtrlReqData, ctrlReqInfo *model.CtrlReqInfo, reqInfo model.ReqInfoInterface) YKTask {
	var ykType model.YKReqType
	var timeout int
	var ykTask YKTask

	switch data.Type {
	case int(model.Select):
		ykType = model.Select
		timeout = h.RedisUtil.GetYkExecuteTimeout()
		ykTask = NewSelectTask()
	case int(model.Execute):
		ykType = model.Execute
		timeout = h.RedisUtil.GetYkExecuteTimeout()
		ykTask = NewExecuteTask()
	case int(model.Directctrl):
		ykType = model.Directctrl
		timeout = h.RedisUtil.GetYkExecuteTimeout() * 2
		ykTask = NewDirectCtrlTask()
	case int(model.Cancel):
		ykType = model.Cancel
		timeout = conf.YKTimeoutCancel
		ykTask = NewCancelTask()
	default:
		log.Printf("无效 yktype:%d!, mrid=%s", data.Type, data.MRID)
		return nil
	}

	if ykTask == nil {
		return nil
	}

	// (#6) 请求自带的 OutTime 将成为 Redis 锁 TTL,钳制到合法区间,防止无上界锁死遥控点(DoS)
	data.OutTime = clampOutTime(data.OutTime, data.MRID)
	if data.OutTime > timeout {
		timeout = data.OutTime
	}

	taskInfo := h.createTaskInfo(ykType, reqInfo, timeout)
	taskInfo.YKData = data
	ykTask.SetMQTTProducer(h.MQProducer)
	ykTask.SetRedisUtil(h.RedisUtil)
	ykTask.SetTaskManager(h.TaskManager)
	ykTask.SetPointLocker(h.YKPointLocker)
	ykTask.SetTaskInfo(taskInfo)
	return ykTask
}

// createBatchCtrlTask 创建批量同发遥控任务
//   - DirectCtrl → BatchDirectCtrlTask（两阶段：批量预置 + 批量执行）
//   - 其他类型 → BatchCtrlTask（单阶段：1 条 MQTT 含 N 个 mrid）
func (h *MQMsgHandler) createBatchCtrlTask(dataList []model.CtrlReqData, ctrlReqInfo *model.CtrlReqInfo, reqInfo model.ReqInfoInterface) YKTask {
	if len(dataList) == 0 {
		return nil
	}

	firstData := dataList[0]
	ykType := model.YKReqType(firstData.Type)
	timeout := h.RedisUtil.GetYkExecuteTimeout()
	if ykType == model.Directctrl {
		timeout = h.RedisUtil.GetYkExecuteTimeout() * 2
	}

	// 同组内 OutTime 取最大值
	// (#6) 逐点钳制请求自带的 OutTime(将成为 Redis 锁 TTL),防止无上界锁死遥控点(DoS)
	for _, data := range dataList {
		data.OutTime = clampOutTime(data.OutTime, data.MRID)
		if data.OutTime > timeout {
			timeout = data.OutTime
		}
	}

	taskInfo := h.createTaskInfo(ykType, reqInfo, timeout)
	// 批量同发（≥2 个点）统一给足 60 秒，避免数采逐点处理时整体超时
	if len(dataList) > 1 {
		taskInfo.Timeout = 60
	}
	taskInfo.BatchYKData = dataList
	taskInfo.BatchGroupID = firstData.BatchGroupID

	var ykTask YKTask
	switch ykType {
	case model.Directctrl:
		ykTask = NewBatchDirectCtrlTask()
	default:
		ykTask = NewBatchCtrlTask()
	}

	ykTask.SetMQTTProducer(h.MQProducer)
	ykTask.SetRedisUtil(h.RedisUtil)
	ykTask.SetTaskManager(h.TaskManager)
	ykTask.SetPointLocker(h.YKPointLocker)
	ykTask.SetTaskInfo(taskInfo)

	log.Printf("创建批量同发遥控任务, 组ID=%s, 类型=%v, 组内点数=%d, TaskID=%s",
		firstData.BatchGroupID, ykType, len(dataList), taskInfo.TaskID)
	return ykTask
}

// batchSetpointGroup 批量同发分组（同 BatchGroupID 的设点 data 装 1 个分组）
// 说明：设点的 Type 是值类型（0=小数/1=整型/2=浮点/3=位串），不是操作类型，因此分组键只用 BatchGroupID。
type batchSetpointGroup struct {
	BatchGroupID string
	DataList     []model.CtrlReqData
}

// isBatchable 是否可以批量同发：BatchGroupID 非空 且 组内 mrid 数 ≥ 2
func (g batchSetpointGroup) isBatchable() bool {
	return g.BatchGroupID != "" && len(g.DataList) >= 2
}

// groupSetpointDataByBatchID 按 BatchGroupID 分组
// 未填 BatchGroupID 的每个 data 单独成组（走原逐点下发，保证向后兼容）
func groupSetpointDataByBatchID(dataList []model.CtrlReqData) []batchSetpointGroup {
	groups := make([]batchSetpointGroup, 0, len(dataList))
	indexByGroupID := make(map[string]int, len(dataList))

	for _, data := range dataList {
		if data.BatchGroupID == "" {
			groups = append(groups, batchSetpointGroup{DataList: []model.CtrlReqData{data}})
			continue
		}
		if idx, ok := indexByGroupID[data.BatchGroupID]; ok {
			groups[idx].DataList = append(groups[idx].DataList, data)
			continue
		}
		indexByGroupID[data.BatchGroupID] = len(groups)
		groups = append(groups, batchSetpointGroup{
			BatchGroupID: data.BatchGroupID,
			DataList:     []model.CtrlReqData{data},
		})
	}
	return groups
}

// createSingleSetpointTask 创建单点设点任务（保持原逐点下发逻辑）
func (h *MQMsgHandler) createSingleSetpointTask(data model.CtrlReqData, reqInfo model.ReqInfoInterface) YKTask {
	taskInfo := h.createTaskInfo(model.Setpoint, reqInfo, h.RedisUtil.GetSetpointTimeout())
	taskInfo.YKData = data

	setpointTask := NewSetpointTask()
	setpointTask.SetMQTTProducer(h.MQProducer)
	setpointTask.SetRedisUtil(h.RedisUtil)
	setpointTask.SetTaskManager(h.TaskManager)
	setpointTask.SetPointLocker(h.YKPointLocker)
	setpointTask.SetTaskInfo(taskInfo)
	return setpointTask
}

// createBatchSetpointTask 创建批量同发设点任务（1 条 MQTT 含 N 个 mrid）
func (h *MQMsgHandler) createBatchSetpointTask(dataList []model.CtrlReqData, reqInfo model.ReqInfoInterface) YKTask {
	if len(dataList) == 0 {
		return nil
	}

	taskInfo := h.createTaskInfo(model.Setpoint, reqInfo, h.RedisUtil.GetSetpointTimeout())
	// 批量同发（≥2 个点）统一给足 60 秒，避免数采逐点处理时整体超时
	if len(dataList) > 1 {
		taskInfo.Timeout = 60
	}
	// 批量同发固定走 BatchYKData，不设置 YKData，避免任务被当成单点重复下发
	taskInfo.BatchYKData = dataList
	taskInfo.BatchGroupID = dataList[0].BatchGroupID

	setpointTask := NewSetpointTask()
	setpointTask.SetMQTTProducer(h.MQProducer)
	setpointTask.SetRedisUtil(h.RedisUtil)
	setpointTask.SetTaskManager(h.TaskManager)
	setpointTask.SetPointLocker(h.YKPointLocker)
	setpointTask.SetTaskInfo(taskInfo)

	log.Printf("创建批量同发设点任务, 组ID=%s, 组内点数=%d, TaskID=%s",
		dataList[0].BatchGroupID, len(dataList), taskInfo.TaskID)
	return setpointTask
}

// sendToGWProxy 通过MQ将结果发送给网关代理服务,再由网关代理服务转发给界面
func (h *MQMsgHandler) sendToGWProxy(reqInfo model.ReqInfoInterface, result model.YKRspResult, reason string) {
	log.Printf("sendToGWProxy:result=%+v,reason=%s", result, reason)
	if reqInfo == nil {
		log.Printf("reqInfo is null! skip!")
		return
	}

	rspInfo := NewRspInfoFactory().CreateCtrlRspInfo(&model.CtrlReqInfo{
		ReqInfo: model.ReqInfo{
			Code:     reqInfo.GetCode(),
			Time:     reqInfo.GetTime(),
			UUID:     reqInfo.GetUUID(),
			Operator: reqInfo.GetOperator(),
			FaultID:  reqInfo.GetFaultID(), // 任务创建前的失败响应同样带回 faultId
		},
	}, &model.YKResultReason{
		YKResult: result,
		Reason:   reason,
	})

	// 发送结果到网关代理服务
	// 使用 MQTT 客户端的 Publish 方法发送响应
	err := h.MQProducer.Publish(conf.MqTopicControlRespond, rspInfo)
	if err != nil {
		log.Printf("发送结果到网关代理服务失败: %v", err)
		return
	}
}
