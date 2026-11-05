package service

import (
	"errors"
	"fmt"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/util"
	"log"
	"time"
)

// ErrYKPointAlreadyLocked 遥控点已被其他任务锁定。
var ErrYKPointAlreadyLocked = errors.New("遥控点已被其他任务锁定")

// YKPointLocker 遥控点锁定器: 用于遥控点锁定相关功能
type YKPointLocker struct {
	RedisUtil      *redis.Client
	TaskManager    *YKTaskListManager
	UserRpcService UserRpcService
}

// NewYKPointLocker 创建新的遥控点锁定器
func NewYKPointLocker(redisUtil *redis.Client, taskManager *YKTaskListManager, userRpcService UserRpcService) *YKPointLocker {
	if userRpcService == nil {
		// 防御:UserRpcService 不可为 nil——锁竞争分支需调用 GetUserInfo。注入默认实现,
		// 行为保持与之前一致(开发期兼容模式);生产环境应注入严格模式实现。
		userRpcService = NewUserRpcServiceImpl()
	}
	return &YKPointLocker{
		RedisUtil:      redisUtil,
		TaskManager:    taskManager,
		UserRpcService: userRpcService,
	}
}

// GetYKLockInfo 获取指定遥控点的锁定信息
func (locker *YKPointLocker) GetYKLockInfo(mrid string) (*model.YKLockInfo, error) {
	log.Printf("getYKLockInfo: mrid =%s", mrid)

	// 根据mrid查找该点的锁定信息,存在则说明该点已被锁定
	ykCommonUtil := util.NewYKCommonUtil()
	ykLockKey := ykCommonUtil.GetYkLockKey(mrid)

	hasKey, err := locker.RedisUtil.HasKey(ykLockKey)
	if err != nil {
		return nil, err
	}

	if !hasKey {
		// 未找到该遥控点的锁定信息
		return nil, nil
	}

	ykLockInfo, err := locker.RedisUtil.GetYKLockInfo(ykLockKey)
	if err != nil {
		// 未获取到锁定信息,表示未被锁定
		return nil, nil
	}

	return ykLockInfo, nil
}

// CheckIfCompletedYKSelect 检查是否已经完成了遥控预置操作
func (locker *YKPointLocker) CheckIfCompletedYKSelect(task YKTask, ykLockInfo *model.YKLockInfo) (bool, error) {
	log.Printf("checkIfCompletedYKSelect: task =%+v, ykLockInfo=%+v", task, ykLockInfo)

	// 判断当前用户与锁定的用户是否同一个人？
	ykCommonUtil := util.NewYKCommonUtil()
	ykOper := ykCommonUtil.GetOperateTypeDesc(ykLockInfo.YKType)
	taskInfo := task.GetTaskInfo()
	curOperator := taskInfo.Operator

	if ykLockInfo.Operator == curOperator {
		// 如果是同一人,且当前锁定信息为遥控预置操作,且运行状态为已完成,则说明已经完成了遥信预置
		if ykLockInfo.YKType == 1 { // 对应Java中的 ControlConstant.CtrlType.Select.getValue()
			// 从任务列表中查询遥控预置任务是否已完成,如果已经完成则说明可以进行下一步的遥控执行操作,否则给界面报价 '用户正在执行预置操作,还未完成,请稍等！'
			runStatus := locker.TaskManager.GetYKTaskRunStatusByTaskId(ykLockInfo.TaskID)
			if runStatus == model.YKTaskRunStatusEnd { // 对应Java中的 End 状态
				// 将之前的【遥控预置】任务移除掉
				locker.TaskManager.RemoveYKTaskByTaskId(ykLockInfo.TaskID)
				return true, nil
			} else {
				msg := fmt.Sprintf("当前用户 '%s' 正在执行 %s 操作,还未完成,请稍等！", taskInfo.Operator, ykOper)
				return false, fmt.Errorf("%s", msg) // (#17) 非常量格式串
			}
		} else {
			// 当前用户已被锁定执行其他操作
			msg := fmt.Sprintf("该控点已被用户 '%s' 预置成功,拒绝本次操作！", taskInfo.Operator)
			return false, fmt.Errorf("%s", msg) // (#17) 非常量格式串
		}
	} else {
		// 不同用户
		msg := fmt.Sprintf("该控点已被用户 '%s' 锁定,请稍等！", ykLockInfo.Operator)
		return false, fmt.Errorf("%s", msg) // (#17) 非常量格式串
	}
}

