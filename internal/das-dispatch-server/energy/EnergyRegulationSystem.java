package ut.das.dispatch.energy;

import lombok.Data;
import lombok.extern.slf4j.Slf4j;
import org.apache.dubbo.config.annotation.DubboReference;
import org.springframework.stereotype.Component;
import ut.das.dispatch.api.entity.*;
import ut.das.dispatch.api.enums.BalanceConfigEnum;
import ut.das.dispatch.api.enums.BalanceStatus;
import ut.das.dispatch.api.enums.ControlAssessEnum;
import ut.das.dispatch.api.enums.DataType;
import ut.das.dispatch.api.vo.balance.HasControlVO;
import ut.das.dispatch.energy.enums.TargetType;
import ut.das.dispatch.energy.model.SystemStatus;
import ut.das.dispatch.mqtt.proxy.MqttServiceProxy;
import ut.das.dispatch.service.BalanceInputService;
import ut.das.dispatch.service.BalanceOutputService;
import ut.das.dispatch.task.TaskServiceImpl;
import ut.das.yfk.entity.DeviceInfo;
import ut.das.yfk.service.IYfkAdapterService;
import ut.pw.common.core.util.IdUtils;
import ut.yfk.common.core.util.ResultData;
import ut.yfk.rpc.api.dataquery.dubbo.MicroNetworkDubbo;
import ut.yfk.rpc.api.dataquery.entity.Equipment;
import ut.yfk.rpc.api.dataquery.enums.EquipmentTypeEnum;
import ut.yfk.rpc.api.dataquery.vo.NetworkDataVO;
import ut.yfk.rpc.api.microgrid.dto.EconomicStrategyInfoDTO;
import ut.yfk.rpc.api.microgrid.dubbo.MicrogridConfigDubbo;
import ut.yfk.rpc.api.microgrid.enums.RegulationResourceEnum;
import ut.yfk.rpc.api.microgrid.enums.TargetStatusEnum;
import ut.yfk.rpc.api.microgrid.vo.EconomicStrategyVo;
import ut.yfk.rpc.api.peiwang.dubbo.BasePowerAreaDubbo;
import ut.yfk.rpc.api.peiwang.setting.entity.BasePowerArea;

import javax.annotation.Resource;
import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.time.LocalTime;
import java.time.format.DateTimeFormatter;
import java.time.format.DateTimeParseException;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;
import java.util.concurrent.Executors;
import java.util.concurrent.ScheduledExecutorService;
import java.util.concurrent.TimeUnit;
import java.util.stream.Collectors;

/**
 * 能源调控系统主类
 * 负责协调各能源设备按时间段策略进行调控
 */
@Data
@Slf4j
@Component
public class EnergyRegulationSystem {

    @DubboReference(check = false)
    private MicrogridConfigDubbo microgridConfigDubbo;

    @DubboReference(check = false)
    private MicroNetworkDubbo microNetworkDubbo;

    @DubboReference(check = false)
    private BasePowerAreaDubbo basePowerAreaDubbo;

    // 时段策略列表
    private final List<EconomicStrategyVo> periodStrategies;



    // 调度器
    private final ScheduledExecutorService scheduler = Executors.newScheduledThreadPool(1);

    @Resource
    BalanceUntils balanceUntils;
    @Resource
    private IYfkAdapterService iYfkAdapterService;
    @Resource
    private TaskServiceImpl taskService;
    @Resource
    private BalanceInputService balanceInputService;
    @Resource
    private BalanceOutputService balanceOutputService;

    public EnergyRegulationSystem() {

        this.periodStrategies = new ArrayList<>();

        // 初始化调度任务
        //initScheduler();
    }

    /**
     * 初始化调度任务，每5分钟执行一次调控
     */
    private void initScheduler() {
        scheduler.scheduleAtFixedRate(() -> {
            try {
                regulateEnergy();
            } catch (Exception e) {
                System.err.println("能源调控执行异常: " + e.getMessage());
                e.printStackTrace();
            }
        }, 0, 5, TimeUnit.MINUTES);
    }

