package ut.das.dispatch.energy.factory;

/**
 * @ProjectName: das-java
 * @Package: ut.das.dispatch.energy.factory
 * @ClassName: PeriodOptimizationResult
 * @Author: xuqiangqiang
 * @Description:
 * @Date: 2025.10.30 10:00
 * @Version: 1.0
 */

import lombok.AllArgsConstructor;
import lombok.Data;

import java.io.Serializable;

/**
 * 单个时间段的优化结果（汇总+详细）
 */
@Data
@AllArgsConstructor
public class PeriodOptimizationResult implements Serializable {
    private String periodName;
    private MomentResult[] momentResults;
    private double finalSOC;
    private double totalPV;
    private double totalZQ;
    private double totalCharge;
    private double totalDischarge;
    private double totalBuy;
    private double totalPkk;
    private double renewableRatio;
    private double totalSell;
    private double totalLoad;
    private double price;
}
