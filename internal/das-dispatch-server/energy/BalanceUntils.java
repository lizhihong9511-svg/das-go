package ut.das.dispatch.energy;

import cn.hutool.core.util.StrUtil;
import com.baomidou.mybatisplus.core.conditions.query.LambdaQueryWrapper;
import com.google.common.collect.Lists;
import lombok.extern.slf4j.Slf4j;
import org.apache.dubbo.config.annotation.DubboReference;
import org.springframework.stereotype.Component;
import ut.das.dispatch.api.entity.BalanceConfig;
import ut.das.dispatch.api.entity.BalanceControlLog;
import ut.das.dispatch.api.entity.BalanceManager;
import ut.das.dispatch.api.entity.BalanceOutput;
import ut.das.dispatch.api.enums.*;
import ut.das.dispatch.energy.enums.ResourceType;
import ut.das.dispatch.energy.model.SystemStatus;
import ut.das.dispatch.service.BalanceConfigService;
import ut.das.dispatch.service.BalanceControlLogService;
import ut.das.dispatch.service.BalanceManagerService;
import ut.das.dispatch.util.NumUtils;
import ut.das.dispatch.util.ScheduledExecutorUtils;
import ut.das.yfk.service.IYfkAdapterService;
import ut.pw.common.core.util.IdUtils;
import ut.pw.common.redis.util.RedisUtil;
import ut.yfk.common.core.util.ResultData;
import ut.yfk.rpc.api.dataquery.dubbo.MicroNetworkDubbo;
import ut.yfk.rpc.api.dataquery.vo.RangeDataVO;
import ut.yfk.rpc.api.gxjc.control.constant.ControlConstant;

import javax.annotation.Resource;
import java.math.BigDecimal;
import java.math.RoundingMode;
import java.time.LocalDateTime;
import java.util.Comparator;
import java.util.List;
import java.util.concurrent.TimeUnit;

/**
 * @ProjectName: das-java
 * @Package: ut.das.dispatch.energy
 * @ClassName: BalanceUntils
 * @Author: xuqiangqiang
 * @Description:
 * @Date: 2025.10.13 14:22
 * @Version: 1.0
 */
@Slf4j
@Component
public class BalanceUntils {
    @Resource
    private BalanceManagerService balanceManagerService;
    @Resource
    private BalanceConfigService balanceConfigService;
    @Resource
    private IYfkAdapterService iYfkAdapterService;
    @DubboReference(check = false)
    private MicroNetworkDubbo microNetworkDubbo;

    /**
     * 当处于平衡的时候，处理 BalanceManager 管理表
     *
     * @param lineId
     * @param now
     */
    public BalanceManager handleBalanceManagerWhenInBalance(String lineId, LocalDateTime now) {
        BalanceManager balanceManagerLast = this.balanceManagerService.queryLastManager(lineId);
        boolean noNeedToGen = balanceManagerLast != null && BalanceStatus.HAS_BALANCE.equals(balanceManagerLast.getBalanceStatus())
                && DataType.HISTORY_POINT_COUNT.equals(balanceManagerLast.getDataType())
                && (balanceManagerLast.getBalanceDispatchType() == null
                || balanceManagerLast.getSumCalculateBalanceValue() == null
                || BigDecimal.ZERO.equals(balanceManagerLast.getSumCalculateBalanceValue()));

        if (noNeedToGen) {
            balanceManagerLast.setUpdateTime(now);
            this.balanceManagerService.updateById(balanceManagerLast);
            return balanceManagerLast;
        } else {
            BalanceManager balanceManager = genBalanceManager(lineId, now,
                    BalanceStatus.HAS_BALANCE, DataType.HISTORY_POINT_COUNT);
            this.balanceManagerService.saveOrUpdate(balanceManager);
            return balanceManager;
        }
    }

    public BalanceManager genBalanceManager(String lineId, LocalDateTime now, BalanceStatus balanceStatus, DataType dataType) {
        String managerId = IdUtils.createUUID();
        BalanceManager balanceManager = new BalanceManager();
        balanceManager.setManagerProcessStatus(ManagerProcessStatusEnum.DATA_INIT);
        balanceManager.setId(managerId);
        balanceManager.setBalanceStatus(balanceStatus);
        balanceManager.setFeederId(lineId);
        balanceManager.setFeederName("");
        balanceManager.setCreateTime(now);
        balanceManager.setUpdateTime(now);
        balanceManager.setDataType(dataType);
        this.balanceManagerService.saveOrUpdate(balanceManager);
        return balanceManager;
    }

    public List<BalanceConfig> specialHandleConfig(String lineId) {

        LambdaQueryWrapper<BalanceConfig> wrapper = new LambdaQueryWrapper<>();
        wrapper.eq(BalanceConfig::getAreaId, lineId);
        wrapper.eq(BalanceConfig::getType, BalanceConfigEnum.AreaTypeEnum.MINI_NETWORK);
        wrapper.eq(BalanceConfig::getRunStatus, BalanceConfigEnum.StatusTypeEnum.RUN);
        //按照优先级排序
        wrapper.orderByDesc(BalanceConfig::getPriorityLevel);
        List<BalanceConfig> list = this.balanceConfigService.list(wrapper);

        List<BalanceConfig> res = Lists.newArrayList();

        BalanceConfig distributionInRun = null;
        for (BalanceConfig balanceConfig : list) {
            if (balanceConfig.getIdentifier() == null) {
                distributionInRun = balanceConfig;
            } else {
                res.add(balanceConfig);
            }
        }
        if (distributionInRun != null) {
            for (BalanceConfig re : res) {
                re.setAllot(distributionInRun.getAllot());
            }
        }
        // 按优先级进行排序
        res.sort(Comparator.comparingInt(e -> e.getPriorityLevel().getCode()));
        return res;
    }