    /**
     * 添加时段策略
     */
    public void addTimePeriodStrategy(EconomicStrategyVo strategy) {
        periodStrategies.add(strategy);
        // 按开始时间排序
        periodStrategies.sort(Comparator.comparing(EconomicStrategyVo::getStartTime));
    }

    /**
     * 执行能源调控
     */
    public void regulateEnergy() {
        //查询全部微电网台区
        ResultData<List<BasePowerArea>> basePowerAreaList = basePowerAreaDubbo.list("", "", "", "");
        if (basePowerAreaList.isSuccess() && basePowerAreaList.getData() != null) {
            for (BasePowerArea basePowerArea : basePowerAreaList.getData()){
                String areaId = basePowerArea.getMrid();
                //判断是否配置策略
                ResultData<List<EconomicStrategyVo>> listResultDataStrategy = microgridConfigDubbo.strategyList(areaId);
                List<EconomicStrategyVo> strategyVoList;
                if (listResultDataStrategy.isSuccess() && listResultDataStrategy.getData() != null){
                    strategyVoList = listResultDataStrategy.getData();
                }else {
                    log.info("微电网" + basePowerArea.getMrid() + "未配置策略");
                    continue;
                }
                LocalDateTime now = LocalDateTime.now();
                log.info("微电网台区: " + basePowerArea.getName() );

                // 查找当前时间匹配的策略
                EconomicStrategyVo currentStrategy = findMatchedStrategy(now, strategyVoList);

                if (currentStrategy == null) {
                    log.info("未找到匹配的调控策略，使用默认策略");
                    return;
                }

                log.info("执行时段策略: " + currentStrategy.getStartTime() + " ~ " + currentStrategy.getEndTime() + ", 目标: " + currentStrategy.getRegulationTarget());
                BalanceManager balanceManager;
                // 1. 采集当前状态数据
                SystemStatus status = collectSystemStatus(areaId, currentStrategy);

                if (status.isNeedCtl()){
                    balanceManager = balanceUntils.genBalanceManager(areaId, now, BalanceStatus.NO_BALANCE, DataType.HISTORY_POINT_COUNT);

                    // 2. 按优先级排序资源策略
                    List<EconomicStrategyInfoDTO> sortedStrategies = sortStrategiesByPriority(currentStrategy);

                    // 3. 执行各资源调控
                    executeResourceStrategies(sortedStrategies, status);

                    if (status.getCtlPower() == 0){
                        log.error("微网" + areaId + "调控功率为0");
                        continue;
                    }

                    //查询
                    List<BalanceConfig> balanceConfigs = balanceUntils.specialHandleConfig(areaId);
                    //2、查询主动平衡输入参数
                    String areaName =  balanceConfigs.get(0).getAreaName();

                    //查询微电网台区下配变
                    DeviceInfo deviceInfo = iYfkAdapterService.getTransformerByNetId("", areaId);
                    List<BalanceInput> inputVoList = new ArrayList<>();
                    for (BalanceConfig config : balanceConfigs) {
                        if (config.getIdentifier().equals(BalanceConfigEnum.IdentifyTypeEnum.ECONOMIC_OBJECTIVES)) {
                            BalanceInput balanceInput = new BalanceInput();
                            balanceInput.setId(IdUtils.createUUID());
                            balanceInput.setIdentifier(BalanceConfigEnum.IdentifyTypeEnum.ECONOMIC_OBJECTIVES);
                            balanceInput.setAreaId(areaId);
                            balanceInput.setLimitUnit(currentStrategy.getStartTime() + "-" + currentStrategy.getEndTime() + "," + currentStrategy.getRegulationTarget());
                            balanceInput.setLimitValue(0f);
                            balanceInput.setControlTime(now);
                            balanceInput.setPriorityLevel(config.getPriorityLevel());
                            balanceInput.setControlManageId(balanceManager.getId());
                            if (currentStrategy.getRegulationTarget().equals(TargetType.SWITCH_TARGET.getDescription())){
                                balanceInput.setRealValue((float)status.getTransformerCurrentPower());
                                balanceInput.setLimitCondition(BalanceConfigEnum.ConditionTypeEnum.LE_EQ);
                            }else if(currentStrategy.getRegulationTarget().equals(TargetType.STORAGE_TARGET.getDescription())){
                                balanceInput.setRealValue((float)status.getEnergyStorageSOC());
                                balanceInput.setLimitCondition(BalanceConfigEnum.ConditionTypeEnum.LE);
                            }
                            balanceInput.setControlValue((float)status.getCtlPower());
                            inputVoList.add(balanceInput);
                            continue;
                        }
                        BalanceInput vo = new BalanceInput();
                        vo.setId(IdUtils.createUUID());
                        vo.setAreaId(areaId);
                        vo.setIdentifier(config.getIdentifier());
                        vo.setPriorityLevel(config.getPriorityLevel());
                        vo.setLimitCondition(config.getLimitCondition());
                        vo.setLimitValue(config.getLimitValue());
                        vo.setLimitUnit(config.getLimitUnit());
                        vo.setControlManageId(balanceManager.getId());
                        //查询当前控制目标的最新值
                        Float realValue = taskService.calcCourtRealValue(deviceInfo.getId(), config.getIdentifier());
                        vo.setRealValue(realValue);
                        //调控值，查最新一条，先查数据库，后续加缓存中
                        //vo.setControlValue(getControlValue(areaId, config.getIdentifier()));
                        inputVoList.add(vo);
                    }
                    //将调控记录保存input
                    balanceInputService.saveOrUpdateBatch(inputVoList);
                    //保存output
                    List<BalanceOutput> outputList = balanceUntils.handleCourtsOutputList(areaId, status, balanceManager.getId());
                    balanceOutputService.saveOrUpdateBatch(outputList);
                    //下发控制，保存控制记录，监听控制接口，更新output、manager、log
                    List<BalanceControlLog> controlLogs = new ArrayList<>();
                    if (status.isNeedCtl()){
                        //控制记录
                        Float sumCtlValue = 0f;
                        for (BalanceOutput output : outputList){
                            if (null != output.getTargetValue() && 0 != output.getTargetValue()){
                                BalanceControlLog controlLog = new BalanceControlLog();
                                controlLog.setId(IdUtils.createUUID());
                                controlLog.setAreaId(areaId);
                                controlLog.setAreaName(areaName);
                                controlLog.setControlId(output.getControlAreaId());
                                controlLog.setControlName(output.getControlAreaName());
                                //controlLog.setControlValue(output.getTargetValue());
                                controlLog.setControlType(ControlAssessEnum.AssessTypeEnum.ACTIVE);
                                controlLog.setControlStatus(ControlAssessEnum.ControlStatusEnum.RUN);
                                controlLog.setPlanValue(output.getTargetValue());
                                sumCtlValue += output.getTargetValue();
                                controlLog.setRealValue(output.getRealValue());
                                controlLog.setSendTime(output.getControlTime());
                                controlLog.setControlManageId(balanceManager.getId());
                                controlLogs.add(controlLog);
                            }
                        }
                        if (0 == sumCtlValue){
                            log.info("调控功率为0，无需调控设备");
                        }else {
                            balanceManager.setSumCalculateBalanceValue(BigDecimal.valueOf(sumCtlValue));
                            //查询可视化APP
                            ResultData<List<Equipment>> listResultData = microNetworkDubbo.getNetworkEquipment(areaId, null, EquipmentTypeEnum.SCU_APP.getLabel());
                            if (listResultData.isSuccess() && listResultData.getData().size() > 0){
                                Equipment equipment = listResultData.getData().get(0);
                                //下发控制
                                balanceUntils.saveControlAndSendCmd(controlLogs,  true, balanceManager, equipment.getMrid());
                                // 推送处理
                                try {
                                    HasControlVO hasControlVO = new HasControlVO();
                                    hasControlVO.setAreaTypeEnum(BalanceConfigEnum.AreaTypeEnum.MINI_NETWORK);
                                    hasControlVO.setFeederId(areaId);
                                    hasControlVO.setControlValue(sumCtlValue);
                                    hasControlVO.setSendControlTime(controlLogs.get(0).getSendTime());
                                    hasControlVO.setBalanceControlLogs(controlLogs);
                                    MqttServiceProxy.getInstance().pushControl(hasControlVO, balanceManager.getId());
                                } catch (Exception e) {
                                    log.info("发送mq出现异常：", e);
                                }
                            }else {
                                log.error("微电网" + areaId + "无可视化APP");
                            }
                        }
                    }
                    log.info("===== 能源调控结束 =====");
                }else {
                    balanceManager = balanceUntils.handleBalanceManagerWhenInBalance(areaId, now);
                }
            }
        }
    }

