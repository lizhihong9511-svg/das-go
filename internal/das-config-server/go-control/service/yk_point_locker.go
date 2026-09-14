package service

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/util"
	"log"
	"time"
)

// YKPointLocker 遥控点锁定器: 用于遥控点锁定相关功能
type YKPointLocker struct {
	RedisUtil   *redis.Client
	TaskManager *YKTaskListManager
}

// NewYKPointLocker 创建新的遥控点锁定器
func NewYKPointLocker(redisUtil *redis.Client, taskManager *YKTaskListManager) *YKPointLocker {
	return &YKPointLocker{
		RedisUtil:   redisUtil,
		TaskManager: taskManager,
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
				return false, fmt.Errorf(msg)
			}
		} else {
			// 当前用户已被锁定执行其他操作
			msg := fmt.Sprintf("该控点已被用户 '%s' 预置成功,拒绝本次操作！", taskInfo.Operator)
			return false, fmt.Errorf(msg)
		}
	} else {
		// 不同用户
		msg := fmt.Sprintf("该控点已被用户 '%s' 锁定,请稍等！", ykLockInfo.Operator)
		return false, fmt.Errorf(msg)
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
			return true, fmt.Errorf(msg)
		}
	} else { // 不同操作人
		// 检查是否跳过用户检查
		skipUserCheck := ykCommonUtil.SkipAllUserCheck()
		if !skipUserCheck {
			// 获取当前用户和锁定用户的详细信息
			curUserInfo := taskInfo.UserInfo
			if curUserInfo.UserID == "" {
				msg := fmt.Sprintf("获取当前用户 '%s' 详细信息失败！请检查用户服务是否开启！", curOperator)
				return true, fmt.Errorf(msg)
			}

			// TODO: 获取锁定用户的详细信息
			// lockUserInfo := userRpcService.GetUserInfo(ykLockInfo.Token)
			lockUserInfo := &model.UserInfo{} // 模拟获取用户信息
			if lockUserInfo == nil {
				msg := fmt.Sprintf("获取锁定该点的用户 '%s' 详细信息失败！请检查用户服务是否开启！", ykLockInfo.Operator)
				return true, fmt.Errorf(msg)
			}

			// 比较当前用户与锁定该点的用户等级,如果当前用户等级更高,则将之前用户的锁定信息移除,以便当前用户进行锁定
			if curUserInfo.Level < lockUserInfo.Level {
				// 如果当前用户比锁定的用户等级更低,则返回提示信息"该点已经被XX用户锁定,不允许操作"
				msg := fmt.Sprintf("该点已经被用户 '%s' 锁定,不允许操作！", ykLockInfo.Operator)
				return true, fmt.Errorf(msg)
			} else {
				// 当前用户等级更高,则将之前用户的锁定信息移除,以便当前用户进行锁定
				err := locker.RedisUtil.Del(ykLockKey)
				if err != nil {
					log.Printf("移除锁定信息失败: %v", err)
				}
			}
		} else {
			// 如果当前用户比锁定的用户等级更低,则返回提示信息"该点已经被XX用户锁定,不允许操作"
			msg := fmt.Sprintf("该点已经被用户 '%s' 锁定,不允许操作！", ykLockInfo.Operator)
			return true, fmt.Errorf(msg)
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

	err := locker.RedisUtil.SetYKLockInfo(ykLockKey, curLockInfo, time.Duration(taskInfo.Timeout))
	if err != nil {
		log.Printf("锁定遥控点失败！原因：锁定信息写入内存库失败！ 点唯一标识(mrid)=%s,键值(ykLockKey)=%s,锁定信息【任务号=%s,进程号=%d】",
			mrid, curLockInfo.TaskID, curLockInfo.ProcessID)
		return false, err
	}

	// 设置任务的锁定信息
	task.SetLockInfo(*curLockInfo)

	log.Printf("锁定遥控点成功! 点唯一标识(mrid)=%s,键值(ykLockKey)=%s,锁定信息【任务号=%s,进程号=%d,超时时间=%d】",
		mrid, ykLockKey, curLockInfo.TaskID, curLockInfo.ProcessID, curLockInfo.Timeout)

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
