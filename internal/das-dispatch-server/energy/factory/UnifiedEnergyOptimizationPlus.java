package ut.das.dispatch.energy.factory;

import org.ojalgo.optimisation.Expression;
import org.ojalgo.optimisation.ExpressionsBasedModel;
import org.ojalgo.optimisation.Optimisation;
import org.ojalgo.optimisation.Variable;
import org.springframework.stereotype.Component;
import ut.das.dispatch.api.dto.PowerValueDTO;
import ut.das.dispatch.api.dto.SimulationReqDTO;
import ut.das.dispatch.api.dto.SimulationRspDTO;
import ut.das.dispatch.energy.enums.ConstraintItem;
import ut.das.dispatch.energy.enums.ObjectiveItem;
import ut.das.dispatch.exception.BusinessException;
import ut.yfk.common.core.util.ResultData;
import ut.yfk.rpc.api.microgrid.dto.EconomicStrategyInfoDTO;
import ut.yfk.rpc.api.microgrid.dubbo.MicrogridConfigDubbo;
import ut.yfk.rpc.api.microgrid.vo.EconomicStrategyVo;

import javax.annotation.Resource;
import java.util.*;

import static ut.das.dispatch.energy.enums.ObjectiveItem.*;

@Component
public class UnifiedEnergyOptimizationPlus {

    // ===================== 模型参数定义 =====================
    private static final int tt = 4;
    private static final double deltaT = 1.0 / 4;
    private static final int TOTAL_T = 24 * tt - 1; // 0-24点，共95个时刻
    private static final double etaCh = 0.85;
    private static final double etaDis = 0.85;

    // 边界参数（从配置获取）
    private double SOC_MAX = 190.0;
    private double SOC_MIN = 10.0;
    private double PCH_MAX = 200.0;
    private double PCH_MIN = 0.0;
    private double PDIS_MAX = 200.0;
    private static final double PDIS_MIN = 0.0;
    private static final double PKK_MAX = 130.0;
    private static final double PKK_MIN = 50.0;
    private static final double PBUY_MAX = 3600.0;
    private static final double PBUY_MIN = 0.0;
    private static final double PSELL_MAX = 3600.0;
    private static final double PV_MAX = 200.0;
    private static final double BIOGAS_MAX = 150.0;
    private static final double BIOGAS_MIN = 45.0;

    // 策略权重系数
    private static final int PRIORITY = 4;
    private static final double WEIGHT = 100;
    private static final double PRICE = 0.32;

    @Resource
    private MicrogridConfigDubbo microgridConfigDubbo;

    /**
     * 模拟优化方法 - 生成测试数据并执行优化
     */
    public SimulationRspDTO simulateAndOptimize(SimulationReqDTO dto) {
        // 如果想要更加准确的数据，最好使用BigDecimal


        // 1. 生成模拟数据
        Map<String, Object> simulationData = generateSimulationData(dto);

        // 2. 提取数据
        double[] loadData = Optional.ofNullable(dto.getLoadList())
                .orElse(Collections.emptyList())
                .stream()
                .mapToDouble(PowerValueDTO::getValue)
                .toArray();
        double[] pvData = Optional.ofNullable(dto.getPvList())
                .orElse(Collections.emptyList())
                .stream()
                .mapToDouble(PowerValueDTO::getValue)
                .toArray();
        double initialSOC = (double) simulationData.get("initialSOC");
        Map<String, Double> systemParams = (Map<String, Double>) simulationData.get("systemParams");

        // 3. 执行优化
        List<PeriodOptimizationResult> fullResult = optimize(dto.getAreaId(), loadData, pvData, initialSOC, systemParams);

        // 4. 封装结果到SimulationRspDTO并返回
        return buildSimulationRspDTO(fullResult);
    }

    /**
     * 主优化方法 - 参照EconomicRegulation模式
     */
    public List<PeriodOptimizationResult> optimize(String areaId, double[] loadData, double[] pvData,
                                                   double initialSOC, Map<String, Double> systemParams) {

        // 1. 加载策略配置
        List<TimePeriodStrategy> strategies = loadStrategiesFromDB(areaId);

        // 2. 初始化全时段结果容器
        List<PeriodOptimizationResult> fullResult = new ArrayList<>();
        double previousFinalSOC = initialSOC;

        // 3. 准备系统参数
        SystemParameters params = prepareSystemParameters(systemParams);

        // 4. 按时间段执行优化
        for (TimePeriodStrategy strategy : strategies) {
            // 计算当前时间段的时刻范围
            TimeSlot timeSlot = calculateTimeSlot(strategy);

            // 提取当前时间段的能源数据
            double[] periodLoadData = extractPeriodData(loadData, timeSlot);
            double[] periodPvData = extractPeriodData(pvData, timeSlot);

            // 设置初始SOC
            params.setSocIni(previousFinalSOC);
            params.setDeltaT(deltaT);
            params.setCount(timeSlot.getTotalMoments());

            // 执行当前时段优化
            PeriodOptimizationResult periodResult = optimizePeriod(strategy, periodLoadData,
                    periodPvData, params);

            // 保存结果并更新SOC
            fullResult.add(periodResult);
            previousFinalSOC = periodResult.getFinalSOC();
        }

        // 5. 汇总全时段结果
        printFullResultSummary(fullResult);
        // 输出详细结果（每个时刻的变量值）
        printFullResultDetail(fullResult);

        return fullResult;
    }