    /**
     * 查找当前时间匹配的策略
     */
    private EconomicStrategyVo findMatchedStrategy(LocalDateTime time, List<EconomicStrategyVo> strategies) {
        for (EconomicStrategyVo strategy : strategies) {
            if (isTimeInPeriod(time, strategy)) {
                return strategy;
            }
        }
        return null;
    }

    /**
     * 判断目标时间是否在策略定义的时段内（支持跨天）
     * 时段格式：startTime和endTime为"HH:mm"格式的字符串（如"06:00"、"22:30"）
     */
    private boolean isTimeInPeriod(LocalDateTime targetTime, EconomicStrategyVo strategy) {
        // 1. 获取并解析时段的起止时间（字符串转LocalTime）
        LocalTime startTime;
        LocalTime endTime;
        try {
            // 假设时间格式为"HH:mm"，若实际格式不同需调整DateTimeFormatter
            DateTimeFormatter formatter = DateTimeFormatter.ofPattern("HH:mm");
            startTime = LocalTime.parse(strategy.getStartTime(), formatter);
            endTime = LocalTime.parse(strategy.getEndTime(), formatter);
        } catch (DateTimeParseException e) {
            // 处理时间格式错误（如非法字符串、格式不匹配）
            throw new IllegalArgumentException("时段格式错误，应为HH:mm", e);
        }

        // 2. 提取目标时间的时分秒部分（忽略日期）
        LocalTime targetLocalTime = targetTime.toLocalTime();

        // 3. 判断是否在时段内（支持跨天）
        if (startTime.isAfter(endTime)) {
            // 跨天场景（如22:00-06:00）：目标时间 >= 开始时间 或 <= 结束时间
            return targetLocalTime.compareTo(startTime) >= 0
                    || targetLocalTime.compareTo(endTime) <= 0;
        } else {
            // 非跨天场景（如06:00-18:00）：目标时间 >= 开始时间 且 <= 结束时间
            return targetLocalTime.compareTo(startTime) >= 0
                    && targetLocalTime.compareTo(endTime) <= 0;
        }
    }

