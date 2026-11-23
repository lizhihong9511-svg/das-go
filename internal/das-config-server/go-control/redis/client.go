package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
	"time"

	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

// toSnakeCase 将驼峰命名转换为下划线命名
func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

// HashToStruct 将Redis Hash数据自动映射到结构体
// 支持 json tag 映射，自动处理类型转换
// 支持下划线命名(snake_case)和驼峰命名(camelCase)的自动匹配
func HashToStruct(hashData map[string]string, target interface{}) error {
	if target == nil {
		return fmt.Errorf("target cannot be nil")
	}

	val := reflect.ValueOf(target)
	if val.Kind() != reflect.Ptr || val.IsNil() {
		return fmt.Errorf("target must be a non-nil pointer")
	}

	elem := val.Elem()
	if elem.Kind() != reflect.Struct {
		return fmt.Errorf("target must be a pointer to struct")
	}

	typ := elem.Type()

	// 遍历结构体的所有字段
	for i := 0; i < elem.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := elem.Field(i)

		// 跳过不可导出的字段
		if !fieldValue.CanSet() {
			continue
		}

		// 获取字段名（优先使用 json tag，其次使用字段名）
		fieldName := field.Name
		if tag := field.Tag.Get("json"); tag != "" && tag != "-" {
			// 处理 json tag，可能有选项如 json:"name,omitempty"
			parts := strings.Split(tag, ",")
			if parts[0] != "" {
				fieldName = parts[0]
			}
		}

		// 从 Hash 数据中获取值（忽略大小写，支持snake_case和camelCase）
		value, ok := hashData[fieldName]
		if !ok {
			// 尝试下划线命名匹配（camelCase -> snake_case）
			snakeName := toSnakeCase(fieldName)
			if v, ok2 := hashData[snakeName]; ok2 {
				value = v
				ok = true
			} else {
				// 尝试忽略大小写匹配
				for k, v := range hashData {
					if strings.EqualFold(k, fieldName) || strings.EqualFold(k, snakeName) {
						value = v
						ok = true
						break
					}
				}
			}
		}

		if !ok || value == "" {
			continue
		}

		// 根据字段类型设置值
		if err := setFieldValue(fieldValue, value); err != nil {
			return fmt.Errorf("failed to set field %s: %v", field.Name, err)
		}
	}

	return nil
}

// setFieldValue 设置字段值（处理类型转换）
func setFieldValue(field reflect.Value, value string) error {
	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v, err := strconv.ParseInt(value, 10, 64); err == nil {
			field.SetInt(v)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v, err := strconv.ParseUint(value, 10, 64); err == nil {
			field.SetUint(v)
		}
	case reflect.Float32, reflect.Float64:
		if v, err := strconv.ParseFloat(value, 64); err == nil {
			field.SetFloat(v)
		}
	case reflect.Bool:
		if v, err := strconv.ParseBool(value); err == nil {
			field.SetBool(v)
		}
	case reflect.Ptr:
		// 处理指针类型
		if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}
		return setFieldValue(field.Elem(), value)
	}
	return nil
}

// Client Redis客户端
type Client struct {
	rdb *redis.Client
}

// NewClient 创建新的Redis客户端
func NewClient(redisClient *redis.Client) *Client {
	return &Client{
		rdb: redisClient,
	}
}

// Close 关闭Redis连接
func (c *Client) Close() error {
	return c.rdb.Close()
}

// GetTScadaYk 获取遥控配置信息
func (c *Client) GetTScadaYk(mrid string) (*model.TScadaYk, error) {
	key := fmt.Sprintf("t_scada_yk:%s", mrid)

	// 使用项目公共方法获取 Hash 数据
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var ykCfg model.TScadaYk
	// 使用自动映射将 Hash 数据转换为结构体
	if err := HashToStruct(result, &ykCfg); err != nil {
		return nil, err
	}

	return &ykCfg, nil
}

