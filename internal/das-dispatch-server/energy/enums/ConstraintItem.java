package ut.das.dispatch.energy.enums;

import lombok.Getter;
import lombok.RequiredArgsConstructor;

/**
 * @ProjectName: das-java
 * @Package: ut.das.dispatch.energy.enums
 * @ClassName: ConstraintItem
 * @Author: xuqiangqiang
 * @Description:
 * @Date: 2025.10.27 10:06
 * @Version: 1.0
 */
@Getter
@RequiredArgsConstructor
public enum ConstraintItem {
    POWER_BALANCE("电力平衡"),
    SOC_LIMIT("SOC递推约束"),
    SOC_SMOOTH("SOC平滑约束"),
    LOAD_DOWN("优先降低可控负荷"),
    BUY_LIMIT("购电约束"),
    CHARGE_DISCHARGE_MUTEX("充放电互斥"),
    CHARGE_SMOOTH("充电平滑约束"),
    ZQ_ADJUSTABLE("沼气发电可调节约束"),
    CHARGE_FIX("充电恒定约束"),
    DISABLE_ZQ("禁止沼气发电"),
    SELL_LIMIT("售电容量限制"),
    BUY_SELL_MUTEX("售电和购电互斥"),
    DISABLE_DISCHARGE("禁止储能放电"),
    LAYERED_DISPATCH("分层调度约束");
    private final String description;
}