    /**
     * 构建模拟响应DTO
     */
    private SimulationRspDTO buildSimulationRspDTO(List<PeriodOptimizationResult> fullResult) {
        SimulationRspDTO rspDTO = new SimulationRspDTO();

        // 计算汇总统计数据
        double totalPV = 0, totalZQ = 0, totalCharge = 0, totalDischarge = 0;
        double totalBuy = 0, totalPkk = 0, totalSell = 0, totalLoad = 0;
        double totalPrice = 0;
        int priceCount = 0;
        double totalPVMoney = 0, totalZQMoney = 0, totalBuyMoney = 0, totalPkkMoney = 0, totalLoadMoney = 0;
        double totalChargeMoney = 0, totalDischargeMoney = 0, totalSellMoney = 0;

        // 收集所有时刻的详细数据用于曲线绘制
        List<PowerValueDTO> storageList = new ArrayList<>();
        List<PowerValueDTO> biogasList = new ArrayList<>();
        List<PowerValueDTO> controlList = new ArrayList<>();
        List<PowerValueDTO> electricList = new ArrayList<>();

        List<PowerValueDTO> storagePriceList = new ArrayList<>();
        List<PowerValueDTO> biogasPriceList = new ArrayList<>();
        List<PowerValueDTO> controlPriceList = new ArrayList<>();
        List<PowerValueDTO> electricPriceList = new ArrayList<>();
        List<PowerValueDTO> pvPriceList = new ArrayList<>();
        List<PowerValueDTO> loadPriceList = new ArrayList<>();

        List<PowerValueDTO> meanPriceList = new ArrayList<>();
        List<PowerValueDTO> sumPriceList = new ArrayList<>();

        for (PeriodOptimizationResult period : fullResult) {
            // 累加统计数据
            totalPV += period.getTotalPV();
            totalPVMoney += period.getTotalPV() * period.getPrice();
            totalZQ += period.getTotalZQ();
            totalZQMoney += period.getTotalZQ() * period.getPrice();
            totalCharge += period.getTotalCharge();
            totalChargeMoney += period.getTotalCharge() * period.getPrice();
            totalDischarge += period.getTotalDischarge();
            totalDischargeMoney += period.getTotalDischarge() * period.getPrice();
            totalBuy += period.getTotalBuy();
            totalBuyMoney += period.getTotalBuy() * period.getPrice();
            totalPkk += period.getTotalPkk();
            totalPkkMoney += period.getTotalPkk() * period.getPrice();
            totalSell += period.getTotalSell();
            totalSellMoney += period.getTotalSell() * PRICE;
            totalLoad += period.getTotalLoad();
            totalLoadMoney += period.getTotalLoad() * period.getPrice();

            // 处理每个时刻的详细数据
            for (MomentResult moment : period.getMomentResults()) {
                PowerValueDTO storageDto = new PowerValueDTO();
                storageDto.setTime(moment.getMoment());
                storageDto.setValue(moment.getPdis() - moment.getPch()); // 储能净功率（放电为正，充电为负）
                storageList.add(storageDto);

                PowerValueDTO biogasDto = new PowerValueDTO();
                biogasDto.setTime(moment.getMoment());
                biogasDto.setValue(moment.getZq());
                biogasList.add(biogasDto);

                PowerValueDTO controlDto = new PowerValueDTO();
                controlDto.setTime(moment.getMoment());
                controlDto.setValue(moment.getPkk());
                controlList.add(controlDto);

                PowerValueDTO electricDto = new PowerValueDTO();
                electricDto.setTime(moment.getMoment());
                electricDto.setValue(moment.getPbuy() - moment.getPsell()); // 电网净功率（购电为正，售电为负）
                electricList.add(electricDto);

                PowerValueDTO storagePriceDto = new PowerValueDTO();
                storagePriceDto.setTime(moment.getMoment());
                storagePriceDto.setValue(moment.getPch() * period.getPrice() * deltaT);
                storagePriceList.add(storagePriceDto);

                PowerValueDTO biogasPriceDto = new PowerValueDTO();
                biogasPriceDto.setTime(moment.getMoment());
                biogasPriceDto.setValue(moment.getZq() * PRICE * deltaT);
                biogasPriceList.add(biogasPriceDto);

                PowerValueDTO controlPriceDto = new PowerValueDTO();
                controlPriceDto.setTime(moment.getMoment());
                controlPriceDto.setValue(moment.getPkk() * period.getPrice() * deltaT);
                controlPriceList.add(controlPriceDto);

                PowerValueDTO electricPriceDto = new PowerValueDTO();
                electricPriceDto.setTime(moment.getMoment());
                electricPriceDto.setValue(moment.getPbuy() * period.getPrice() * deltaT);
                electricPriceList.add(electricPriceDto);

                PowerValueDTO pvPriceDto = new PowerValueDTO();
                pvPriceDto.setTime(moment.getMoment());
                pvPriceDto.setValue(moment.getPv() * PRICE * deltaT);
                pvPriceList.add(pvPriceDto);

                PowerValueDTO loadPriceDto = new PowerValueDTO();
                loadPriceDto.setTime(moment.getMoment());
                loadPriceDto.setValue(moment.getLoad() * period.getPrice() * deltaT);
                loadPriceList.add(loadPriceDto);

                PowerValueDTO meanPriceDto = new PowerValueDTO();
                meanPriceDto.setTime(moment.getMoment());
                meanPriceDto.setValue((moment.getPbuy() * period.getPrice() - moment.getPsell() * PRICE) / (moment.getLoad() + moment.getPkk()));
                meanPriceList.add(meanPriceDto);

                PowerValueDTO sumPriceDto = new PowerValueDTO();
                sumPriceDto.setTime(moment.getMoment());
                sumPriceDto.setValue((moment.getPbuy() * period.getPrice() - moment.getPsell() * PRICE) * deltaT);
                sumPriceList.add(sumPriceDto);
            }
        }

        // 设置汇总统计数据
        rspDTO.setPowerGeneration(totalPV + totalZQ); // 日发电量 = 光伏 + 沼气
        rspDTO.setPowerGenerationValue(totalPVMoney + totalZQMoney);
        rspDTO.setPowerSale(totalSell); // 日售电量
        rspDTO.setPowerSaleValue(totalSellMoney);
        rspDTO.setPowerPurchase(totalBuy); // 日购电量
        rspDTO.setPowerPurchaseValue(totalBuyMoney);
//        rspDTO.setPowerConsumption(totalPV + totalZQ - totalSell + totalBuy); // 日用电量 = 发电-上网+购电
//        rspDTO.setPowerConsumptionValue(totalPVMoney + totalZQMoney - totalSellMoney + totalBuyMoney);
//        rspDTO.setMeanValue((rspDTO.getPowerConsumptionValue() / rspDTO.getPowerConsumption())); //（分时电量*分时电价+分时电量*分时电价+...）/总电量
        double totalSellIncome = totalSell * PRICE; // 总售电收入
        double totalConsumption = totalLoad + totalPkk; // 总用电量
        double meanPrice = (totalBuyMoney - totalSellIncome) / totalConsumption; // 平均用电价格
        System.out.println("平均用电价格：" + meanPrice);
        rspDTO.setPowerConsumption(totalLoad + totalPkk); // 用电量 = 不可控负荷+可控负荷
        rspDTO.setPowerConsumptionValue(totalBuyMoney - totalSellIncome); // 日用电成本  = 购电-售电
        rspDTO.setMeanValue(meanPrice); //  用电均价 = 日用电成本 /用电量

        rspDTO.setPvGenerationDay(totalPV); // 当日光伏发电量
        rspDTO.setPvCarbonDay(totalPV * 0.997);
        rspDTO.setBiogasGenerationDay(totalZQ); // 当日沼气发电量
        rspDTO.setBiogasCarbonDay(totalZQ * 6.6);
        rspDTO.setPvGenerationSum(totalPV);
        rspDTO.setPvCarbonDaySum(totalPV * 0.997);
        rspDTO.setBiogasGenerationSum(totalZQ);
        rspDTO.setBiogasCarbonDaySum(totalZQ * 6.6);

        // 设置曲线数据
        rspDTO.setStorageList(storageList);
        rspDTO.setBiogasList(biogasList);
        rspDTO.setControlList(controlList);
        rspDTO.setElectricList(electricList);

        rspDTO.setStoragePriceList(storagePriceList);
        rspDTO.setBiogasPriceList(biogasPriceList);
        rspDTO.setControlPriceList(controlPriceList);
        rspDTO.setElectricPriceList(electricPriceList);
        rspDTO.setPvPriceList(pvPriceList);
        rspDTO.setLoadPriceList(loadPriceList);

        rspDTO.setMeanPriceList(meanPriceList);
        rspDTO.setSumPriceList(sumPriceList);

        return rspDTO;
    }