// CheckIfPointIsLock 检查该遥控任务下遥控点是否被其他用户锁定
func (locker *YKPointLocker) CheckIfPointIsLock(task YKTask) (bool, error) {
	taskInfo := task.GetTaskInfo()
	return locker.CheckPointIsLockByMRID(task, taskInfo.YKData.MRID, taskInfo.YKData.Type)
}

// CheckPointIsLockByMRID 检查指定遥控点是否被其他用户锁定
// 批量同发任务的 TaskInfo.YKData 为空，真实遥控点存放在 BatchYKData 中，
// 因此必须由调用方逐点传入 mrid/dataType 进行校验。
func (locker *YKPointLocker) CheckPointIsLockByMRID(task YKTask, mrid string, dataType int) (bool, error) {
	log.Printf("checkIfPointIsLock: task=%+v, mrid=%s", task, mrid)

	// 根据mrid查找该点的锁定信息,存在则说明该点已被锁定
	taskInfo := task.GetTaskInfo()

	ykCommonUtil := util.NewYKCommonUtil()
	ykLockKey := ykCommonUtil.GetYkLockKey(mrid)

	hasKey, err := locker.RedisUtil.HasKey(ykLockKey)
	if err != nil {
		return false, err
	}

	if !hasKey {
		// 未找到该遥控点的锁定信息
		return false, nil
	}

	ykLockInfo, err := locker.RedisUtil.GetYKLockInfo(ykLockKey)
	if err != nil || ykLockInfo == nil {
		// 未获取到锁定信息,表示未被锁定
		return false, nil
	}

	ykOper := ykCommonUtil.GetOperateTypeDesc(ykLockInfo.YKType)

	// 判断当前用户与锁定的用户是否同一个人？
	curOperator := taskInfo.Operator
	if ykLockInfo.Operator == curOperator { // 同一操作人
		if dataType != 0 { // 对应Java中的 ControlConstant.CtrlType.Cancel.getValue()
			// 如果是同一人,则返回提示信息"正在执行XX操作,请勿重复执行"
			msg := fmt.Sprintf("当前用户 '%s' 正在执行 %s 操作,请稍等！", taskInfo.Operator, ykOper)
			return true, fmt.Errorf("%s", msg) // (#17) 非常量格式串:msg 含 % 时输出错乱
		}
	} else { // 不同操作人
		// 检查是否跳过用户检查
		skipUserCheck := ykCommonUtil.SkipAllUserCheck()
		if !skipUserCheck {
			// 获取当前用户和锁定用户的详细信息
			curUserInfo := taskInfo.UserInfo
			if curUserInfo.UserID == "" {
				msg := fmt.Sprintf("获取当前用户 '%s' 详细信息失败！请检查用户服务是否开启！", curOperator)
				return true, fmt.Errorf("%s", msg) // (#17) 非常量格式串:msg 含 % 时输出错乱
			}

			// 获取锁定该点的用户等级
			// 当前 userRpcService 只校验 token 非空,能拿到用户则比较 Level;
			// 拿不到(返回 nil)时**默认拒绝挤锁**,而不是用空 UserInfo (Level=0)
			// 让当前用户"看起来更高",从而挤掉他人锁
			lockUserInfo := locker.UserRpcService.GetUserInfo(ykLockInfo.Token)
			if lockUserInfo == nil {
				msg := fmt.Sprintf("获取锁定该点的用户 '%s' 详细信息失败！拒绝跨用户挤锁！请检查用户服务是否开启或等待真实 RPC 接入！", ykLockInfo.Operator)
				log.Printf("[锁竞争-拒绝] %s, mrid=%s, lockedBy=%s, currentUser=%s",
					msg, mrid, ykLockInfo.Operator, curOperator)
				return true, fmt.Errorf("%s", msg) // (#17) 非常量格式串:msg 含 % 时输出错乱
			}

			// 比较当前用户与锁定该点的用户等级,如果当前用户等级更高,则将之前用户的锁定信息移除,以便当前用户进行锁定
			if curUserInfo.Level < lockUserInfo.Level {
				// 如果当前用户比锁定的用户等级更低,则返回提示信息"该点已经被XX用户锁定,不允许操作"
				msg := fmt.Sprintf("该点已经被用户 '%s' 锁定,不允许操作！", ykLockInfo.Operator)
				return true, fmt.Errorf("%s", msg) // (#17) 非常量格式串:msg 含 % 时输出错乱
			} else if curUserInfo.Level == lockUserInfo.Level {
				// 同等级不允许挤锁——只有严格更高的等级才能抢占（H1 报告核心修复点）
				msg := fmt.Sprintf("该点已被用户 '%s' 锁定,同等级用户不允许挤锁！", ykLockInfo.Operator)
				log.Printf("[锁竞争-拒绝] %s, mrid=%s, lockedBy=%s(level=%d), currentUser=%s(level=%d)",
					msg, mrid, ykLockInfo.Operator, lockUserInfo.Level, curOperator, curUserInfo.Level)
				return true, fmt.Errorf("%s", msg) // (#17) 非常量格式串:msg 含 % 时输出错乱
			} else {
				// 当前用户等级严格更高,才允许将之前用户的锁定信息移除,以便当前用户进行锁定
				log.Printf("[锁竞争-允许抢占] 严格更高等级用户挤掉低等级用户的锁。mrid=%s, lockedBy=%s(level=%d), currentUser=%s(level=%d)",
					mrid, ykLockInfo.Operator, lockUserInfo.Level, curOperator, curUserInfo.Level)
				err := locker.RedisUtil.Del(ykLockKey)
				if err != nil {
					// 失败日志补上 ykLockKey 参数,便于排障定位失败的是哪把锁
					log.Printf("移除锁定信息失败: key=%s, err=%v", ykLockKey, err)
				}
			}
		} else {
			// 如果当前用户比锁定的用户等级更低,则返回提示信息"该点已经被XX用户锁定,不允许操作"
			msg := fmt.Sprintf("该点已经被用户 '%s' 锁定,不允许操作！", ykLockInfo.Operator)
			return true, fmt.Errorf("%s", msg) // (#17) 非常量格式串:msg 含 % 时输出错乱
		}
	}

	return false, nil
}

