// @File config.go
// @Description
// @Author  wuhanqin
// @Create  2024/6/28 10:36

package grpcserver

import (
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/grpcutil/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// GRPCConfig 定义grpc服务配置项
type GRPCConfig struct {
	Name         string
	Addr         string
	MaxMsgSize   int
	ServerCert   genericoptions.GeneratableKeyCert
	MysqlOptions *genericoptions.MySQLOptions
	// etcdOptions      *genericoptions.EtcdOptions
}

type CompletedGRPCConfig struct {
	*GRPCConfig
}

// Complete 补充grpc其他需要的配置
func (c *GRPCConfig) Complete() *CompletedGRPCConfig {
	if c.Addr == "" {
		c.Addr = "127.0.0.1:8081"
	}

	return &CompletedGRPCConfig{c}
}

// New 创建grpc服务实例
func (c *CompletedGRPCConfig) New() (*GRPCAPIServer, error) {
	opts := []grpc.ServerOption{
		grpc.MaxRecvMsgSize(c.MaxMsgSize),
		// 添加拦截器
		grpc.ChainUnaryInterceptor(
			middleware.SetTokenIdUnaryServerInterceptor,
			middleware.RequestLogUnaryServerInterceptor,
		),
	}
	grpcServer := grpc.NewServer(opts...)

	// 注册GRPC服务
	//GRPCRegister(grpcServer)

	// 注册grpc反射服务
	// 可以用Go语言实现的grpcurl工具来查询服务列表或调用grpc方法
	reflection.Register(grpcServer)

	return &GRPCAPIServer{Name: c.Name, Server: grpcServer, Address: c.Addr}, nil
}