    /**
     * 输出全时段汇总结果（统计数据）
     */
    private static void printFullResultSummary(List<PeriodOptimizationResult> fullResult) {
        System.out.println("==================== 全时段优化汇总结果 ====================");
        System.out.printf("%-8s %-8s %-8s %-8s %-8s %-8s %-8s %-8s %-8s %-8s%n",
                "时间段", "最终SOC", "光伏总量", "沼气总量", "充电总量", "放电总量", "购电总量", "售电总量", "可控负荷总量", "可再生占比");
        System.out.println("-----------------------------------------------------------------------------------------------------------");

        // 汇总全时段数据
        double totalPV = 0, totalZQ = 0, totalCharge = 0, totalDischarge = 0;
        double totalBuy = 0, totalPkk = 0, totalSell = 0;

        for (PeriodOptimizationResult period : fullResult) {
            System.out.printf("%-10s %-10.1f %-10.1f %-10.1f %-10.1f %-10.1f %-10.1f %-10.1f %-10.1f %-8.1f%%%n",
                    period.getPeriodName(),
                    period.getFinalSOC(),
                    period.getTotalPV(),
                    period.getTotalZQ(),
                    period.getTotalCharge(),
                    period.getTotalDischarge(),
                    period.getTotalBuy(),
                    period.getTotalSell(),
                    period.getTotalPkk(),
                    period.getRenewableRatio()
            );

            // 累加全时段数据
            totalPV += period.getTotalPV();
            totalZQ += period.getTotalZQ();
            totalCharge += period.getTotalCharge();
            totalDischarge += period.getTotalDischarge();
            totalBuy += period.getTotalBuy();
            totalPkk += period.getTotalPkk();
            totalSell += period.getTotalSell();
        }

        // 全时段可再生能源占比
        double totalLoad = totalPkk + fullResult.stream()
                .flatMap(p -> Arrays.stream(p.getMomentResults()))
                .mapToDouble(MomentResult::getLoad)
                .sum() * 0.25;
        double fullRenewableRatio = (totalPV + totalZQ) / totalLoad * 100;

        System.out.println("-----------------------------------------------------------------------------------------------------------");
        System.out.printf("%-10s %-10.1f %-10.1f %-10.1f %-10.1f %-10.1f %-10.1f %-10.1f %-10.1f %-8.1f%%%n",
                "全时段汇总",
                fullResult.get(fullResult.size() - 1).getFinalSOC(),
                totalPV, totalZQ, totalCharge, totalDischarge, totalBuy, totalSell, totalPkk, fullRenewableRatio);
        System.out.println("============================================================");
    }

    /**
     * 输出全时段详细结果（每个时刻的变量值）
     */
    private static void printFullResultDetail(List<PeriodOptimizationResult> fullResult) {
        System.out.println("\n==================== 全时段详细结果 ====================");
        for (PeriodOptimizationResult period : fullResult) {
            System.out.println("\n【" + period.getPeriodName() + "】");
            System.out.printf("%-5s %-5s %-4s %-5s %-5s %-5s %-4s %-3s %-5s %-4s%n",
                    "时刻", "光伏", "沼气", "充电", "放电", "购电", "售电", "可控负荷", "不可控负荷", "SOC");
            System.out.println("---------------------------------------------------------------------");

            for (MomentResult moment : period.getMomentResults()) {
                System.out.printf("%-6s %-6.1f %-6.1f %-6.1f %-6.1f %-6.1f %-6.1f %-6.1f %-8.1f %-6.1f%n",
                        moment.getMoment(),
                        moment.getPv(),
                        moment.getZq(),
                        moment.getPch(),
                        moment.getPdis(),
                        moment.getPbuy(),
                        moment.getPsell(),
                        moment.getPkk(),
                        moment.getLoad(),
                        moment.getSoc()
                );
            }
        }
    }