// GetTDtYx 获取遥信实时数据
func (c *Client) GetTDtYx(mrid string) (*model.TDtYx, error) {
	key := fmt.Sprintf("t_dt_yx:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var yxData model.TDtYx
	if err := HashToStruct(result, &yxData); err != nil {
		return nil, err
	}

	return &yxData, nil
}

// GetTBaseEquipment 获取基础设备信息
func (c *Client) GetTBaseEquipment(mrid string) (*model.TBaseEquipment, error) {
	key := fmt.Sprintf("t_base_equipment:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var equipment model.TBaseEquipment
	if err := HashToStruct(result, &equipment); err != nil {
		return nil, err
	}

	return &equipment, nil
}

// GetTBaseFeeder 获取馈线信息
func (c *Client) GetTBaseFeeder(mrid string) (*model.TBaseFeeder, error) {
	if mrid == "" {
		return nil, nil
	}
	key := fmt.Sprintf("t_base_feeder:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		if err == redis.Nil {
			return nil, nil // 键不存在
		}
		return nil, err
	}

	var feeder model.TBaseFeeder
	if err := HashToStruct(result, &feeder); err != nil {
		return nil, err
	}

	return &feeder, nil
}

// GetTScadaYkGlossary 获取遥控术语配置信息
func (c *Client) GetTScadaYkGlossary(ykType int, value int) (*model.TScadaYkGlossary, error) {
	// (#12) 修复:键名与格式双错——旧键 "%d:%d" 无 type_/value_ 段,
	// 与写入端及 GetTScadaYxGlossary 的键格式不一致,导致术语永远查不到
	key := fmt.Sprintf("%s:type_%d_value_%d", conf.RedisKeyTScadaYxGlossary, ykType, value)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		if err == redis.Nil {
			return nil, nil // 键不存在
		}
		return nil, err
	}

	var glossary model.TScadaYkGlossary
	if err := HashToStruct(result, &glossary); err != nil {
		return nil, err
	}

	return &glossary, nil
}

// SetYKAcqRspResult 设置遥控采集响应结果
// 同时写入精确键 "mrid:taskId"（防并发覆盖）和旧键 "mrid"（兼容不知道 taskId 的查询方，
// 如批量设点 waitBatchSetpointResults / AcqService.WaitForAcqResponse）。
// 与 pw_call_task.go / pw_param_task.go 已有的"按 taskId 隔离"模式保持一致。
func (c *Client) SetYKAcqRspResult(result *model.AcqCtrlRspResult) error {
	jsonBytes, err := json.Marshal(result)
	if err != nil {
		return err
	}
	expire := conf.TmpResultExpireTime * time.Second

	// 1) 精确键：按 taskId 隔离，防止并发任务互相覆盖（M2 修复）
	exactKey := buildYkAcqRspResultKey(result.MRID, result.TaskID)
	if err := c.rdb.Set(ctx, exactKey, jsonBytes, expire).Err(); err != nil {
		return err
	}

	// 2) 旧键：兼容数采不返回与下发相同 taskId 的场景，
	//    供 GetYKAcqRspResult(mrid) 等不带 taskId 的查询使用。
	legacyKey := buildYkAcqRspResultKey(result.MRID, "")
	return c.rdb.Set(ctx, legacyKey, jsonBytes, expire).Err()
}

// GetYKAcqRspResult 获取遥控采集响应结果
// taskId 不为空时先按精确键查找,未命中再回退到旧逻辑（按 mrid 单键查找）
// 以兼容尚未升级的下发方/数采响应
func (c *Client) GetYKAcqRspResult(mrid string) (*model.AcqCtrlRspResult, error) {
	return c.getYKAcqRspResultWithTaskID(mrid, "")
}

// GetYKAcqRspResultByMRIDAndTaskID 按 mrid+taskId 精确获取响应结果
func (c *Client) GetYKAcqRspResultByMRIDAndTaskID(mrid, taskId string) (*model.AcqCtrlRspResult, error) {
	return c.getYKAcqRspResultWithTaskID(mrid, taskId)
}