    /**
     * 按优先级排序资源策略
     */
    private List<EconomicStrategyInfoDTO> sortStrategiesByPriority(EconomicStrategyVo strategy) {
        return strategy.getEconomicStrategyInfos().stream()
                .sorted(Comparator.comparingInt(EconomicStrategyInfoDTO::getPriority))
                .collect(Collectors.toList());
    }

    /**
     * 采集系统当前状态
     */
    private SystemStatus collectSystemStatus(String areaId, EconomicStrategyVo currentStrategy) {
        SystemStatus status = new SystemStatus();

        // 采集各设备状态
//        status.setPvCurrentPower(pvSystem.getCurrentPower());
//        status.setPvMaxPower(pvSystem.getMaxPower());
//        status.setBiogasCurrentPower(biogasSystem.getCurrentPower());
//        status.setBiogasMaxPossiblePower(biogasSystem.calculateMaxPossiblePower());
//        status.setEnergyStorageSOC(energyStorage.getSOC());
//        status.setEnergyStorageRatedPower(energyStorage.getRatedPower());
//        // 计算总负荷
//        double totalLoad = controllableLoad.getCurrentPower();
//        status.setTotalLoad(totalLoad);

        ResultData<NetworkDataVO> resultData = microNetworkDubbo.getNetworkDataVo(areaId);
        if (resultData.isSuccess() && resultData.getData() != null){
            NetworkDataVO vo = resultData.getData();
            status.setEnergyCurrentPower(safeConvert(vo.getStoragePac(), "StoragePac"));
            status.setEnergyStorageRatedPower(safeConvert(vo.getStorageRatePac(), "StorageRatePac"));
            status.setEnergyStorageSOC(safeConvert(vo.getStorageSoc(), "StorageSoc"));
            status.setPvCurrentPower(safeConvert(vo.getPhotovoltaicPac(), "PhotovoltaicPac"));
            status.setPvMaxPower(safeConvert(vo.getPhotovoltaicRatePac(), "PhotovoltaicRatePac"));
            status.setBiogasCurrentPower(safeConvert(vo.getBiogasPac(), "BiogasPac"));
            status.setBiogasMaxPossiblePower(safeConvert(vo.getBiogasRatePac(), "BiogasRatePac"));
            status.setLoadPower(safeConvert(vo.getLoadPac(), "LoadPac"));
            status.setTransformerCurrentPower(safeConvert(vo.getTransformerPac(), "TransformerPac"));
            //status.setLoadPower(resultData.getData().getLoadMaxPac());
            //光伏10 沼气10 储能放电10 配变下网10 可控负荷10 其他负荷30  ---》储能需要发20
            //status.setTotalLoad(status.getPvCurrentPower() + status.getBiogasCtlPower() + status.getEnergyCurrentPower() - status.getLoadPower() + status.getTransformerCurrentPower());
        }else {
            log.error("查询微电网" + areaId + "实时数据失败");
            return status;
        }

        if (currentStrategy.getRegulationTarget().equals(TargetType.STORAGE_TARGET.getDescription())){
            //储能没有充电，且SOC没有达到阈值，需要进行充电
            if (status.getEnergyCurrentPower() >= 0 && status.getEnergyStorageSOC() < 95){
                status.setNeedCtl(true);
                status.setTotalLoad(0);
            }
        }else if (currentStrategy.getRegulationTarget().equals(TargetType.SWITCH_TARGET.getDescription())){
            // 交换功率大于0，需要调控
            if (status.getTransformerCurrentPower() > 0){
                status.setNeedCtl(true);
                status.setTotalLoad(status.getTransformerCurrentPower());
            }
        }
        return status;
    }