    /**
     * 生成模拟数据
     */
    private Map<String, Object> generateSimulationData(SimulationReqDTO dto) {
        Map<String, Object> simulationData = new HashMap<>();

        // 生成0-12点的负荷数据（48个时刻，每15分钟一个点）
        double[] loadData = generateLoadData();
        double[] pvData = generatePvData();
        double initialSOC = 20.0; // 初始SOC为20kWh

        // 系统参数
        Map<String, Double> systemParams = new HashMap<>();
        systemParams.put("socMax", dto.getStorageRate());
        systemParams.put("socMin", dto.getStorageRate() * 0.1);
        systemParams.put("pChMax", dto.getStorageRate());
        systemParams.put("pDisMax", dto.getStorageRate());
        systemParams.put("pkkMax", dto.getLoadUpLimit());
        systemParams.put("pkkMin", dto.getLoadDownLimit());
        systemParams.put("pzqMax", dto.getBiogasRate() * 0.8);
        systemParams.put("pvMax", null == dto.getPvRate() ? PV_MAX : dto.getPvRate());

        simulationData.put("loadData", loadData);
        simulationData.put("pvData", pvData);
        simulationData.put("initialSOC", initialSOC);
        simulationData.put("systemParams", systemParams);

        return simulationData;
    }

    /**
     * 生成负荷数据 - 模拟典型的日负荷曲线
     */
    private double[] generateLoadData() {
        double[] loadData = new double[TOTAL_T + 1]; // 96个点（0-95）

//        // 0-6点：夜间负荷较低且平稳
//        for (int i = 0; i <= 23; i++) { // 0-6点共24个点
//            // 基础负荷80-100kW，加上随机波动
//            loadData[i] = 10 + Math.random() * 20;
//        }
//
//        // 6-12点：早晨到中午负荷逐渐上升
//        for (int i = 24; i <= 47; i++) { // 6-12点共24个点
//            // 负荷从100kW逐渐上升到140kW
//            double progress = (i - 24) / 23.0; // 0到1的进度
//            loadData[i] = 10 + progress * 40 + Math.random() * 20;
//        }
//
//        // 12-18点：白天高峰时段
//        for (int i = 48; i <= 71; i++) { // 12-18点共24个点
//            // 负荷维持在较高水平130-150kW
//            loadData[i] = 10 + Math.random() * 20;
//        }
//
//        // 18-24点：晚上负荷逐渐下降
//        for (int i = 72; i <= 95; i++) { // 18-24点共24个点
//            // 负荷从140kW逐渐下降到90kW
//            double progress = (i - 72) / 23.0; // 0到1的进度
//            loadData[i] = 10 + Math.random() * 20;
//        }

        return loadData;
    }

    /**
     * 生成光伏数据 - 模拟典型的光伏发电曲线
     */
    private double[] generatePvData() {
        double[] pvData = new double[TOTAL_T + 1];

//        // 0-6点：夜间无光伏
//        for (int i = 0; i <= 23; i++) {
//            pvData[i] = 0.0;
//        }
//
//        // 6-12点：光伏从0逐渐增加到峰值
//        for (int i = 24; i <= 47; i++) {
//            // 6点开始有光照，12点达到峰值
//            double hourProgress = (i - 24) / 23.0 * 6; // 从0到6小时
//            pvData[i] = calculatePvValue(hourProgress);
//        }
//
//        // 12-18点：光伏从峰值逐渐减少
//        for (int i = 48; i <= 71; i++) {
//            // 12点达到峰值，18点降到0
//            double hourProgress = 6 - (i - 48) / 23.0 * 6; // 从6到0小时
//            pvData[i] = calculatePvValue(hourProgress);
//        }
//
//        // 18-24点：夜间无光伏
//        for (int i = 72; i <= 95; i++) {
//            pvData[i] = 0.0;
//        }

        return pvData;
    }

    /**
     * 根据小时进度计算光伏值
     */
    private double calculatePvValue(double hourProgress) {
        double pvValue;
        if (hourProgress <= 1) {
            // 6-7点：缓慢上升
            pvValue = 50 * hourProgress;
        } else if (hourProgress <= 4) {
            // 7-10点：快速上升
            pvValue = 50 + (150 - 50) * ((hourProgress - 1) / 3);
        } else {
            // 10-12点/12-14点：接近峰值
            pvValue = 150 + (50) * ((hourProgress - 4) / 2);
        }

        // 添加随机波动（±10%）
        pvValue = pvValue * (0.95 + Math.random() * 0.1);
        return Math.min(pvValue, PV_MAX); // 不超过上限
    }

    /**
     * 从数据库加载策略配置
     */
    private List<TimePeriodStrategy> loadStrategiesFromDB(String areaId) {
        List<TimePeriodStrategy> strategies = new ArrayList<>();
        ResultData<List<EconomicStrategyVo>> strategyResult = microgridConfigDubbo.strategyList(areaId);
        if (!strategyResult.isSuccess() || strategyResult.getData() == null) {
            throw new BusinessException("无法从数据库加载策略配置");
        }

        for (EconomicStrategyVo strategyVo : strategyResult.getData()) {
            TimePeriodStrategy strategy = convertToTimePeriodStrategy(strategyVo);
            strategies.add(strategy);
        }
        return strategies;
    }

