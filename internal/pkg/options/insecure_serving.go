// @File
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package options

import (
	"fmt"
	"net"
	"strconv"

	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
)

// InsecureServingOptions http服务需要的配置
type InsecureServingOptions struct {
	BindAddress string `json:"bind-address" mapstructure:"bind-address"`
	BindPort    int    `json:"bind-port"    mapstructure:"bind-port"`
}

// NewInsecureServingOptions 创建http服务默认配置
func NewInsecureServingOptions() *InsecureServingOptions {
	return &InsecureServingOptions{
		BindAddress: "127.0.0.1",
		BindPort:    8080,
	}
}

// ApplyTo 将配置值赋值给传进来的指针对象
func (s *InsecureServingOptions) ApplyTo(c *genericapiserver.Config) error {
	c.InsecureServing = &genericapiserver.InsecureServingInfo{
		Address: net.JoinHostPort(s.BindAddress, strconv.Itoa(s.BindPort)),
	}

	return nil
}

// Validate 参数检验
func (s *InsecureServingOptions) Validate() []error {
	var errors []error

	if s.BindPort < 0 || s.BindPort > 65535 {
		errors = append(
			errors,
			fmt.Errorf(
				"--insecure.bind-port %v must be between 0 and 65535, inclusive. 0 for turning off insecure (HTTP) port",
				s.BindPort,
			),
		)
	}

	return errors
}
