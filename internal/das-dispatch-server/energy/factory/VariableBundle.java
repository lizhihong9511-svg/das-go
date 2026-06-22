package ut.das.dispatch.energy.factory;

/**
 * @ProjectName: das-java
 * @Package: ut.das.dispatch.energy.factory
 * @ClassName: VariableBundle
 * @Author: xuqiangqiang
 * @Description:
 * @Date: 2025.10.27 10:45
 * @Version: 1.0
 */
import lombok.Data;
import org.ojalgo.optimisation.Variable;

/**
 * 变量容器类：封装一个时间段内的所有优化变量
 */
@Data
public class VariableBundle {

    // 各变量数组（长度为 T+1，对应时刻 0~T）
    private  Variable[] Pch;    // 充电功率
    private  Variable[] Pdis;   // 放电功率
    private  Variable[] Pbuy;   // 购电功率
    private  Variable[] Pkk;    // 可控负荷功率
    private  Variable[] Ppv;    // 光伏发电功率
    private  Variable[] Pzq;    // 沼气发电功率
    private  Variable[] SOC;    // 荷电状态（长度为 T+2，包含初始和最终状态）
    private  Variable[] isCharging; // 充放电标志（0/1 整数变量）
    private  Variable[] isSelling; // 售电购电标志（0/1 整数变量）
    private  Variable[] Psell; // 新增：售电功率（时刻0~T）

    // 通用参数（可通过构造器注入或读取配置，此处简化为常量）
    private double etaCh = 0.85;
    private double etaDis = 0.85;
    private double deltaT ;   // 时间间隔（15分钟=0.25小时）
    private double SOC_MIN;  // SOC下限
    private double SOC_MAX;
    private double PBUY_MAX = 3600.0;
    private double PBUY_MIN = 0.0;
    private double PSELL_MAX = 3600.0;
    private double PSELL_MIN = 0.0;

    private double PZQ_MIN = 45.0;
    private double PZQ_MAX = 150.0;

    private double Pv_MAX = 200.0;

    /**
     * 构造器：初始化变量数组长度
     * @param T 时间段内的时刻数（如 0~6 点共 23 个时刻，T=23）
     */

    public VariableBundle(int T) {
        this.Pch = new Variable[T + 1];       // 时刻 0~T
        this.Pdis = new Variable[T + 1];
        this.Pbuy = new Variable[T + 1];
        this.Pkk = new Variable[T + 1];
        this.Ppv = new Variable[T + 1];
        this.Pzq = new Variable[T + 1];
        this.SOC = new Variable[T + 2];       // 时刻 0~T+1（含初始和最终状态）
        this.isCharging = new Variable[T + 1]; // 时刻 0~T
        this.Psell = new Variable[T + 1]; // 长度=T+1（对应时刻0~T）
    }

    // Getter 方法：供外部访问变量数组
    public Variable[] getPch() { return Pch; }
    public Variable[] getPdis() { return Pdis; }
    public Variable[] getPbuy() { return Pbuy; }
    public Variable[] getPkk() { return Pkk; }
    public Variable[] getPpv() { return Ppv; }
    public Variable[] getPzq() { return Pzq; }
    public Variable[] getSOC() { return SOC; }
    public Variable[] getIsCharging() { return isCharging; }
    public Variable[] getPsell() { return Psell; }
}
