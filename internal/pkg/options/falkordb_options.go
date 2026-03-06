// @File
// @Description
// @Author
// @Create

package options

// FalkorDBOptions 定义图数据库配置
type FalkordbOptions struct {
	Addr string `json:"addr,omitempty"     mapstructure:"addr"`

	Username string `json:"username,omitempty" mapstructure:"username"`
	Password string `json:"-"                  mapstructure:"password"`
}

// NewFalkorDBOptions create a `zero` value instance.
func NewFalkorDBOptions() *FalkordbOptions {
	return &FalkordbOptions{
		Addr:     "192.168.52.189:16380",
		Username: "",
		Password: "GD5TKExU#Iu2wXm0",
	}
}