    /**
     * 将Double安全转换为double，若为null则收集错误信息
     * @param doubleObj 可能为null的Double对象
     * @param fieldName 字段名称（用于错误提示）
     * @return 非null的double值（若原对象为null则返回0.0，实际业务中可根据需求调整）
     */
    private double safeConvert(Double doubleObj, String fieldName) {
        if (doubleObj == null) {
            log.error("微网下设备属性[" + fieldName + "]的值为null，无法赋值给double类型");
            return 0.0;
        }
        return doubleObj;
    }

    /**
     * 执行资源调控策略
     */
    private void executeResourceStrategies(List<EconomicStrategyInfoDTO> strategies, SystemStatus status) {
        // 计算总需求功率
        double totalDemand = status.getTotalLoad();
        double totalSupply = 0;

        for (EconomicStrategyInfoDTO strategy : strategies) {
            if (strategy.getRegulationResource().equals(RegulationResourceEnum.PHOTOVOLTAIC.getCode())){
                //totalSupply += executePVStrategy(strategy, status);
            }else if (strategy.getRegulationResource().equals(RegulationResourceEnum.BIOMASS.getCode())){
                status.setBiogasCtlPower(executeBiogasStrategy(strategy, status, totalDemand - totalSupply));
                totalSupply += status.getBiogasCtlPower();
            }else if (strategy.getRegulationResource().equals(RegulationResourceEnum.STORAGE.getCode())){
                status.setEnergyCtlPower(executeStorageStrategy(strategy, status, totalDemand - totalSupply));
                totalSupply += status.getEnergyCtlPower();
            }else if (strategy.getRegulationResource().equals(RegulationResourceEnum.SWITCH.getCode())){
                status.setLoadCtlPower(executeLoadStrategy(strategy, status, totalDemand - totalSupply));
                totalSupply += status.getLoadCtlPower();
            }else if (strategy.getRegulationResource().equals(RegulationResourceEnum.ELECTRICITY.getCode())){
                // 处理电网策略
            }
        }
        log.info("总需求功率：{}, 可调控功率：{}, 剩余功率：{}", totalDemand, totalSupply, totalDemand - totalSupply);
        status.setCtlPower(totalSupply);
    }

