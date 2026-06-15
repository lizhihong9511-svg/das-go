# Go控制服务

基于Java控制服务转换而来的Go语言版本，用于处理遥控相关功能，包括消息解析、任务构建、任务提交、任务执行等功能。

## 项目结构

```
go-control/
├── cmd/
│   └── server/
│       ├── main.go          # 主服务入口
│       └── test_client.go   # 测试客户端
├── internal/
│   ├── model/              # 数据模型定义
│   │   └── control.go      # 遥控相关数据结构
│   ├── service/            # 业务逻辑服务
│   │   ├── base_task.go    # 基础任务结构
│   │   ├── ctrl_task.go    # 遥控任务基类
│   │   ├── select_task.go  # 选择任务
│   │   ├── execute_task.go # 执行任务
│   │   ├── direct_ctrl_task.go # 直接控制任务
│   │   ├── cancel_task.go  # 取消任务
│   │   ├── task_submitter.go # 任务提交器
│   │   ├── acq_service.go  # 数采服务
│   │   ├── result_updater.go # 结果更新器
│   │   ├── pre_control_checker.go # 遥控前检查器
│   │   ├── rsp_info_factory.go # 响应信息工厂
│   │   ├── yk_task_list_manager.go # 遥控任务列表管理器
│   │   └── yk_point_locker.go # 遥控点锁定器
│   ├── handler/            # 消息处理器
│   │   ├── msg_handler.go  # 消息处理逻辑
│   │   └── task_factory.go # 任务工厂
│   └── util/               # 工具函数
│       └── yk_common_util.go # 遥控公共工具
├── pkg/                    # 公共包
│   ├── config/             # 配置常量
│   │   └── constant.go     # 常量定义
│   ├── mqtt/               # MQTT通信
│   │   └── client.go       # MQTT客户端
│   └── redis/              # Redis操作
│       └── client.go       # Redis客户端
└── go.mod                  # Go模块定义
```

## 功能特性

### 1. 消息解析
- 支持遥控请求消息解析
- 支持不同类型的遥控操作（预置、执行、直接控制、取消等）

### 2. 任务构建
- 根据遥控请求构建相应任务
- 支持多种遥控任务类型：
  - SelectTask: 遥控预置任务
  - ExecuteTask: 遥控执行任务
  - DirectCtrlTask: 直接控制任务（预置+执行）
  - CancelTask: 遥控取消任务

### 3. 任务提交
- 异步任务处理
- 任务队列管理
- 并发任务执行

### 4. 任务执行
- 遥控前检查（权限、防误校验等）
- 与数采系统交互（通过MQTT）
- 结果处理与更新

### 5. MQTT通信
- 与数采系统通信
- 发送遥控指令
- 接收数采响应

### 6. Redis集成
- 存储遥控配置信息
- 存储实时数据
- 存储任务执行结果

### 7. 任务管理
- 管理遥控任务列表
- 监控任务状态
- 定期检查任务完成状态

### 8. 点位锁定
- 实现遥控点的锁定机制
- 防止并发冲突
- 确保遥控操作的安全性

### 9. 响应信息处理
- 创建标准格式的响应信息
- 根据操作结果生成适当的响应内容

## 配置要求

- Redis: 用于存储实时数据和配置信息
- MQTT Broker: 用于与数采系统通信

## 使用方法

### 启动服务
```bash
cd cmd/server
go run main.go
```

### 测试接口
```bash
# 发送遥控请求
curl -X POST http://localhost:8080/control \
  -H "Content-Type: application/json" \
  -d '{
    "code": "YK_REQ",
    "time": 1234567890,
    "operator": "test_user",
    "uuid": "test_uuid_123",
    "token": "test_token",
    "data": [
      {
        "mrid": "test_mrid_001",
        "value": 1.0,
        "type": 1,
        "outTime": 30
      }
    ]
  }'

# 健康检查
curl http://localhost:8080/health
```

## 依赖项

- github.com/go-redis/redis/v8
- github.com/eclipse/paho.mqtt.golang
- github.com/gorilla/mux
- github.com/sirupsen/logrus
- github.com/spf13/viper

## 部署

服务支持通过环境变量配置端口：
```bash
PORT=9090 go run main.go
```

## 重要说明

- 本服务是Java控制服务的Go语言转换版本
- 保持了原有的业务逻辑和功能特性
- 优化了并发处理能力
- 支持异步任务处理