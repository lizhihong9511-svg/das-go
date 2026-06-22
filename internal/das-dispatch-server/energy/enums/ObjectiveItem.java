package ut.das.dispatch.energy.enums;

import lombok.Getter;
import lombok.RequiredArgsConstructor;

/**
 * @ProjectName: das-java
 * @Package: ut.das.dispatch.energy.enums
 * @ClassName: ObjectiveItem
 * @Author: xuqiangqiang
 * @Description:
 * @Date: 2025.10.27 9:59
 * @Version: 1.0
 */
@Getter
@RequiredArgsConstructor
public enum ObjectiveItem {
    MIN_PKK("最小化可控负荷", "SWITCH", "DOWN"),
    MAX_PKK("最大化可控负荷", "SWITCH", "UP"),
    MAX_PV("最大化光伏放电", "PHOTOVOLTAIC", "UP"),
    MIN_ZQ("最小化沼气放电", "BIOMASS", "DOWN"),
    MAX_ZQ("最大化沼气放电", "BIOMASS", "UP"),
    MIN_DISCHARGE("最小化储能放电", "STORAGE", "DISCHARGE"),
    MIN_BUY("最小化购电", "ELECTRICITY", "DOWN"),
    MAX_SOC("最大化SOC", "STORAGE", "CHARGE"),
    MIN_SELL("最大化售电", "ELECTRICITY", "UP");

    private final String description;
    private final String resource;
    private final String target;

    public static ObjectiveItem getObjectiveItem(String resource, String target) {
        for (ObjectiveItem item : ObjectiveItem.values()) {
            if (item.getResource().equals(resource) && item.getTarget().equals(target)) {
                return item;
            }
        }
        return null;
    }
}