    /**
     * 将EconomicStrategyVo转换为TimePeriodStrategy
     */
    private TimePeriodStrategy convertToTimePeriodStrategy(EconomicStrategyVo strategyVo) {
        TimePeriodStrategy strategy = new TimePeriodStrategy();
        strategy.setName(strategyVo.getRegulationTarget());
        strategy.setStartHour(parseTimeToHour(strategyVo.getStartTime()));
        strategy.setStartMinute(parseTimeToMinute(strategyVo.getStartTime()));
        strategy.setEndHour(parseTimeToHour(strategyVo.getEndTime()));
        strategy.setEndMinute(parseTimeToMinute(strategyVo.getEndTime()));
        strategy.setPrice(strategyVo.getElectricityPrice() != null ? strategyVo.getElectricityPrice() : 0.3);

        // 设置目标项和权重
        Set<ObjectiveItem> enabledObjectives = new HashSet<>();
        Map<ObjectiveItem, Double> objectiveWeights = new HashMap<>();

        for (EconomicStrategyInfoDTO strategyInfoDTO : strategyVo.getEconomicStrategyInfos()) {
            ObjectiveItem objectiveItem = ObjectiveItem.getObjectiveItem(
                    strategyInfoDTO.getRegulationResource(),
                    strategyInfoDTO.getTargetStatus()
            );

            if (objectiveItem != null) {
                enabledObjectives.add(objectiveItem);
                objectiveWeights.put(objectiveItem, (PRIORITY - strategyInfoDTO.getPriority()) * WEIGHT);
                //增加权重转换逻辑
                if (objectiveItem.name().contains("MIN")){
                    objectiveWeights.put(objectiveItem, (3 + strategyInfoDTO.getPriority()) * WEIGHT);
                }
            }
        }

        strategy.setEnabledObjectives(enabledObjectives);
        strategy.setObjectiveWeights(objectiveWeights);

        // 设置约束项
        Set<ConstraintItem> enabledConstraints = new HashSet<>();
        enabledConstraints.add(ConstraintItem.POWER_BALANCE);
        enabledConstraints.add(ConstraintItem.CHARGE_DISCHARGE_MUTEX);
        enabledConstraints.add(ConstraintItem.SOC_LIMIT);
        enabledConstraints.add(ConstraintItem.SOC_SMOOTH);
        //enabledConstraints.add(ConstraintItem.BUY_SELL_MUTEX);
        // 根据策略类型添加特定约束
        String target = strategyVo.getRegulationTarget();
        if (target.contains("STORAGE") || target.contains("储能")) {
            enabledConstraints.add(ConstraintItem.DISABLE_ZQ);
            enabledConstraints.add(ConstraintItem.CHARGE_FIX);
            //enabledConstraints.add(ConstraintItem.CHARGE_SMOOTH);
            //enabledConstraints.add(ConstraintItem.SOC_SMOOTH);
            enabledObjectives.add(ObjectiveItem.MAX_SOC);
        } else if (target.contains("SWITCH") || target.contains("切换")) {
            enabledConstraints.add(ConstraintItem.LOAD_DOWN);
            if (enabledObjectives.contains(MIN_ZQ) || enabledObjectives.contains(MAX_ZQ)){
                enabledConstraints.add(ConstraintItem.ZQ_ADJUSTABLE);
            }else {
                enabledConstraints.add(ConstraintItem.DISABLE_ZQ);
            }
            if (!enabledObjectives.contains(MAX_SOC) && !enabledObjectives.contains(MIN_DISCHARGE)){
                enabledConstraints.add(ConstraintItem.DISABLE_DISCHARGE);
            }
            enabledObjectives.add(MIN_BUY);
            enabledObjectives.add(MIN_SELL);
        }

        strategy.setEnabledConstraints(enabledConstraints);

        return strategy;
    }

    /**
     * 优化单个时间段
     */
    private PeriodOptimizationResult optimizePeriod(TimePeriodStrategy strategy,
                                                    double[] loadData, double[] pvData,
                                                    SystemParameters params) {

        ExpressionsBasedModel model = new ExpressionsBasedModel();
        int T = params.getCount();

        // 创建变量包
        VariableBundle variables = createVariables(model, T, params);

        // 固定光伏功率
        for (int i = 0; i <= T; i++) {
            // 链式过长，空指针风险 todo
            variables.getPpv()[i].lower(pvData[i]).upper(pvData[i]);
        }

        // 添加约束条件
        addConstraints(model, variables, loadData, pvData, strategy, params);

        // 添加目标函数
        addObjectives(model, variables, strategy, params);

        // 求解
        Optimisation.Result result = model.minimise();

        // 提取结果
        return extractPeriodResult(strategy, variables, result, loadData, pvData, params);
    }

    /**
     * 创建优化变量
     */
    private VariableBundle createVariables(ExpressionsBasedModel model, int T, SystemParameters params) {
        VariableBundle bundle = new VariableBundle(T);

        Variable[] Pch = new Variable[T + 1];
        Variable[] Pdis = new Variable[T + 1];
        Variable[] Pbuy = new Variable[T + 1];
        Variable[] Pkk = new Variable[T + 1];
        Variable[] Ppv = new Variable[T + 1];
        Variable[] Pzq = new Variable[T + 1];
        Variable[] Psell = new Variable[T + 1];
        Variable[] SOC = new Variable[T + 2];
        Variable[] isCharging = new Variable[T + 1];

        for (int i = 0; i <= T; i++) {
            Pch[i] = model.addVariable("Pch_" + i).lower(0).upper(params.getPChMax());
            Pdis[i] = model.addVariable("Pdis_" + i).lower(0).upper(params.getPDisMax());
            Pbuy[i] = model.addVariable("Pbuy_" + i).lower(PBUY_MIN).upper(PBUY_MAX);
            Pkk[i] = model.addVariable("Pkk_" + i).lower(params.getPkkMin()).upper(params.getPkkMax());
            Ppv[i] = model.addVariable("Ppv_" + i).lower(0).upper(params.getPvMax());
            Pzq[i] = model.addVariable("Pzq_" + i).lower(params.getPzqMax() * 0.3).upper(params.getPzqMax());
            Psell[i] = model.addVariable("Psell_" + i).lower(0).upper(PSELL_MAX);
            isCharging[i] = model.addVariable("ChargeFlag_" + i).lower(0).upper(1).integer(true);
        }

        for (int i = 0; i <= T + 1; i++) {
            SOC[i] = model.addVariable("SOC_" + i).lower(params.getSocMin()).upper(params.getSocMax());
        }

        // 设置到bundle中
        bundle.setPch(Pch);
        bundle.setPdis(Pdis);
        bundle.setPbuy(Pbuy);
        bundle.setPkk(Pkk);
        bundle.setPpv(Ppv);
        bundle.setPzq(Pzq);
        bundle.setPsell(Psell);
        bundle.setSOC(SOC);
        bundle.setIsCharging(isCharging);

        return bundle;
    }