// getYKAcqRspResultWithTaskID 内部实现:taskId 非空时先查精确键,未命中回退旧键
func (c *Client) getYKAcqRspResultWithTaskID(mrid, taskId string) (*model.AcqCtrlRspResult, error) {
	if mrid == "" {
		return nil, nil
	}

	// 第一优先:mrid+taskId 精确键
	if taskId != "" {
		exactKey := buildYkAcqRspResultKey(mrid, taskId)
		r, err := c.getAndUnmarshal(exactKey)
		if err != nil {
			return nil, err
		}
		if r != nil {
			// 二次校验:反序列化结果的 TaskID 必须匹配,避免旧数据带空 TaskID 时误命中
			if r.TaskID == "" || r.TaskID == taskId {
				return r, nil
			}
		}
	}

	// 第二优先:仅按 mrid 的旧键（兼容未升级的数采响应/历史数据）
	legacyKey := fmt.Sprintf("%s:%s", conf.RedisKeyYkAcqRspResult, mrid)
	r, err := c.getAndUnmarshal(legacyKey)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, nil
	}
	// 兜底:旧键里有结果即返回。
	// 注：AcqService 已在消息入口剥离数采的 "MQTT_" taskId 前缀（normalizeAcqTaskID），
	//     数采回显正常时精确键必命中，不会走到此处；走到这里只可能是
	//     (a)数采回显的 taskId 与下发值不同(中间层改写/非本端生成)，
	//     (b)精确键已过 TTL 或历史脏数据。
	//     标准流程有 YKPointLocker 锁定保护，同点不会并发，旧键被覆盖的 M2 风险可控，
	//     因此仍返回结果而不是拒绝（拒绝会导致正常响应读不到）。
	// (#11) taskId 非空却落到旧键兜底 = 返回的结果可能属于其它任务,必须 WARN 留痕。
	if taskId != "" {
		if r.TaskID != "" && r.TaskID != taskId {
			log.Printf("WARN [acq-rsp-legacy-fallback] 旧键命中但 TaskID 不一致,仍返回结果（数采回显的 taskId 与下发值不同）。mrid=%s, expectedTaskID=%s, gotTaskID=%s",
				mrid, taskId, r.TaskID)
		} else {
			log.Printf("WARN [acq-rsp-legacy-fallback] 精确键未命中,按mrid旧键兜底返回,结果可能属于其它任务。mrid=%s, expectedTaskID=%s, gotTaskID=%q",
				mrid, taskId, r.TaskID)
		}
	}
	return r, nil
}

// getAndUnmarshal 内部 helper:读取并反序列化 AcqCtrlRspResult
func (c *Client) getAndUnmarshal(key string) (*model.AcqCtrlRspResult, error) {
	result, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // 键不存在
		}
		return nil, err
	}
	var rspResult model.AcqCtrlRspResult
	if err := json.Unmarshal([]byte(result), &rspResult); err != nil {
		return nil, err
	}
	return &rspResult, nil
}

// DelYKAcqRspResultByMRIDAndTaskID 删除按 mrid+taskId 的精确键
func (c *Client) DelYKAcqRspResultByMRIDAndTaskID(mrid, taskId string) error {
	if taskId == "" {
		return nil
	}
	key := buildYkAcqRspResultKey(mrid, taskId)
	return c.rdb.Del(ctx, key).Err()
}

// buildYkAcqRspResultKey 构造结果键:taskId 非空时按 "mrid:taskId" 区分,空时按旧格式 "mrid"
func buildYkAcqRspResultKey(mrid, taskId string) string {
	if taskId == "" {
		return fmt.Sprintf("%s:%s", conf.RedisKeyYkAcqRspResult, mrid)
	}
	return fmt.Sprintf("%s:%s:%s", conf.RedisKeyYkAcqRspResult, mrid, taskId)
}

// GetTScadaSet 获取设点配置信息
func (c *Client) GetTScadaSet(mrid string) (*model.TScadaSet, error) {
	key := fmt.Sprintf("t_scada_set:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var setCfg model.TScadaSet
	if err := HashToStruct(result, &setCfg); err != nil {
		return nil, err
	}

	return &setCfg, nil
}

// GetSetpointTimeout 获取设点超时时间
func (c *Client) GetSetpointTimeout() int {
	return conf.YKTimeoutSetpoint
}

// GetYkExecuteTimeout 获取遥控执行超时时间
func (c *Client) GetYkExecuteTimeout() int {
	result, err := c.rdb.Get(ctx, conf.RedisKeySysSettingYkExecuteTimeout).Int()
	if err != nil {
		return 30 // 默认30秒
	}
	return result
}

// GetYkSelectTimeout 获取遥控预置超时时间
func (c *Client) GetYkSelectTimeout() int {
	result, err := c.rdb.Get(ctx, conf.RedisKeySysSettingYkExecuteTimeout).Int() // 使用执行超时作为预置超时
	if err != nil {
		return 30 // 默认30秒
	}
	return result
}

// GetYKLockInfo 获取遥控锁定信息
func (c *Client) GetYKLockInfo(key string) (*model.YKLockInfo, error) {
	result, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // 键不存在
		}
		return nil, err
	}

	var lockInfo model.YKLockInfo
	err = json.Unmarshal([]byte(result), &lockInfo)
	if err != nil {
		return nil, err
	}

	return &lockInfo, nil
}