// LockPoint 锁定点
func (locker *YKPointLocker) LockPoint(task YKTask) (bool, error) {
	return locker.LockPointByMRID(task, task.GetTaskInfo().YKData.MRID)
}

// LockPointByMRID 锁定指定遥控点
// 批量同发任务的 TaskInfo.YKData 为空，必须由调用方逐点传入 mrid 进行锁定。
//   - 底层调用 SetYKLockInfoIfAbsent(Redis SET NX EX),将"检查 + 设置 + 过期"合并为单条原子命令,
//     彻底消除两步调用之间的 TOCTOU 窗口
func (locker *YKPointLocker) LockPointByMRID(task YKTask, mrid string) (bool, error) {
	log.Printf("lockPoint: task=%+v, mrid=%s", task, mrid)

	taskInfo := task.GetTaskInfo()

	ykCommonUtil := util.NewYKCommonUtil()
	ykLockKey := ykCommonUtil.GetYkLockKey(mrid)

	curLockInfo := &model.YKLockInfo{
		MRID:      mrid,
		Operator:  taskInfo.Operator,
		Token:     taskInfo.Token,
		YKType:    int(taskInfo.YKType), // 转换为整型
		Timeout:   taskInfo.Timeout,
		ProcessID: ykCommonUtil.GetProcessId(),
		TaskID:    taskInfo.TaskID,
	}

	// 原子 NX 加锁。acquired=false 表示锁已存在(被他人持有),必须返回失败让调用方按业务规则处理
	acquired, err := locker.RedisUtil.SetYKLockInfoIfAbsent(ykLockKey, curLockInfo, taskInfo.Timeout)
	if err != nil {
		// Redis 错误（网络/序列化等）:fail-closed,不允许"假装加锁成功"
		log.Printf("锁定遥控点失败！原因：原子加锁写入内存库失败！ 点唯一标识(mrid)=%s,键值(ykLockKey)=%s,锁定信息【任务号=%s,进程号=%d】",
			mrid, ykLockKey, curLockInfo.TaskID, curLockInfo.ProcessID)
		return false, err
	}
	if !acquired {
		// 锁已被他人持有:不再尝试覆盖,返回明确的"已被锁定"信号让调用方做业务处理
		log.Printf("锁定遥控点失败！原因：该点已被其他任务锁定(NX 语义命中)。点唯一标识(mrid)=%s,键值(ykLockKey)=%s,当前任务【任务号=%s,进程号=%d,操作人=%s】",
			mrid, ykLockKey, curLockInfo.TaskID, curLockInfo.ProcessID, taskInfo.Operator)
		return false, ErrYKPointAlreadyLocked
	}

	// 设置任务的锁定信息
	task.SetLockInfo(*curLockInfo)

	log.Printf("锁定遥控点成功! 点唯一标识(mrid)=%s,键值(ykLockKey)=%s,锁定信息【任务号=%s,进程号=%d,超时时间=%d】",
		mrid, ykLockKey, curLockInfo.TaskID, curLockInfo.ProcessID, curLockInfo.Timeout)

	return true, nil
}