    public List<BalanceOutput> handleCourtsOutputList(String areaId, SystemStatus status, String manageId) {
        List<BalanceOutput> balanceOutputs = Lists.newArrayList();

        BalanceOutput storage = genBalanceOutput(XnyTypeEnum.STORAGE_DEVICE, areaId, manageId);
        BalanceOutput photoVoltaicDevice = genBalanceOutput(XnyTypeEnum.PHOTO_VOLTAIC_DEVICE, areaId, manageId);
        BalanceOutput biogasDevice = genBalanceOutput(XnyTypeEnum.BIOGAS_DEVICE, areaId, manageId);
        BalanceOutput loadDevice = genBalanceOutput(XnyTypeEnum.LOAD_DEVICE, areaId, manageId);
        balanceOutputs.add(storage);
        balanceOutputs.add(photoVoltaicDevice);
        balanceOutputs.add(biogasDevice);
        balanceOutputs.add(loadDevice);


        ResultData<RangeDataVO> resultData = microNetworkDubbo.getAdjustRange(areaId);
        if (resultData.isSuccess() && resultData.getData() != null){
            RangeDataVO info = resultData.getData();
            // STORAGE_DEVICE 储能
            storage.setUpValue(NumUtils.DoubleToFloat(info.getStorageUp()));
            storage.setDownValue(NumUtils.DoubleToFloat(info.getStorageDown()));

            // 光伏发电 PHOTO_VOLTAIC_DEVICE
            photoVoltaicDevice.setUpValue(NumUtils.DoubleToFloat(info.getPhotovoltaicUp()));
            photoVoltaicDevice.setDownValue(NumUtils.DoubleToFloat(info.getPhotovoltaicDown()));

            biogasDevice.setUpValue(NumUtils.DoubleToFloat(info.getChargingUp()));
            biogasDevice.setDownValue(NumUtils.DoubleToFloat(info.getChargingDown()));

            loadDevice.setUpValue(NumUtils.DoubleToFloat(info.getLoadUp()));
            loadDevice.setDownValue(NumUtils.DoubleToFloat(info.getLoadDown()));
        }

        return balanceOutputs;
    }

    private BalanceOutput genBalanceOutput(XnyTypeEnum xnyTypeEnum, String areaId, String managerId) {
        BalanceOutput balanceOutput = new BalanceOutput();
        balanceOutput.setId(IdUtils.createUUID());
        balanceOutput.setTargetValue(0f);
        balanceOutput.setRealValue(0f);
        balanceOutput.setDeviation(0f);
        balanceOutput.setAreaId(areaId);
        balanceOutput.setControlAreaName(xnyTypeEnum.getDescription());
        balanceOutput.setControlAreaId(xnyTypeEnum.name());
        balanceOutput.setControlManageId(managerId);
        balanceOutput.setControlAreaType(xnyTypeEnum.getLabel());
        return balanceOutput;
    }
    @Resource
    private BalanceControlLogService balanceControlLogService;
    private static final String YT_LOG_RESULT_TEMPLATE = ControlConstant.T_TMP_PEIWANG_RESULT + StrUtil.COLON + "%s" + StrUtil.COLON + "%s";
    @Resource
    RedisUtil redisUtil;
    /**
     * 保存控制量和发送指令
     *
     */
    public void saveControlAndSendCmd(List<BalanceControlLog> controlLogs, boolean toSendCmd, BalanceManager balanceManager, String scuAppId) {

        balanceControlLogService.saveOrUpdateBatch(controlLogs);

        for (BalanceControlLog balanceControlLog : controlLogs) {
            // 发送指令，进行储能，光伏平衡。
            //BalanceConfigEnum.EquipmentTypeEnum key; type = 1 立刻执行。 uuid 指令标识
            log.info("生产balanceControlLog，对微电网：【{}】发送指令，类型：{},下发平衡值：{},调节指令：{}",
                    scuAppId, balanceControlLog.getControlName(), BigDecimal.valueOf(balanceControlLog.getPlanValue()), balanceControlLog.getId());

            // 发送控制

            if (toSendCmd) {

                String id = balanceControlLog.getId();
                log.info("对该调节值进行自动下发，logId:{}", id);
                String key = "TotW_Set_StorageD";
                if (balanceControlLog.getControlId().equals(ResourceType.BIOGAS.name())){
                    key = "TotW_Set_BiogasD";
                }else if(balanceControlLog.getControlId().equals(ResourceType.CONTROLLABLE_LOAD.name())){
                    key = "TotW_Set_LoadD";
                }
                iYfkAdapterService.sendSetParamCmd(scuAppId, null, key,
                        BigDecimal.valueOf(balanceControlLog.getPlanValue()).setScale(2, RoundingMode.HALF_UP).toString(), 1, id, "@@DISPATCH@@");
                balanceControlLog.setHasSendYkCmd(true);
                balanceControlLog.setSendTime(LocalDateTime.now());
                // 三分钟之后超时

                ScheduledExecutorUtils.getScheduler().schedule(() -> {

                    log.info("3分钟之后对下发的平衡控制指令balanceControlLog进行超时检测：{}", id);

                    balanceControlLogService.updateLbControlStatus(id);
                }, 3, TimeUnit.MINUTES);
            }


        }
        if (toSendCmd) {
            balanceManager.setManagerProcessStatus(ManagerProcessStatusEnum.IN_PROGRESS);
            this.balanceManagerService.updateById(balanceManager);
            balanceControlLogService.saveOrUpdateBatch(controlLogs);
        }
    }


}
