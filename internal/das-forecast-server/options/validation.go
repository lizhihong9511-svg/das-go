// @File validation.go
// @Description
// @Author  wuhanqin

package options

// Validate 分别调用各选项的 Validate 方法校验选项值是否正确
func (o *Options) Validate() []error {
	var errs []error

	errs = append(errs, o.GenericServerRunOptions.Validate()...)
	errs = append(errs, o.InsecureServing.Validate()...)
	errs = append(errs, o.Log.Validate()...)
	errs = append(errs, o.FeatureOptions.Validate()...)
	errs = append(errs, o.DatabaseOptions.Validate()...)

	return errs
}