// RewriteLockForExecute (#9) 将指定点的"遥控预置锁"原子改写为执行锁。
// 锁归属校验(属于 expectSelectTaskID 且类型为预置)与执行锁写入在同一 Lua 脚本内完成,
// 替代旧的"DelLockInfo + 重新 LockPointByMRID"两步操作——预置锁删除后、执行锁写入前,
// 第三方可抢锁,存在 TOCTOU 窗口。
//   - true, nil  : 改写成功,任务锁信息已更新为执行锁
//   - false, nil : 当前锁不属于该预置任务(已过期/被抢占/类型不符),调用方按校验失败处理
//   - false, err : Redis 错误,调用方应 fail-closed
func (locker *YKPointLocker) RewriteLockForExecute(task YKTask, mrid string, expectSelectTaskID string) (bool, error) {
	taskInfo := task.GetTaskInfo()

	ykCommonUtil := util.NewYKCommonUtil()
	ykLockKey := ykCommonUtil.GetYkLockKey(mrid)

	newLockInfo := &model.YKLockInfo{
		MRID:      mrid,
		Operator:  taskInfo.Operator,
		Token:     taskInfo.Token,
		YKType:    int(taskInfo.YKType),
		Timeout:   taskInfo.Timeout,
		ProcessID: ykCommonUtil.GetProcessId(),
		TaskID:    taskInfo.TaskID,
	}

	rewritten, err := locker.RedisUtil.RewriteYKLockAsExecute(ykLockKey, expectSelectTaskID, int(model.Select), newLockInfo, taskInfo.Timeout)
	if err != nil {
		log.Printf("原子改写预置锁为执行锁失败(Redis错误)! mrid=%s, ykLockKey=%s, expectSelectTaskID=%s, newTaskID=%s, err=%v",
			mrid, ykLockKey, expectSelectTaskID, newLockInfo.TaskID, err)
		return false, err
	}
	if !rewritten {
		log.Printf("原子改写预置锁未生效(锁不属于该预置任务或已消失)! mrid=%s, ykLockKey=%s, expectSelectTaskID=%s, newTaskID=%s",
			mrid, ykLockKey, expectSelectTaskID, newLockInfo.TaskID)
		return false, nil
	}

	task.SetLockInfo(*newLockInfo)

	log.Printf("原子改写预置锁为执行锁成功! mrid=%s, ykLockKey=%s, expectSelectTaskID=%s, newTaskID=%s",
		mrid, ykLockKey, expectSelectTaskID, newLockInfo.TaskID)
	return true, nil
}

