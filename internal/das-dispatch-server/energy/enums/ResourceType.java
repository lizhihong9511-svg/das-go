package ut.das.dispatch.energy.enums;

/**
 * 资源类型枚举
 */
public enum ResourceType {
    PV("光伏"),
    BIOGAS("沼气"),
    ENERGY_STORAGE("储能"),
    CONTROLLABLE_LOAD("可控负荷"),
    GRID("电网");
    
    private final String description;
    
    ResourceType(String description) {
        this.description = description;
    }
    
    public String getDescription() {
        return description;
    }
}