    /**
     * 添加约束条件
     * todo 参数没有注释，参数过多，一般三个
     */
    private void addConstraints(ExpressionsBasedModel model, VariableBundle variables,
                                double[] loadData, double[] pvData, TimePeriodStrategy strategy,
                                SystemParameters params) {

        int T = params.getCount();
        double deltaT = params.getDeltaT();

        // 1. 电力平衡约束
        ConstraintImplementor.addPowerBalanceConstraint(model, variables, loadData);

        // 2. SOC递推约束
        model.addExpression("SOC_Initial")
                .set(variables.getSOC()[0], 1.0)
                .lower(params.getSocIni()).upper(params.getSocIni());

        for (int i = 0; i <= T; i++) {
            Expression socUpdate = model.addExpression("SOC_Update_" + i)
                    .lower(0).upper(0);
            socUpdate.set(variables.getSOC()[i + 1], 1.0);
            socUpdate.set(variables.getSOC()[i], -1.0);
            socUpdate.set(variables.getPch()[i], -etaCh * deltaT);
            socUpdate.set(variables.getPdis()[i], deltaT / etaDis);
        }

        // 3. 充放电互斥约束
        for (int i = 0; i <= T; i++) {
            Variable isCharging = variables.getIsCharging()[i];
            model.addExpression("ChargeLimit_" + i)
                    .set(variables.getPch()[i], 1.0)
                    .set(isCharging, -PCH_MAX)
                    .upper(0);
            model.addExpression("DischargeLimit_" + i)
                    .set(variables.getPdis()[i], 1.0)
                    .set(isCharging, PDIS_MAX)
                    .upper(PDIS_MAX);
        }

        // 4. 根据策略添加特定约束
        if (strategy.getEnabledConstraints().contains(ConstraintItem.DISABLE_ZQ)) {
            // 禁止沼气发电
            for (int i = 0; i <= T; i++) {
                variables.getPzq()[i].lower(0.0).upper(0.0);
            }
        }

        if (strategy.getEnabledConstraints().contains(ConstraintItem.CHARGE_FIX)) {
            double smoothThreshold = 0.0; // 功率变化阈值（±20）

            // 先设置充电功率变量为整数类型并向上取整
            for (int i = 0; i <= T; i++) {
                variables.getPch()[i].integer(true); // 设置为整数变量
                // 如果需要向上取整，可以调整下界为ceil(原下界)
                double lowerBound = variables.getPch()[i].getLowerLimit().doubleValue();
                if (lowerBound > Double.NEGATIVE_INFINITY) {
                    variables.getPch()[i].lower(Math.ceil(lowerBound));
                }
            }

            for (int i = 1; i <= T; i++) { // 从第1时刻开始（与上一时刻比较）
                Expression chargeSmooth = model.addExpression("ChargeSmooth_" + i)
                        .set(variables.getPch()[i], 1.0)
                        .set(variables.getPch()[i - 1], -1.0)
                        .lower(-smoothThreshold) // 变化 ≥ -20
                        .upper(smoothThreshold); // 变化 ≤ 20
            }
        }

        if (strategy.getEnabledConstraints().contains(ConstraintItem.ZQ_ADJUSTABLE)) {
            // 沼气调节约束
            for (int i = 0; i <= T; i++) {
                model.addExpression("BiogasAdjust_" + i)
                        .set(variables.getPzq()[i], 1.0)
                        .upper(params.getPzqMax());
            }
        }

        if (strategy.getEnabledConstraints().contains(ConstraintItem.LOAD_DOWN)) {
            // 降负荷优先约束
            double EPS = 1e-3;
            for (int i = 0; i <= T; i++) {
                Expression loadFirstBuy = model.addExpression("LoadFirstBuy_" + i)
                        .set(variables.getPkk()[i], 1.0)
                        .set(variables.getPbuy()[i], params.getPkkMin())
                        .lower(params.getPkkMin() - EPS);
            }
        }

        // 5. 充电功率平滑约束（新增）
        if (strategy.getEnabledConstraints().contains(ConstraintItem.CHARGE_SMOOTH)) {
            double maxChargeChange = 10.0; // 允许的最大充电功率变化（kW）
            for (int i = 1; i <= T; i++) {
                Expression chargeSmooth = model.addExpression("ChargeSmooth_" + i)
                        .lower(-maxChargeChange).upper(maxChargeChange);
                chargeSmooth.set(variables.getPch()[i], 1.0);
                chargeSmooth.set(variables.getPch()[i - 1], -1.0);
            }
            // 初始充电功率约束
            model.addExpression("InitialChargeMin")
                    .set(variables.getPch()[0], 1.0)
                    .lower(30.0);
        }

        // 6. SOC平滑约束（新增）
        if (strategy.getEnabledConstraints().contains(ConstraintItem.SOC_SMOOTH)) {
            double maxSOCChange = 30.0; // 允许的最大SOC变化（kWh）
            for (int i = 1; i <= T; i++) {
                Expression socSmooth = model.addExpression("SOCSmooth_" + i)
                        .lower(-maxSOCChange).upper(maxSOCChange);
                socSmooth.set(variables.getSOC()[i], 1.0);
                socSmooth.set(variables.getSOC()[i - 1], -1.0);
            }
        }

        if (strategy.getEnabledConstraints().contains(ConstraintItem.DISABLE_DISCHARGE)) {
            for (int i = 0; i <= T; i++) {
                Variable pdis = variables.getPdis()[i];
                // 强制放电功率=0：下限=上限=0
                pdis.lower(0.0);
                pdis.upper(0.0);
                // 可选：添加约束表达式（便于调试）
                Expression disableDischarge = model.addExpression("DisableDischarge_" + i)
                        .set(pdis, 1.0)
                        .lower(0.0)
                        .upper(0.0);
            }
        }

        // 购电售电互斥约束（使用0-1变量和big-M方法）
        if (strategy.getEnabledConstraints().contains(ConstraintItem.BUY_SELL_MUTEX)) {
            double M = Math.max(PBUY_MAX, PSELL_MAX) + 1.0; // big-M值，取购电和售电最大值+1

            for (int i = 0; i <= T; i++) {
                // 创建0-1变量：0表示购电模式，1表示售电模式
                Variable gridModeFlag = model.addVariable("GridModeFlag_" + i)
                        .lower(0).upper(1).integer(true);

                // 约束1：如果gridModeFlag=0（购电模式），则售电必须为0
                model.addExpression("SellZeroWhenBuy_" + i)
                        .set(variables.getPsell()[i], 1.0)
                        .set(gridModeFlag, -M) // 当flag=0时，-M*0=0，约束为Psell <= 0
                        .upper(0);

                // 约束2：如果gridModeFlag=1（售电模式），则购电必须为0
                model.addExpression("BuyZeroWhenSell_" + i)
                        .set(variables.getPbuy()[i], 1.0)
                        .set(gridModeFlag, M) // 当flag=1时，M*1=M，约束为Pbuy <= M
                        .upper(M);

                // 约束3：确保flag变量与电网功率关联
                // 如果有购电，则flag必须为0；如果有售电，则flag必须为1
                model.addExpression("ForceFlagZeroWhenBuy_" + i)
                        .set(variables.getPbuy()[i], 1.0)
                        .set(gridModeFlag, -M)
                        .upper(0);

                model.addExpression("ForceFlagOneWhenSell_" + i)
                        .set(variables.getPsell()[i], 1.0)
                        .set(gridModeFlag, M)
                        .upper(M);
            }
        }

    }

