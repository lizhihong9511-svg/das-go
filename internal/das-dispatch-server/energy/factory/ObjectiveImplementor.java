package ut.das.dispatch.energy.factory;

import org.ojalgo.optimisation.Expression;
import org.ojalgo.optimisation.ExpressionsBasedModel;
import org.ojalgo.optimisation.Variable;
import ut.das.dispatch.energy.enums.ObjectiveItem;

import java.util.Map;
import java.util.Set;

/**
 * 目标函数实现类：根据时间段策略动态添加启用的目标项
 */

public class ObjectiveImplementor {

    // 目标函数系数（lambda，可固定或从配置读取）
    private static final double LAMBDA_PKK = 0.20;  // 可控负荷权重系数
    private static final double LAMBDA_PV = 0.50;   // 光伏发电权重系数
    private static final double LAMBDA_ZQ = 0.05;   // 沼气发电权重系数
    private static final double LAMBDA_DISCHARGE = 0.18; // 储能放电权重系数
    private static final double LAMBDA_BUY = 0.30;  // 购电成本权重系数
    private static final double LAMBDA_SOC = 0.15;  // SOC储能权重系数
    private static final double COMMON_COEFFICIENT = 0.1;

    private final double deltaT; // 时间间隔（如0.25小时）

    // 构造器注入时间间隔
    public ObjectiveImplementor(double deltaT) {
        this.deltaT = deltaT;
    }

    /**
     * 根据策略添加启用的目标函数
     * @param model 优化模型
     * @param variables 变量容器
     * @param enabledObjectives 启用的目标项集合
     * @param objectiveWeights 目标项权重映射（从配置获取）
     */
//    public void addObjectivesByStrategy(ExpressionsBasedModel model,
//                                        VariableBundle variables,
//                                        Set<ObjectiveItem> enabledObjectives,
//                                        Map<ObjectiveItem, Double> objectiveWeights) {
//
//        // 1. 降低可控负荷（MIN_PKK）：最小化可控负荷功率
//        if (enabledObjectives.contains(ObjectiveItem.MIN_PKK)) {
//            Expression minPkk = model.addExpression("Objective_MIN_PKK");
//            for (Variable pkk : variables.getPkk()) {
//                // 正系数：最小化目标（系数=lambda * 时间间隔）
//                minPkk.set(pkk, LAMBDA_PKK * deltaT);
//            }
//            // 设置优先级权重（从配置获取，如1000.0）
//            minPkk.weight(objectiveWeights.get(ObjectiveItem.MIN_PKK));
//        }
//
//        // 新增 MAX_PKK 目标实现（最大化可控负荷）
//        if (enabledObjectives.contains(ObjectiveItem.MAX_PKK)) {
//            Expression maxPkk = model.addExpression("Objective_MAX_PKK");
//            for (Variable pkk : variables.getPkk()) {
//                maxPkk.set(pkk, -LAMBDA_PKK * deltaT); // 负系数=最大化
//            }
//            maxPkk.weight(objectiveWeights.get(ObjectiveItem.MAX_PKK));
//        }
//
//        // 2. 最大化光伏发电（MAX_PV）：最大化光伏利用率
//        if (enabledObjectives.contains(ObjectiveItem.MAX_PV)) {
//            Expression maxPV = model.addExpression("Objective_MAX_PV");
//            for (Variable pv : variables.getPpv()) {
//                // 负系数：最大化目标（等价于最小化负的光伏功率）
//                maxPV.set(pv, -LAMBDA_PKK * deltaT);
//            }
//            maxPV.weight(objectiveWeights.get(ObjectiveItem.MAX_PV));
//        }
//
//        // 3. 最小化沼气发电（MIN_ZQ）
//        if (enabledObjectives.contains(ObjectiveItem.MIN_ZQ)) {
//            Expression maxZQ = model.addExpression("Objective_MIN_ZQ");
//            for (Variable zq : variables.getPzq()) {
//                // 负系数：最大化目标
//                maxZQ.set(zq, LAMBDA_PKK * deltaT);
//            }
//            maxZQ.weight(objectiveWeights.get(ObjectiveItem.MIN_ZQ));
//        }
//        // 3.1
//        if (enabledObjectives.contains(ObjectiveItem.MAX_ZQ)) {
//            Expression maxZQ = model.addExpression("Objective_MAX_ZQ");
//            for (Variable zq : variables.getPzq()) {
//                // 负系数：最大化目标
//                maxZQ.set(zq, -LAMBDA_PKK * deltaT);
//            }
//            maxZQ.weight(objectiveWeights.get(ObjectiveItem.MAX_ZQ));
//        }
//
//        // 4. 最小化储能放电（MIN_DISCHARGE）：优先降负荷，再放电
//        if (enabledObjectives.contains(ObjectiveItem.MIN_DISCHARGE)) {
//            Expression minDischarge = model.addExpression("Objective_MIN_DISCHARGE");
//            for (Variable dis : variables.getPdis()) {
//                // 正系数：最小化目标（减少放电）
//                minDischarge.set(dis, LAMBDA_PKK * deltaT);
//            }
//            minDischarge.weight(objectiveWeights.get(ObjectiveItem.MIN_DISCHARGE));
//        }
//
//        // 5. 最小化购电（MIN_BUY）：最后才考虑购电
//        if (enabledObjectives.contains(ObjectiveItem.MIN_BUY)) {
//            Expression minBuy = model.addExpression("Objective_MIN_BUY");
//            for (Variable buy : variables.getPbuy()) {
//                // 正系数：最小化目标（减少购电）
//                minBuy.set(buy, LAMBDA_PKK * deltaT);
//            }
//            minBuy.weight(objectiveWeights.get(ObjectiveItem.MIN_BUY));
//        }
//
//        // 6. 最大化最终SOC（MAX_SOC）：优化结束时保留更多储能
//        if (enabledObjectives.contains(ObjectiveItem.MAX_SOC)) {
//            Expression maxSOC = model.addExpression("Objective_MAX_SOC");
//            // 仅关注最后一个时刻的SOC（T+1）
//            Variable finalSOC = variables.getSOC()[variables.getSOC().length - 1];
//            // 负系数：最大化目标（保留更多储能）
//            maxSOC.set(finalSOC, -LAMBDA_PKK);
//            maxSOC.weight(objectiveWeights.get(ObjectiveItem.MAX_SOC));
//        }
//
//        // MAX_SELL（售电）：负系数=最大化（正确）
//        if (enabledObjectives.contains(ObjectiveItem.MAX_SELL)) {
//            Expression maxSell = model.addExpression("Objective_MAX_SELL");
//            for (Variable sell : variables.getPsell()) {
//                maxSell.set(sell, -LAMBDA_PKK * deltaT);
//            }
//            maxSell.weight(objectiveWeights.get(ObjectiveItem.MAX_SELL));
//        }
//    }