    /**
     * 执行光伏调控策略
     */
    private double executePVStrategy(EconomicStrategyInfoDTO strategy, SystemStatus status) {
        // 光伏只能按最大可能功率输出，无法增加
        double targetPower = Math.min(status.getPvMaxPower(), status.getPvCurrentPower());

//        if (strategy.getAction() == ResourceAction.MAXIMIZE_OUTPUT) {
//            pvSystem.setPowerLimit(status.getPvMaxPower());
//            System.out.printf("光伏调控: 最大化输出 %.2f kW (最大可能: %.2f kW)%n",
//                    status.getPvMaxPower(), status.getPvMaxPower());
//            return status.getPvMaxPower();
//        } else if (strategy.getAction() == ResourceAction.LIMIT_OUTPUT) {
//            double limit = Math.min(status.getPvMaxPower(), strategy.getParamAsDouble());
//            pvSystem.setPowerLimit(limit);
//            System.out.printf("光伏调控: 限制输出至 %.2f kW%n", limit);
//            return limit;
//        }

        return targetPower;
    }

    /**
     * 执行沼气调控策略
     */
    private double executeBiogasStrategy(EconomicStrategyInfoDTO strategy, SystemStatus status, double remainingDemand) {
        // 计算沼气可输出的最大功率（受限于设备和沼气产量）
        double maxPower = status.getBiogasMaxPossiblePower();
        double minPower = 0.3 * maxPower;
        double targetPower = remainingDemand;
        if (strategy.getTargetStatus().equals(TargetStatusEnum.UP.getCode())) {
            double needPower = remainingDemand + status.getBiogasCurrentPower();
            //如果需要调控的功率超过最大功率，剩余功率需要其他可控资源完成，沼气设置为最大功率
            if (needPower > maxPower){
                targetPower = needPower - maxPower;
                status.setBiogasCtlPower(maxPower);
            }else {
                //targetPower = remainingDemand;
                status.setBiogasCtlPower(needPower);
            }

            System.out.printf("沼气调控: 输出 %.2f kW (剩余需求: %.2f kW)%n",
                    status.getBiogasCtlPower(), targetPower);
            return targetPower;
        } else if (strategy.getTargetStatus().equals(TargetStatusEnum.DOWN.getCode())) {

            double needPower = status.getBiogasCurrentPower() - remainingDemand;
            //如果调控功率小于最小功率，则无法调控；剩余需求需要其他可控资源完成
            if (needPower > minPower){
                //targetPower = remainingDemand;
                status.setBiogasCtlPower(needPower);
            }else {
                targetPower = minPower - needPower;
                status.setBiogasCtlPower(minPower);
            }
            System.out.printf("沼气调控: 输出 %.2f kW (剩余需求: %.2f kW)%n",
                    status.getBiogasCtlPower(), targetPower);
            return targetPower;
        }

        return 0;
    }