// DelLockInfo 删除指定遥控点的锁定信息
// 保持同步执行，确保"任务返回前锁已删除"的强保证；
// 在删除后增加校验与重试，提高 Redis 瞬时异常下的删除可靠性。
func (locker *YKPointLocker) DelLockInfo(mrid string) {
	if mrid == "" {
		return
	}
	ykCommonUtil := util.NewYKCommonUtil()
	ykLockKey := ykCommonUtil.GetYkLockKey(mrid)

	const maxRetry = 3
	const retryInterval = 50 * time.Millisecond

	for i := 0; i < maxRetry; i++ {
		err := locker.RedisUtil.Del(ykLockKey)
		if err != nil {
			log.Printf("删除遥控点锁定信息失败! mrid=%s, err=%v, 第%d次", mrid, err, i+1)
			time.Sleep(retryInterval)
			continue
		}

		// 删除后校验：确认锁确实已不存在
		hasKey, chkErr := locker.RedisUtil.HasKey(ykLockKey)
		if chkErr != nil {
			log.Printf("校验遥控点锁定信息删除状态失败! mrid=%s, err=%v, 第%d次", mrid, chkErr, i+1)
			time.Sleep(retryInterval)
			continue
		}
		if !hasKey {
			log.Printf("删除遥控点锁定信息成功! mrid=%s", mrid)
			return
		}
		log.Printf("删除遥控点锁定信息后仍检测到残留! mrid=%s, 第%d次, 准备重试", mrid, i+1)
		time.Sleep(retryInterval)
	}

	log.Printf("删除遥控点锁定信息最终失败! mrid=%s, 已重试%d次, 锁将依赖TTL自动过期", mrid, maxRetry)
}

// ResetLockInfoTimeout 重新设置遥控预置锁定信息的超时时间。
// 预置成功后需要给用户留出充足时间在界面点击"执行",因此将锁的 TTL 刷新为 YkSelectNextStepMaxWaitTime(30秒)。
// 若 key 已不存在(例如 TTL 刚好到期被清除),则重新写入锁定信息并设置超时,保证后续执行操作仍能校验到预置记录。
// 对应 Java: YKPointLocker.resetLockInfoTimeout
func (locker *YKPointLocker) ResetLockInfoTimeout(lockInfo *model.YKLockInfo) bool {
	if lockInfo == nil || lockInfo.MRID == "" {
		log.Printf("重新设置锁定信息超时时间失败！原因：lockInfo 为空或 MRID 为空")
		return false
	}
	mrid := lockInfo.MRID
	ykCommonUtil := util.NewYKCommonUtil()
	ykLockKey := ykCommonUtil.GetYkLockKey(mrid)
	timeout := conf.YkSelectNextStepMaxWaitTime

	hasKey, err := locker.RedisUtil.HasKey(ykLockKey)
	if err != nil {
		log.Printf("重新设置锁定信息超时时间失败！检查键存在性失败: key=%s, err=%v", ykLockKey, err)
		return false
	}

	if hasKey {
		if err := locker.RedisUtil.Expire(ykLockKey, timeout); err != nil {
			log.Printf("重新设置锁定信息超时时间失败！Expire 失败: key=%s, timeout=%d, err=%v", ykLockKey, timeout, err)
			return false
		}
		log.Printf("重新设置锁定信息 '%s' 的超时时间为 %d 秒！mrid=%s", ykLockKey, timeout, mrid)
		return true
	}

	// key 已不存在,重新写入锁定信息并设置超时
	if err := locker.RedisUtil.SetYKLockInfo(ykLockKey, lockInfo, timeout); err != nil {
		log.Printf("重新设置锁定信息超时时间失败！写内存库失败: key=%s, timeout=%d, lockInfo=%+v, err=%v", ykLockKey, timeout, lockInfo, err)
		return false
	}
	log.Printf("锁定信息已不存在,重新写入并设置超时: key=%s, timeout=%d, mrid=%s", ykLockKey, timeout, mrid)
	return true
}