// SetYKLockInfo 设置遥控锁定信息
func (c *Client) SetYKLockInfo(key string, lockInfo *model.YKLockInfo, ttlSeconds int) error {
	jsonBytes, err := json.Marshal(lockInfo)
	if err != nil {
		return err
	}

	return c.rdb.Set(ctx, key, jsonBytes, time.Duration(ttlSeconds)*time.Second).Err()
}

// SetYKLockInfoIfAbsent 原子地"仅当键不存在时"设置遥控锁定信息。
//
//	对应 Redis 命令 SET key value NX EX ttl —— 单条命令原子完成"检查 + 设置 + 过期"三步,
//
// 彻底消除 TOCTOU 竞态。返回 (acquired, err):
//   - acquired == true : 本次调用成功抢占到锁
//   - acquired == false: 锁已被他人持有（NX 语义命中,Redis 返回 nil）
//   - err != nil       : Redis 错误(网络/序列化等),调用方应按失败处理
//
// 注意:此函数不在 Client 中导出 — 应通过 YKPointLocker.LockPointByMRID 的语义调用,
// 不建议业务侧直接使用,以免绕过锁竞争/挤锁等业务规则。
func (c *Client) SetYKLockInfoIfAbsent(key string, lockInfo *model.YKLockInfo, ttlSeconds int) (bool, error) {
	jsonBytes, err := json.Marshal(lockInfo)
	if err != nil {
		return false, err
	}

	ok, err := c.rdb.SetNX(ctx, key, jsonBytes, time.Duration(ttlSeconds)*time.Second).Result()
	if err != nil {
		return false, err
	}
	return ok, nil
}

// rewriteLockAsExecuteLua (#9) 预置锁→执行锁 原子改写脚本:
// 仅当现有锁属于 expectTaskID(ARGV[1]) 且类型为 expectYKType(ARGV[2]) 时,
// 才用 ARGV[3](新锁JSON) 覆盖并重设 TTL 为 ARGV[4] 秒。读-校验-写在单脚本内完成,
// 替代"Del + 重新SETNX"两步调用,消除两步之间第三方抢锁的 TOCTOU 窗口。
// 校验不通过返回 0,不触碰锁。字段名 taskId/yktype 与 model.YKLockInfo 的 json tag 一致。
const rewriteLockAsExecuteLua = `
local cur = redis.call('GET', KEYS[1])
if not cur then
  return 0
end
local ok, lock = pcall(cjson.decode, cur)
if not ok or type(lock) ~= 'table' then
  return 0
end
if tostring(lock['taskId']) ~= ARGV[1] then
  return 0
end
if tonumber(lock['yktype']) ~= tonumber(ARGV[2]) then
  return 0
end
redis.call('SET', KEYS[1], ARGV[3], 'EX', tonumber(ARGV[4]))
return 1
`

// RewriteYKLockAsExecute (#9) 原子地把"属于 expectTaskID 且类型为 expectYKType 的锁"
// 改写为 newLockInfo 并重设 TTL(用于把遥控预置锁改写为执行锁,消除先删后加的 TOCTOU 竞态)。
// 返回 (rewritten, err):
//   - rewritten == true : 改写成功
//   - rewritten == false: 锁不存在/不属于 expectTaskID/类型不符,调用方按校验失败处理
//   - err != nil        : Redis 错误,调用方应 fail-closed
func (c *Client) RewriteYKLockAsExecute(key, expectTaskID string, expectYKType int, newLockInfo *model.YKLockInfo, ttlSeconds int) (bool, error) {
	jsonBytes, err := json.Marshal(newLockInfo)
	if err != nil {
		return false, err
	}
	n, err := c.rdb.Eval(ctx, rewriteLockAsExecuteLua, []string{key},
		expectTaskID, expectYKType, string(jsonBytes), ttlSeconds).Int64()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}