    /**
     * 添加目标函数
     */
    private void addObjectives(ExpressionsBasedModel model, VariableBundle variables,
                               TimePeriodStrategy strategy, SystemParameters params) {

        ObjectiveImplementor objectiveImpl = new ObjectiveImplementor(params.getDeltaT());
        objectiveImpl.addObjectivesByStrategy(model, variables,
                strategy.getEnabledObjectives(), strategy.getObjectiveWeights());
    }

    /**
     * 提取单个时间段的结果
     */
    private PeriodOptimizationResult extractPeriodResult(TimePeriodStrategy strategy,
                                                         VariableBundle variables,
                                                         Optimisation.Result result,
                                                         double[] loadData, double[] pvData,
                                                         SystemParameters params) {

        int T = params.getCount();
        double deltaT = params.getDeltaT();

        // 提取每个时刻的变量值
        MomentResult[] momentResults = new MomentResult[T + 1];

        for (int i = 0; i <= T; i++) {
            MomentResult moment = new MomentResult();

            // 计算当前时间
            int totalMinutes = strategy.getStartMinute() + i * 15;
            int currentHour = strategy.getStartHour() + (totalMinutes / 60);
            int currentMinute = totalMinutes % 60;
            String timeStr = String.format("%02d:%02d", currentHour, currentMinute);

            moment.setMoment(timeStr);
            moment.setPv(pvData[i]);
            moment.setZq(getVariableValue(variables.getPzq()[i], result));
            moment.setPch(getVariableValue(variables.getPch()[i], result));
            moment.setPdis(getVariableValue(variables.getPdis()[i], result));
            moment.setPbuy(getVariableValue(variables.getPbuy()[i], result));
            moment.setPkk(getVariableValue(variables.getPkk()[i], result));

            moment.setSoc(getVariableValue(variables.getSOC()[i], result));
            moment.setPsell(getVariableValue(variables.getPsell()[i], result));
            moment.setLoad(loadData[i]);

            momentResults[i] = moment;
        }

        // 计算统计数据
        double totalPV = 0, totalZQ = 0, totalCharge = 0, totalDischarge = 0;
        double totalBuy = 0, totalPkk = 0, totalLoad = 0, totalSell = 0;

        for (int i = 0; i < T; i++) {
            totalPV += pvData[i] * deltaT;
            totalZQ += getVariableValue(variables.getPzq()[i], result) * deltaT;
            totalCharge += getVariableValue(variables.getPch()[i], result) * deltaT;
            totalDischarge += getVariableValue(variables.getPdis()[i], result) * deltaT;
            totalBuy += getVariableValue(variables.getPbuy()[i], result) * deltaT;
            totalPkk += getVariableValue(variables.getPkk()[i], result) * deltaT;
            totalLoad += loadData[i] * deltaT;
            totalSell += getVariableValue(variables.getPsell()[i], result) * deltaT;
        }

        double renewableRatio = (totalPV + totalZQ) / (totalLoad + totalPkk) * 100;
        double finalSOC = getVariableValue(variables.getSOC()[T + 1], result);

        return new PeriodOptimizationResult(
                strategy.getName(), momentResults, finalSOC,
                totalPV, totalZQ, totalCharge, totalDischarge,
                totalBuy, totalPkk, renewableRatio, totalSell, totalLoad, strategy.getPrice()
        );
    }

    /**
     * 获取变量值
     */
    private double getVariableValue(Variable variable, Optimisation.Result result) {
        if (result == null || variable == null) {
            return 0.0;
        }
        return variable.getValue() != null ? variable.getValue().doubleValue() : 0.0;
    }

    // ===================== 辅助方法 =====================

    private TimeSlot calculateTimeSlot(TimePeriodStrategy strategy) {
        int startTotalMinutes = strategy.getStartHour() * 60 + strategy.getStartMinute();
        int endTotalMinutes = strategy.getEndHour() * 60 + strategy.getEndMinute();
        int totalMoments = (endTotalMinutes - startTotalMinutes) / 15;
        return new TimeSlot(strategy.getStartHour(), strategy.getStartMinute(),
                strategy.getEndHour(), strategy.getEndMinute(), totalMoments);
    }

