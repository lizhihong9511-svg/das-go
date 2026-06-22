package ut.das.dispatch.energy.enums;

import lombok.Getter;
import lombok.RequiredArgsConstructor;

/**
 * @ProjectName: das-java
 * @Package: ut.das.dispatch.energy.enums
 * @ClassName: TargetType
 * @Author: xuqiangqiang
 * @Description:
 * @Date: 2025.10.13 11:22
 * @Version: 1.0
 */
@Getter
@RequiredArgsConstructor
public enum TargetType {
    //储能目标
    STORAGE_TARGET("STORAGE_TARGET","储能功率<0", "LE"),
    //交换功率目标
    SWITCH_TARGET("SWITCH_TARGET","交换功率≤0", "LE_EQ");

    private final String description;
    private final String value;
    private final String compare;
}
