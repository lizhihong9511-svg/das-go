// @File
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package options

import (
	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
)

// ServerRunOptions contains the options while running a generic api server.
type ServerRunOptions struct {
	Name        string   `json:"name" mapstructure:"name"`
	Mode        string   `json:"mode"        mapstructure:"mode"`
	Healthz     bool     `json:"healthz"     mapstructure:"healthz"`
	Middlewares []string `json:"middlewares" mapstructure:"middlewares"`
}

// NewServerRunOptions creates a new ServerRunOptions object with default parameters.
func NewServerRunOptions() *ServerRunOptions {
	defaults := genericapiserver.NewConfig()

	return &ServerRunOptions{
		Mode:        defaults.Mode,
		Healthz:     defaults.Healthz,
		Middlewares: defaults.Middlewares,
	}
}

// ApplyTo applies the run options to the method receiver and returns self.
func (s *ServerRunOptions) ApplyTo(c *genericapiserver.Config) error {
	c.Name = s.Name
	c.Mode = s.Mode
	c.Healthz = s.Healthz
	c.Middlewares = s.Middlewares

	return nil
}

// Validate checks validation of ServerRunOptions.
func (s *ServerRunOptions) Validate() []error {
	errors := []error{}

	return errors
}