    private double[] extractPeriodData(double[] fullData, TimeSlot timeSlot) {
        int startIndex = timeSlot.getStartHour() * 4 + timeSlot.getStartMinute() / 15;
        int length = timeSlot.getTotalMoments() + 1;
        return Arrays.copyOfRange(fullData, startIndex, startIndex + length);
    }

    private SystemParameters prepareSystemParameters(Map<String, Double> systemParams) {
        SystemParameters params = new SystemParameters();
        params.setSocMax(systemParams.getOrDefault("socMax", SOC_MAX));
        params.setSocMin(systemParams.getOrDefault("socMin", SOC_MIN));
        params.setPChMax(systemParams.getOrDefault("pChMax", PCH_MAX));
        params.setPDisMax(systemParams.getOrDefault("pDisMax", PDIS_MAX));
        params.setPkkMax(systemParams.getOrDefault("pkkMax", PKK_MAX));
        params.setPkkMin(systemParams.getOrDefault("pkkMin", PKK_MIN));
        params.setPzqMax(systemParams.getOrDefault("pzqMax", BIOGAS_MAX));
        params.setPvMax(systemParams.getOrDefault("pvMax", PV_MAX));
        return params;
    }

    private int parseTimeToHour(String timeString) {
        if (timeString == null) {
            return 0;
        }
        try {
            String[] parts = timeString.split(":");
            return Integer.parseInt(parts[0]);
        } catch (Exception e) {
            return 0;
        }
    }

    private int parseTimeToMinute(String timeString) {
        if (timeString == null) {
            return 0;
        }
        try {
            String[] parts = timeString.split(":");
            return parts.length > 1 ? Integer.parseInt(parts[1]) : 0;
        } catch (Exception e) {
            return 0;
        }
    }

    // ===================== 内部类定义 =====================

    private static class TimePeriodStrategy {
        private String name;
        private int startHour;
        private int startMinute;
        private int endHour;
        private int endMinute;
        private Set<ObjectiveItem> enabledObjectives;
        private Set<ConstraintItem> enabledConstraints;
        private Map<ObjectiveItem, Double> objectiveWeights;
        private double price;

        // Getters and setters
        public String getName() { return name; }
        public void setName(String name) { this.name = name; }
        public int getStartHour() { return startHour; }
        public void setStartHour(int startHour) { this.startHour = startHour; }
        public int getStartMinute() { return startMinute; }
        public void setStartMinute(int startMinute) { this.startMinute = startMinute; }
        public int getEndHour() { return endHour; }
        public void setEndHour(int endHour) { this.endHour = endHour; }
        public int getEndMinute() { return endMinute; }
        public void setEndMinute(int endMinute) { this.endMinute = endMinute; }
        public Set<ObjectiveItem> getEnabledObjectives() { return enabledObjectives; }
        public void setEnabledObjectives(Set<ObjectiveItem> enabledObjectives) { this.enabledObjectives = enabledObjectives; }
        public Set<ConstraintItem> getEnabledConstraints() { return enabledConstraints; }
        public void setEnabledConstraints(Set<ConstraintItem> enabledConstraints) { this.enabledConstraints = enabledConstraints; }
        public Map<ObjectiveItem, Double> getObjectiveWeights() { return objectiveWeights; }
        public void setObjectiveWeights(Map<ObjectiveItem, Double> objectiveWeights) { this.objectiveWeights = objectiveWeights; }
        public double getPrice() { return price; }
        public void setPrice(double price) { this.price = price; }
    }

    private static class TimeSlot {
        private int startHour;
        private int startMinute;
        private int endHour;
        private int endMinute;
        private int totalMoments;

        public TimeSlot(int startHour, int startMinute, int endHour, int endMinute, int totalMoments) {
            this.startHour = startHour;
            this.startMinute = startMinute;
            this.endHour = endHour;
            this.endMinute = endMinute;
            this.totalMoments = totalMoments;
        }

        // Getters
        public int getStartHour() { return startHour; }
        public int getStartMinute() { return startMinute; }
        public int getEndHour() { return endHour; }
        public int getEndMinute() { return endMinute; }
        public int getTotalMoments() { return totalMoments; }
    }

    private static class SystemParameters {
        private double socMax;
        private double socMin;
        private double pChMax;
        private double pDisMax;
        private double pkkMax;
        private double pkkMin;
        private double pzqMax;
        private double pvMax;
        private double socIni;
        private int count;
        private double deltaT;

        // Getters and setters
        public double getSocMax() { return socMax; }
        public void setSocMax(double socMax) { this.socMax = socMax; }
        public double getSocMin() { return socMin; }
        public void setSocMin(double socMin) { this.socMin = socMin; }
        public double getPChMax() { return pChMax; }
        public void setPChMax(double pChMax) { this.pChMax = pChMax; }
        public double getPDisMax() { return pDisMax; }
        public void setPDisMax(double pDisMax) { this.pDisMax = pDisMax; }
        public double getPkkMax() { return pkkMax; }
        public void setPkkMax(double pkkMax) { this.pkkMax = pkkMax; }
        public double getPkkMin() { return pkkMin; }
        public void setPkkMin(double pkkMin) { this.pkkMin = pkkMin; }
        public double getPzqMax() { return pzqMax; }
        public void setPzqMax(double pzqMax) { this.pzqMax = pzqMax; }
        public double getSocIni() { return socIni; }
        public void setSocIni(double socIni) { this.socIni = socIni; }
        public int getCount() { return count; }
        public void setCount(int count) { this.count = count; }
        public double getDeltaT() { return deltaT; }
        public void setDeltaT(double deltaT) { this.deltaT = deltaT; }

        public double getPvMax() {
            return pvMax;
        }
        public void setPvMax(double pvMax) {
            this.pvMax = pvMax;
        }
    }

}
