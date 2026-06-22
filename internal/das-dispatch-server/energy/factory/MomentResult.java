package ut.das.dispatch.energy.factory;

/**
 * @ProjectName: das-java
 * @Package: ut.das.dispatch.energy.factory
 * @ClassName: MomentResult
 * @Author: xuqiangqiang
 * @Description:
 * @Date: 2025.10.30 10:01
 * @Version: 1.0
 */

import lombok.Data;

/**
 * 单个时刻的优化结果
 */
@Data
public class MomentResult {
    private String moment;
    private double pv;
    private double zq;
    private double pch;
    private double pdis;
    private double pbuy;
    private double pkk;
    private double load;
    private double soc;
    private double psell;
}
