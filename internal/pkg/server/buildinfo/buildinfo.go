package buildinfo

import "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"

var (
	BuildEnv     = "dev"
	BuildTime    = "unknow"
	BuildVersion = "unknown"
)

func init() {
	log.Infof("**************************************************")
	log.Infof("发行版本:%s", BuildEnv)
	log.Infof("构建时间:%s", BuildTime)
	log.Infof("版本号:%s", BuildVersion)
	log.Infof("**************************************************")
}
