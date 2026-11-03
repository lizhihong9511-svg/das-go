// @File validation.go
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package options

// Validate 分别调用各选项的 Validate 方法校验选项值是否正确
func (o *Options) Validate() []error {
	var errs []error

	errs = append(errs, o.GenericServerRunOptions.Validate()...)
	errs = append(errs, o.GRPCOptions.Validate()...)
	errs = append(errs, o.InsecureServing.Validate()...)
	//errs = append(errs, o.SecureServing.Validate()...)
	errs = append(errs, o.DatabaseOptions.Validate()...)
	errs = append(errs, o.Log.Validate()...)
	errs = append(errs, o.FeatureOptions.Validate()...)
	if o.HistoryStorage != nil {
		if err := o.HistoryStorage.Retention.Validate(); err != nil {
			errs = append(errs, err)
		}
	}

	return errs
}