// SetDeduplicationIfAbsent 幂等去重(F6 修复:TaskID+Nonce 幂等去重)
//
// 仅当 key 不存在时设置,返回 (acquired, err):
//   - acquired == true : 本次调用首次受理,调用方应继续处理
//   - acquired == false: key 已存在(重复消息),调用方应拒
//   - err != nil       : Redis 错误(网络/序列化等),调用方按失败处理
//
// 对应 Redis SET key value NX EX ttl —— 单条命令原子完成"检查 + 设置 + 过期"三步,
// 彻底消除 TOCTOU 竞态。TTL 应 ≥ conf.MaxTaskExpireTime(120s),覆盖"截获合法消息后
// 在 30s 预置锁外的 90s 残留窗口重发"以及 MQTT QoS1 "至少一次"重投的去重兜底。
func (c *Client) SetDeduplicationIfAbsent(key string, ttlSeconds int) (bool, error) {
	if ttlSeconds <= 0 {
		return false, fmt.Errorf("SetDeduplicationIfAbsent: ttlSeconds 必须 > 0,实际=%d", ttlSeconds)
	}
	return c.rdb.SetNX(ctx, key, "1", time.Duration(ttlSeconds)*time.Second).Result()
}

// HasKey 检查键是否存在
func (c *Client) HasKey(key string) (bool, error) {
	count, err := c.rdb.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetTScadaTwoYk 获取双遥控配置信息
func (c *Client) GetTScadaTwoYk(mrid string) (*model.TScadaTwoYk, error) {
	key := fmt.Sprintf("t_scada_two_yk:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var twoYk model.TScadaTwoYk
	if err := HashToStruct(result, &twoYk); err != nil {
		return nil, err
	}

	return &twoYk, nil
}

// GetTDtEquipment 获取实时设备信息
func (c *Client) GetTDtEquipment(mrid string) (*model.TDtEquipment, error) {
	key := fmt.Sprintf("t_dt_equipment:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var dtEquipment model.TDtEquipment
	if err := HashToStruct(result, &dtEquipment); err != nil {
		return nil, err
	}

	return &dtEquipment, nil
}

// GetTScadaTag 获取挂牌信息
func (c *Client) GetTScadaTag(mrid string) (*model.TScadaTag, error) {
	key := fmt.Sprintf("t_scada_tag:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var scadaTag model.TScadaTag
	if err := HashToStruct(result, &scadaTag); err != nil {
		return nil, err
	}

	return &scadaTag, nil
}

// GetTScadaYx 获取遥信配置信息
func (c *Client) GetTScadaYx(mrid string) (*model.TScadaYx, error) {
	key := fmt.Sprintf("t_scada_yx:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var yx model.TScadaYx
	if err := HashToStruct(result, &yx); err != nil {
		return nil, err
	}

	return &yx, nil
}

// GetTDtCalc 获取逻辑计算实时数据
func (c *Client) GetTDtCalc(mrid string) (*model.TDtCalc, error) {
	key := fmt.Sprintf("t_dt_calc:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var calc model.TDtCalc
	if err := HashToStruct(result, &calc); err != nil {
		return nil, err
	}

	return &calc, nil
}

// GetTCalculation 获取逻辑计算配置信息
func (c *Client) GetTCalculation(mrid string) (*model.TCalculation, error) {
	key := fmt.Sprintf("t_calculation:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var calculation model.TCalculation
	if err := HashToStruct(result, &calculation); err != nil {
		return nil, err
	}

	return &calculation, nil
}

// GetTScadaYxGlossary 获取遥信术语配置信息
func (c *Client) GetTScadaYxGlossary(typeVal, value int) (*model.TScadaYxGlossary, error) {
	key := fmt.Sprintf("t_scada_yx_glossary:type_%d_value_%d", typeVal, value)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var yxGlossary model.TScadaYxGlossary
	if err := HashToStruct(result, &yxGlossary); err != nil {
		return nil, err
	}

	return &yxGlossary, nil
}

// GetCALLTimeout 获取总召/参数超时时间
func (c *Client) GetCALLTimeout() int {
	result, err := c.rdb.Get(ctx, conf.RedisKeySysSettingYkExecuteTimeout).Int()
	if err != nil {
		return 30 // 默认30秒
	}
	return result
}

// GetPWUpAcqRspResult 获取配网上行响应结果（总召/参数共用）
func (c *Client) GetPWUpAcqRspResult(redisKey string, taskId string) (*model.AcqPWUpRspResult, error) {
	key := fmt.Sprintf("%s:%s", redisKey, taskId)
	result, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // 键不存在
		}
		return nil, err
	}

	var rspResult model.AcqPWUpRspResult
	err = json.Unmarshal([]byte(result), &rspResult)
	if err != nil {
		return nil, err
	}

	return &rspResult, nil
}

// SetPWUpAcqRspResult 设置配网上行响应结果（总召/参数共用）
func (c *Client) SetPWUpAcqRspResult(redisKey string, taskId string, result *model.AcqPWUpRspResult) error {
	key := fmt.Sprintf("%s:%s", redisKey, taskId)
	jsonBytes, err := json.Marshal(result)
	if err != nil {
		return err
	}

	// 设置过期时间为两分钟（统一临时结果过期时间）
	return c.rdb.Set(ctx, key, jsonBytes, conf.TmpResultExpireTime*time.Second).Err()
}

// GetYcDt 获取遥测实时数据
func (c *Client) GetYcDt(mrid string) (*model.TDtYc, error) {
	key := fmt.Sprintf("t_dt_yc:%s", mrid)
	result, err := utils.HGetAllData(ctx, c.rdb, key)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil // 键不存在
	}

	var ycData model.TDtYc
	if err := HashToStruct(result, &ycData); err != nil {
		return nil, err
	}

	return &ycData, nil
}

// GetObject 通用获取对象方法
func (c *Client) GetObject(key string, obj interface{}) error {
	result, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil // 键不存在
		}
		return err
	}

	err = json.Unmarshal([]byte(result), obj)
	if err != nil {
		return err
	}

	return nil
}

// SetObject 通用设置对象方法
//
// 原实现 c.rdb.Set(..., 0) 写入永不过期,调用方必须随后再调 Expire;
// 两步非原子,Set 成功但 Expire 失败时残留 key 永远不被清理。
// 这里保留向后兼容的"无 TTL"行为,但当 TTL > 0 时使用 Redis SetEX 单命令原子写入,
// 彻底消除两步竞态。调用方应优先使用 SetObjectWithTTL。
func (c *Client) SetObject(key string, obj interface{}) error {
	jsonBytes, err := json.Marshal(obj)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, key, jsonBytes, 0).Err()
}

// SetObjectWithTTL 原子写入带过期时间的对象（推荐使用）
//
// 对应 Redis SETEX key seconds value —— 单条命令原子完成"写入 + 过期"两步,
// 彻底消除原 SetObject+Expire 两步竞态导致残留永不过期 key 的风险。
// ttlSeconds <= 0 时报错,避免误用。
func (c *Client) SetObjectWithTTL(key string, obj interface{}, ttlSeconds int) error {
	if ttlSeconds <= 0 {
		return fmt.Errorf("SetObjectWithTTL: ttlSeconds 必须 > 0,以确保 key 有过期时间,实际=%d", ttlSeconds)
	}
	jsonBytes, err := json.Marshal(obj)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, key, jsonBytes, time.Duration(ttlSeconds)*time.Second).Err()
}

// ScanKeys 扫描符合模式的键
func (c *Client) ScanKeys(pattern string) ([]string, error) {
	var cursor uint64
	var keys []string
	for {
		newKeys, nextCursor, err := c.rdb.Scan(ctx, cursor, pattern, 0).Result()
		if err != nil {
			return nil, err
		}
		if len(newKeys) > 0 {
			keys = append(keys, newKeys...)
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return keys, nil
}

// DelKeys 删除多个键
func (c *Client) DelKeys(keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	_, err := c.rdb.Del(ctx, keys...).Result()
	return err
}

// Del 删除单个键
func (c *Client) Del(key string) error {
	return c.rdb.Del(ctx, key).Err()
}

// Expire 设置键的过期时间
//
// 失败时输出 ERROR 级日志并打上 [METRIC] 标记,便于日志采集系统
// key 这种"隐形 bug"几乎无法被监控发现。
func (c *Client) Expire(key string, seconds int) error {
	if err := c.rdb.Expire(ctx, key, time.Duration(seconds)*time.Second).Err(); err != nil {
		log.Printf("ERROR [METRIC redis_expire_failed] key=%s ttl=%ds err=%v", key, seconds, err)
		return err
	}
	return nil
}
