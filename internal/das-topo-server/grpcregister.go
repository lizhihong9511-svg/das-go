// @File grpcregister.go
// @Description
// @Author  wuhanqin
// @Create  2023/6/16 10:48

package das_topo_server

import (
	//snowflakepb "git.utapp.cn/gdbds1a-team/gdbds1a-go/api/proto/raildefenseserver/gen/go/v1/snowflake"
	//greeterpb "git.utapp.cn/gdbds1a-team/gdbds1a-go/api/proto/raildefenseserver/v1/greeter"
	"google.golang.org/grpc"
	//grpc2 "rail-server/internal/raildefenseserver/controller/v1/common/grpc"
	//v1 "rail-server/internal/raildefenseserver/controller/v1/greeter"
)

func GRPCRegister(s *grpc.Server) {
	// 注册GRPC服务
	//greeterpb.RegisterGreeterServer(s, v1.NewGreeterIns())
	//snowflakepb.RegisterSnowflakeServer(s, grpc2.NewSnowFlakeIns())
}
