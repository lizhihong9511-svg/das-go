### 服务之间的调用使用http调用方式
服务之间的调用使用http调用方式，统一使用json格式进行数据交换。API调用方式的逻辑写在: 
-- internal
  -- pkg
    -- httpclient

```go
    func newBaseClient() *baseClient {
        return &baseClient{
            addr: viper.GetString("client.das-config-server.http.base-path"),
            httpClient: &http.Client{
                Timeout: 30 * time.Second,
                Transport: &http.Transport{
                    MaxIdleConns:        100, // 最大空闲连接数
                    MaxIdleConnsPerHost: 10,  // 每个主机的最大空闲连接
                    IdleConnTimeout:     90 * time.Second,
                },
            },
        }
    }
```

#### 定义配置文件的路径形式如： `client.${servername}.http.base-path`，当前已定义的服务名如下：
1.das-config-server  
2.das-graph-server
3.das-dispatch-server
4.yuntu-server

定义环境变量：
1.DAS_CONFIG_SERVER // 配置中心服务
2.DAS_GRAPH_SERVER // 图形服务
3.DAS_DISPATCH_SERVER // 调度服务
4.YUNTU_SERVER // 云图服务

#### 服务启动的配置文件路径: configs/${servername}.yaml

```yaml
# 发送请求客户端配置
# 部署到生产环境建议使用**服务名+内部端口**作为地址
client:
  debug: true
  # 配网图形服务
  das-graph-server:
    http:
      base-path: ${DAS_GRAPH_SERVER:http://192.168.59.160:10800}
```

#### 服务调用实例:
```go
    // 以调用拓扑分析服务为例
	mode, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().GetRunMode(graphId)
	if err != nil {
		return nil, err
	}
```