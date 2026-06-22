package ut.das.dispatch.energy.factory;

import org.ojalgo.optimisation.Expression;
import org.ojalgo.optimisation.ExpressionsBasedModel;
import org.ojalgo.optimisation.Variable;

/**
 * 约束条件实现类：包含所有可能的约束方法，根据配置动态启用
 */
public class ConstraintImplementor {

    // 通用参数（可通过构造器注入或读取配置，此处简化为常量）
    private static final double etaCh = 0.85;    // 充电效率
    private static final double etaDis = 0.85;   // 放电效率
    private static final double deltaT = 0.25;   // 时间间隔（15分钟=0.25小时）
    private static final double SOC_MIN = 10.0;  // SOC下限
    private static final double SOC_MAX = 190.0; // SOC上限
    private static final double PCH_MAX = 200.0; // 最大充电功率
    private static final double PDIS_MAX = 200.0;// 最大放电功率
    private static final double PBUY_MAX = 500.0;
    private static final double PBUY_MIN = 0.0;
    private static final double PSELL_MAX = 3500.0;
    private static final double PSELL_MIN = 0.0;
    private static final double EPS = 1;


    /**
     * 1. 电力平衡约束：供给 = 需求
     * 光伏 + 沼气 + 储能放电 + 购电 = 不可控负荷 + 储能充电 + 可控负荷 + 售电
     */
    public static void addPowerBalanceConstraint(ExpressionsBasedModel model,
                                                 VariableBundle variables,
                                                 double[] loadData) {
        int T = variables.getPch().length - 1;

        for (int i = 0; i <= T; i++) {
            // 创建不可控负荷的固定变量
            Variable fixedLoad = model.addVariable("FixedLoad_" + i)
                    .lower(loadData[i])
                    .upper(loadData[i]);

            // 严格的等式约束：发电 = 用电
            Expression balance = model.addExpression("PowerBalance_" + i)
                    .lower(0)  // 严格等式
                    .upper(0); // 严格等式

            // 发电侧（正号）
            balance.set(variables.getPpv()[i], 1.0);
            balance.set(variables.getPzq()[i], 1.0);
            balance.set(variables.getPdis()[i], 1.0);
            balance.set(variables.getPbuy()[i], 1.0);

            // 用电侧（负号）
            balance.set(variables.getPch()[i], -1.0);
            balance.set(variables.getPkk()[i], -1.0);
            balance.set(variables.getPsell()[i], -1.0);
            balance.set(fixedLoad, -1.0);  // 不可控负荷
        }
    }


    /**
     * 2. SOC限制约束：包含SOC上下限约束和递推约束
     * - 上下限：SOC_MIN ≤ SOC[i] ≤ SOC_MAX（所有时刻）
     * - 递推关系：SOC[i+1] = SOC[i] + 充电量 - 放电量（考虑效率）
     */
    public static void addSOCConstraint(ExpressionsBasedModel model, VariableBundle variables) {
        int T = variables.getPch().length - 1;

        // 2.1 SOC递推约束（每个时刻的SOC更新）
        for (int i = 0; i <= T; i++) {
            Expression socRecurrence = model.addExpression("SOC_Recurrence_" + i)
                    .lower(0).upper(0); // 等式约束：右侧=0

            // SOC[i+1] - SOC[i] - (充电量 * 效率) + (放电量 / 效率) = 0
            socRecurrence.set(variables.getSOC()[i + 1], 1.0);                  // SOC[i+1]
            socRecurrence.set(variables.getSOC()[i], -1.0);                     // -SOC[i]
            socRecurrence.set(variables.getPch()[i], -etaCh * deltaT);          // -充电量（Pch[i] * etaCh * deltaT）
            socRecurrence.set(variables.getPdis()[i], deltaT / etaDis);         // +放电量（Pdis[i] * deltaT / etaDis）
        }
    }


    /**
     * 3. 充放电互斥约束：同一时刻不能既充电又放电
     * 通过0-1整数变量isCharging控制：
     * - 充电时（isCharging=1）：放电功率必须为0
     * - 放电时（isCharging=0）：充电功率必须为0
     */
    public static void addChargeDischargeMutexConstraint(ExpressionsBasedModel model,
                                                         VariableBundle variables) {
        int T = variables.getPch().length - 1;
        for (int i = 0; i <= T; i++) {
            Variable isCharging = variables.getIsCharging()[i];

            // 约束1：充电功率 ≤ PCH_MAX * isCharging（isCharging=1时可充电，=0时充电=0）
            Expression chargeConstraint = model.addExpression("ChargeMutex_" + i)
                    .set(variables.getPch()[i], 1.0)
                    .set(isCharging, -PCH_MAX)
                    .upper(0);

            // 约束2：放电功率 ≤ PDIS_MAX * (1 - isCharging)（isCharging=0时可放电，=1时放电=0）
            Expression dischargeConstraint = model.addExpression("DischargeMutex_" + i)
                    .set(variables.getPdis()[i], 1.0)
                    .set(isCharging, PDIS_MAX)
                    .upper(PDIS_MAX); // 等价于 Pdis ≤ PDIS_MAX - PDIS_MAX*isCharging
        }
    }


    /**
     * 5. 宽松购电限制约束
     */
    public static void addBuyLimitLooseConstraint(ExpressionsBasedModel model,
                                                  VariableBundle variables,
                                                  double[] loadData) {
        int T = variables.getPch().length - 1;
        for (int i = 0; i <= T; i++) {
            Expression buyLimit = model.addExpression("BuyLimit_Loose_" + i)
                    .set(variables.getPbuy()[i], 1.0)
                    .lower(0.0);
        }
    }


