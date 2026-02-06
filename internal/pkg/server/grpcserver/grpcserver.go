// @File grpc.go
// @Description grpc 服务
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package grpcserver

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/registry/registryutil"
	"google.golang.org/grpc"
	"net"
	"strings"
)

type GRPCAPIServer struct {
	*grpc.Server
	Address string
	Name    string
}

func (s *GRPCAPIServer) Run() {
	listen, err := net.Listen("tcp", s.Address)
	if err != nil {
		log.Fatalf("failed to listen: %s", err.Error())
	}

	go func() {
		if err := s.Serve(listen); err != nil {
			log.Fatalf("failed to start grpc server: %s", err.Error())
		}
	}()

	log.Infof("start grpc server at %s", s.Address)

	if err := registryutil.RegisterGRPC(s.Name, "1.0.0", strings.Split(s.Address, ":")[1]); err != nil {
		log.Fatalf("注册到服务中心失败: %s", err.Error())
	}
}

func (s *GRPCAPIServer) Close() {
	s.GracefulStop()
	log.Infof("GRPC server on %s stopped", s.Address)
}
