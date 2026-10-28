package bizerr

import "fmt"

// ResponsePolicy preserves an explicitly audited call path's response contract
// when its old error is migrated to a registered business code. It is local
// writer policy, not downstream metadata and not the legacy 9999 marker.
type ResponsePolicy struct {
	HTTPStatus int
	Success    bool
}

type responsePolicyError struct {
	cause  error
	policy ResponsePolicy
}

// WithResponsePolicy attaches a value copy without changing the cause or text.
// An outer policy wins. Nil remains nil. Invalid programmer-supplied policies
// panic instead of causing a delayed HTTP writer panic or dropping a JSON body.
// ApiResult intentionally ignores this policy and keeps HTTP 200/success=false.
func WithResponsePolicy(err error, policy ResponsePolicy) error {
	if err == nil {
		return nil
	}
	if policy.HTTPStatus < 200 || policy.HTTPStatus > 599 || policy.HTTPStatus == 204 || policy.HTTPStatus == 205 || policy.HTTPStatus == 304 {
		panic(fmt.Sprintf("invalid business error response HTTP status: %d", policy.HTTPStatus))
	}
	return &responsePolicyError{cause: err, policy: policy}
}

func (e *responsePolicyError) Error() string { return e.cause.Error() }
func (e *responsePolicyError) Unwrap() error { return e.cause }