    public void addObjectivesByStrategy(ExpressionsBasedModel model,
                                        VariableBundle variables,
                                        Set<ObjectiveItem> enabledObjectives,
                                        Map<ObjectiveItem, Double> objectiveWeights) {

        // 1. 最高优先级：最大化可再生能源（光伏+沼气）
        if (enabledObjectives.contains(ObjectiveItem.MAX_PV) || enabledObjectives.contains(ObjectiveItem.MAX_ZQ)) {
            Expression maxRenewable = model.addExpression("MaxRenewableEnergy");
            for (int i = 0; i < variables.getPpv().length; i++) {
                if (enabledObjectives.contains(ObjectiveItem.MAX_PV)) {
                    maxRenewable.set(variables.getPpv()[i], -COMMON_COEFFICIENT * deltaT);
                }
                if (enabledObjectives.contains(ObjectiveItem.MAX_ZQ)) {
                    maxRenewable.set(variables.getPzq()[i], -COMMON_COEFFICIENT * deltaT);
                }
            }
            // 使用配置的权重，如果没有则使用默认400
            Double weight = objectiveWeights.getOrDefault(
                    enabledObjectives.contains(ObjectiveItem.MAX_PV) ? ObjectiveItem.MAX_PV : ObjectiveItem.MAX_ZQ,
                    400.0
            );
            maxRenewable.weight(weight);
        }

        if (enabledObjectives.contains(ObjectiveItem.MIN_ZQ)) {
            Expression minZQ = model.addExpression("MinZQ_Switch");
            for (int i = 0; i < variables.getPzq().length; i++) {
                minZQ.set(variables.getPzq()[i], COMMON_COEFFICIENT * deltaT);
            }
            minZQ.weight(objectiveWeights.getOrDefault(ObjectiveItem.MIN_ZQ, 400.0));
        }

        // 2. 第二优先级：最小化可控负荷
        if (enabledObjectives.contains(ObjectiveItem.MIN_PKK)) {
            Expression minLoad = model.addExpression("MinControllableLoad");
            for (Variable pkk : variables.getPkk()) {
                minLoad.set(pkk, COMMON_COEFFICIENT * deltaT);
            }
            minLoad.weight(objectiveWeights.getOrDefault(ObjectiveItem.MIN_PKK, 300.0));
        }

        if (enabledObjectives.contains(ObjectiveItem.MAX_PKK)) {
            Expression minLoad = model.addExpression("MaxControllableLoad");
            for (Variable pkk : variables.getPkk()) {
                minLoad.set(pkk, -COMMON_COEFFICIENT * deltaT);
            }
            minLoad.weight(objectiveWeights.getOrDefault(ObjectiveItem.MAX_PKK, 300.0));
        }

        // 3. 第三优先级：最小化购电
        if (enabledObjectives.contains(ObjectiveItem.MIN_BUY)) {
            Expression minGridPower = model.addExpression("MinGridPower");
            for (Variable buy : variables.getPbuy()) {
                minGridPower.set(buy, COMMON_COEFFICIENT * deltaT);
            }
            minGridPower.weight(objectiveWeights.getOrDefault(ObjectiveItem.MIN_BUY, 1600.0));
        }

        // 3.1：最小化售电
        if (enabledObjectives.contains(ObjectiveItem.MIN_SELL)) {
            Expression maxSell = model.addExpression("MINSell");
            for (Variable sell : variables.getPsell()) {
                maxSell.set(sell, COMMON_COEFFICIENT * deltaT);
            }
            maxSell.weight(objectiveWeights.getOrDefault(ObjectiveItem.MIN_SELL, 2000.0));
        }

        // 4. 第四优先级：最小化放电
        if (enabledObjectives.contains(ObjectiveItem.MIN_DISCHARGE)) {
            Expression protectStorage = model.addExpression("ProtectStorage");
            for (Variable dis : variables.getPdis()) {
                protectStorage.set(dis, COMMON_COEFFICIENT * deltaT);
            }
            protectStorage.weight(objectiveWeights.getOrDefault(ObjectiveItem.MIN_DISCHARGE, 100.0));
        }

        // 5. 最大化SOC（如果需要）
        if (enabledObjectives.contains(ObjectiveItem.MAX_SOC)) {
            Expression maintainSOC = model.addExpression("MaintainSOC");
            for (int i = 0; i < variables.getSOC().length; i++) {
                maintainSOC.set(variables.getSOC()[i], -COMMON_COEFFICIENT * 0.1); // 对所有时刻SOC施加负系数
            }
            maintainSOC.weight(objectiveWeights.getOrDefault(ObjectiveItem.MAX_SOC, 1600.0));
        }
    }
}
