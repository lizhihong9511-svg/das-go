package ut.das.dispatch.energy.model;

import lombok.Data;

/**
 * 系统状态类
 * 存储调控时的系统状态数据
 */
@Data
public class SystemStatus {
    private double transformerCurrentPower; // 配变当前功率
    private double pvCurrentPower; // 光伏当前功率
    private double pvMaxPower; // 光伏额定功率
    private double biogasCurrentPower; // 沼气当前功率
    private double biogasMaxPossiblePower; // 沼气额定功率
    private double energyCurrentPower; // 储能当前功率
    private double energyStorageSOC; // 储能SOC
    private double energyStorageRatedPower; // 储能额定功率
    private double totalLoad; // 总负荷
    private double loadPower; // 可控负荷功率
    private double loadMinPower; // 可控负荷最小功率
    private double loadMaxPower; // 可控负荷最大功率
    private boolean isNeedCtl; // 是否需要调控
    private double ctlPower; // 调控功率
    private double energyCtlPower; // 储能调控功率
    private double biogasCtlPower; // 沼气调控功率
    private double loadCtlPower; // 可控负荷调控功率
}
