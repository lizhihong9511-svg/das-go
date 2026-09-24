// @File validation.go
// @Description
// @Author  liuweihao
// @Create  2026/09/23

package options

// Validate 分别调用各选项的 Validate 方法校验选项值是否正确
func (o *Options) Validate() []error {
	var errs []error

	errs = append(errs, o.GenericServerRunOptions.Validate()...)
	errs = append(errs, o.GRPCOptions.Validate()...)
	errs = append(errs, o.InsecureServing.Validate()...)
	errs = append(errs, o.DatabaseOptions.Validate()...)
	errs = append(errs, o.Log.Validate()...)
	errs = append(errs, o.FeatureOptions.Validate()...)
	for _, redisOpt := range o.RedisOptions {
		errs = append(errs, redisOpt.Validate()...)
	}

	return errs
}