    /**
     * 执行储能调控策略
     */
    private double executeStorageStrategy(EconomicStrategyInfoDTO strategy, SystemStatus status, double remainingDemand) {
        if (strategy.getTargetStatus().equals(TargetStatusEnum.CHARGE.getCode())) {
            // 充电策略：额定功率的80%
            double chargePower = status.getEnergyStorageRatedPower() * 0.8;
            // 检查SOC，避免过充
            if (status.getEnergyStorageSOC() >= 95) {
               log.info("储能调控: 已充满电，停止充电");
                return remainingDemand;
            }

            status.setEnergyCtlPower(chargePower);
            log.info("储能调控: 充电{} kW , 当前SOC: {}%",
                    chargePower, status.getEnergyStorageSOC());
            return chargePower;
        } else if (strategy.getTargetStatus().equals(TargetStatusEnum.DISCHARGE.getCode())) {
            double targetPower = remainingDemand;
            if (status.getEnergyStorageSOC() <= 5){
                System.out.println("储能调控: 电量不足，停止放电");
                return remainingDemand;
            }
            // 放电策略：根据剩余需求
            double needPower = status.getEnergyCurrentPower() + remainingDemand;
            if (Math.abs(needPower) > status.getEnergyStorageRatedPower()){
                status.setEnergyCtlPower(status.getEnergyStorageRatedPower());
                targetPower = status.getEnergyStorageRatedPower() - status.getEnergyCurrentPower();
            }else {
                status.setEnergyCtlPower(needPower);
                //targetPower = remainingDemand;
            }
            log.info("储能调控: 充电 {} kW ,当前SOC: {}%",
                    status.getEnergyCtlPower(), status.getEnergyStorageSOC());
            return targetPower;
        }
        return remainingDemand;
    }

    /**
     * 执行可控负荷调控策略
     */
    private double executeLoadStrategy(EconomicStrategyInfoDTO strategy, SystemStatus status, double remainingDemand) {
        if (strategy.getTargetStatus().equals(TargetStatusEnum.DOWN.getCode())) {
            if (remainingDemand <= 0) {
                System.out.println("可控负荷: 无需降低功率");
                return 0;
            }
            // 需要降低的总功率
            double targetPower = 0;

            // 按比例降低各可控负荷
            double needPower = status.getLoadPower() - remainingDemand;
            if (status.getLoadMinPower() <= needPower){
                targetPower = remainingDemand;
                status.setLoadCtlPower(needPower);
            }else {
                targetPower = status.getLoadMinPower() - needPower;
                status.setLoadCtlPower(status.getLoadMinPower());
            }

            System.out.printf("可控负荷调控: %.2f kW (剩余: %.2f kW)%n",
                    status.getLoadCtlPower(), targetPower);
            return targetPower;
        } else if (strategy.getTargetStatus().equals(TargetStatusEnum.UP.getCode())) {
            // 需要降低的总功率
            double targetPower = 0;
            // 按比例降低各可控负荷
            double needPower = status.getLoadPower() + remainingDemand;
            if (needPower > status.getLoadMaxPower()){
                targetPower = needPower - status.getLoadMaxPower();
                status.setLoadCtlPower(status.getLoadMaxPower());
            }else {
                targetPower = remainingDemand;
                status.setLoadCtlPower(needPower);
            }
            System.out.printf("可控负荷调控: %.2f kW (剩余: %.2f kW)%n",
                    status.getLoadCtlPower(), targetPower);
            return targetPower;
        }

        return status.getTotalLoad();
    }

    /**
     * 打印调控结果
     */
    private void printRegulationResult(SystemStatus status, EconomicStrategyVo currentStrategy) {
    }

    /**
     * 关闭系统
     */
    public void shutdown() {
        scheduler.shutdown();
        try {
            if (!scheduler.awaitTermination(1, TimeUnit.SECONDS)) {
                scheduler.shutdownNow();
            }
        } catch (InterruptedException e) {
            scheduler.shutdownNow();
        }
        System.out.println("能源调控系统已关闭");
    }
}