    /**
     * 6. 充电平滑约束（相邻时刻充电功率变化不超过阈值）
     */
    public static void addChargeSmoothConstraint(ExpressionsBasedModel model,
                                                 VariableBundle variables) {
        int T = variables.getPch().length - 1;
        double smoothThreshold = 20.0; // 功率变化阈值（±20）

        for (int i = 1; i <= T; i++) { // 从第1时刻开始（与上一时刻比较）
            Expression chargeSmooth = model.addExpression("ChargeSmooth_" + i)
                    .set(variables.getPch()[i], 1.0)
                    .set(variables.getPch()[i - 1], -1.0)
                    .lower(-smoothThreshold) // 变化 ≥ -20
                    .upper(smoothThreshold); // 变化 ≤ 20
        }
    }
    /**
     * 6.1 充电恒定约束（
     */

    public static void addChargeFixConstraint(ExpressionsBasedModel model,
                                                 VariableBundle variables) {
        int T = variables.getPch().length - 1;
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

    /**
     * 禁用沼气发电约束：强制 Pzq=0（上下限均设为0）
     */
    public static void addDisableZqConstraint(ExpressionsBasedModel model, VariableBundle variables) {
        int T = variables.getPzq().length - 1;
        for (int i = 0; i <= T; i++) {
            Variable zq = variables.getPzq()[i];
            // 强制沼气功率=0：下限=上限=0
            zq.lower(0.0);
            zq.upper(0.0);
            // 可选：添加约束表达式（便于调试）
            Expression disableZq = model.addExpression("DisableZq_" + i)
                    .set(zq, 1.0)
                    .lower(0.0)
                    .upper(0.0);
        }
    }

    /**
     * 售电容量限制：售电≤设备最大售电容量（如200kW）
     */
    public static void addSellLimitConstraint(ExpressionsBasedModel model, VariableBundle variables) {
        int T = variables.getPsell().length - 1;
        for (int i = 0; i <= T; i++) {
            Expression sellLimit = model.addExpression("SellLimit_" + i)
                    .set(variables.getPsell()[i], 1.0)
                    .upper(PSELL_MAX);
        }
    }

    /**
     * 购售电互斥：同一时刻 Pbuy 和 Psell 不能同时>0
     */
    public static void addBuySellMutexConstraint(ExpressionsBasedModel model, VariableBundle variables) {
        int T = variables.getPbuy().length - 1;
        for (int i = 0; i <= T; i++) {
            Variable pbuy = variables.getPbuy()[i];
            Variable psell = variables.getPsell()[i];

            // 约束1：Pbuy > 0 时，Psell ≈ 0
            Expression mutex1 = model.addExpression("BuySellMutex_1_" + i)
                    .set(pbuy, 1.0)
                    .set(psell, -1.0 / EPS)
                    .upper(0);
            // 约束2：Psell > 0 时，Pbuy ≈ 0
            Expression mutex2 = model.addExpression("BuySellMutex_2_" + i)
                    .set(psell, 1.0)
                    .set(pbuy, -1.0 / EPS)
                    .upper(0);
        }
    }

    /**
     * 可控负荷优先消纳约束：优先将PKK提升至上限（130kW），再考虑售电
     */
    public static void addPkkPriorityConsumeConstraint(ExpressionsBasedModel model, VariableBundle variables) {
        int T = variables.getPbuy().length - 1;
        double EPS = 1e-3;
        double PKK_MIN = 50.0; // 与EnergyStorageOptimization612Plus一致

        for (int i = 0; i <= T; i++) {
            Expression loadFirstBuy = model.addExpression("LoadFirstBuy_" + i)
                    .set(variables.getPkk()[i], 1.0)
                    .set(variables.getPbuy()[i], PKK_MIN)
                    .lower(PKK_MIN - EPS);
        }
    }

    /**
     * 禁止储能放电约束：强制 Pdis=0（上下限均设为0）
     */
    public static void addDisableDischargeConstraint(ExpressionsBasedModel model, VariableBundle variables) {
        int T = variables.getPdis().length - 1;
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


    /**
     * 修正可控负荷优先约束（与EnergyStorageOptimization612Plus完全一致）
     */
    public static void addLoadFirstBuyConstraint(ExpressionsBasedModel model,
                                                 VariableBundle variables) {
        int T = variables.getPbuy().length - 1;
        double EPS = 1e-3;
        double PKK_MIN = 50.0; // 与EnergyStorageOptimization612Plus一致

        for (int i = 0; i <= T; i++) {
            Expression loadFirstBuy = model.addExpression("LoadFirstBuy_" + i)
                    .set(variables.getPkk()[i], 1.0)
                    .set(variables.getPbuy()[i], PKK_MIN)
                    .lower(PKK_MIN - EPS);
        }
    }

    /**
     * 修正沼气调节约束（使用固定光伏数据）
     */
    public static void addZqConstraintWithFixedPV(ExpressionsBasedModel model,
                                                  VariableBundle variables,
                                                  double[] pvData) {
        int T = variables.getPzq().length - 1;

        // 使用变量容器中的参数而不是硬编码值
        double PV_MAX = variables.getPv_MAX();
        double BIOGAS_MAX = variables.getPZQ_MAX();
        double BIOGAS_MIN = variables.getPZQ_MIN();

        for (int i = 0; i <= T; i++) {
            // 使用固定的光伏数据
            double pvValue = pvData[i];
            // 确保光伏值不超过最大值，避免计算出负的沼气上限
            pvValue = Math.min(pvValue, PV_MAX);
            double maxZq = BIOGAS_MAX - (pvValue / PV_MAX) * (BIOGAS_MAX - BIOGAS_MIN);
            maxZq = Math.max(maxZq, BIOGAS_MIN);

            model.addExpression("BiogasAdjust_" + i)
                    .set(variables.getPzq()[i], 1.0)
                    .upper(maxZq);
        }
    }

}
