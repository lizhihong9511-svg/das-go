// Package bizerr retains application errors across wrapping and HTTP calls.
package bizerr

import (
	"fmt"
	"net/http"

	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/das-go/internal/pkg/messages"
	baseerrors "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

// Client packages also import bizerr, so this dependency initializes resources
// before service package init functions can launch background consumers.
func init() { messages.MustLoad() }

// Params carries declared scalar template values, never a template or cause.
type Params map[string]any

// Error selects a registered public or service code. Cause remains available
// for logs and errors.Is; parameters are copied when the error is created.
type Error struct {
	BusinessCode int
	Cause        error
	params       Params
	argumentErr  error
}

func New(value int, params ...Params) *Error {
	e := &Error{BusinessCode: value}
	if len(params) > 1 {
		e.argumentErr = fmt.Errorf("expected at most one parameter set")
	} else if len(params) == 1 {
		e.params = copyParams(params[0])
	}
	return e
}

func copyParams(params Params) Params {
	if params == nil {
		return nil
	}
	copy := make(Params, len(params))
	for key, value := range params {
		copy[key] = value
	}
	return copy
}

func Wrap(cause error, value int, params ...Params) error {
	if cause == nil {
		return nil
	}
	e := New(value, params...)
	e.Cause = cause
	return e
}
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	text := registered(e.BusinessCode).String()
	if rendered, found, err := messages.RenderService(e.BusinessCode, locale.Chinese, e.params); found {
		if err != nil || e.argumentErr != nil {
			text, _ = messages.Error(code.ErrUnknown, locale.Chinese)
		} else {
			text = rendered
		}
	}
	if e.Cause != nil {
		return text + ": " + e.Cause.Error()
	}
	return text
}
func (e *Error) Unwrap() error { return e.Cause }

func registered(value int) baseerrors.Coder {
	return baseerrors.ParseCoder(baseerrors.WithCode(value, "%s", ""))
}

// Resolved separates application code, the existing writer HTTP policy, and
// the downstream metadata. A downstream HTTP status is not a new writer policy.
type Resolved struct {
	Code            int
	HTTPStatus      int
	Message         string
	LegacyBusiness  bool
	Remote          *RemoteError
	Owner           string
	Params          Params
	ArgumentError   error
	MessageLanguage string
	ResponsePolicy  *ResponsePolicy
	native          bool
	legacyCode      bool
}

func fromCoder(coder baseerrors.Coder) Resolved {
	return Resolved{Code: coder.Code(), HTTPStatus: coder.HTTPStatus(), Message: coder.String()}
}

func Resolve(err error) Resolved {
	if err == nil {
		return Resolved{Code: http.StatusOK, HTTPStatus: http.StatusOK}
	}
	if found, ok := resolve(err, 0); ok {
		// Recovering a code through fmt/WithMessage must not change the old
		// writer's HTTP/success classification, which inspected the top layer.
		if !found.native {
			found.HTTPStatus = baseerrors.ParseCoder(err).HTTPStatus()
		}
		if found.legacyCode {
			found.Code = http.StatusInternalServerError
		}
		found.LegacyBusiness = false
		if custom, ok := err.(baseerrors.CustomError); ok && custom.GetErrCode() == code.ErrBusinessCode {
			found.LegacyBusiness = true
			found.HTTPStatus = http.StatusOK
		}
		return found
	}
	return fromCoder(baseerrors.ParseCoder(err))
}

// Outer explicitly coded errors take precedence over their causes. Uncoded
// fmt/pkg-base wrappers are traversed, including joined errors in source order.
func resolve(err error, depth int) (Resolved, bool) {
	if err == nil || depth >= 64 {
		return Resolved{}, false
	}
	switch e := err.(type) {
	case *responsePolicyError:
		if e == nil {
			return Resolved{}, false
		}
		found, ok := resolve(e.cause, depth+1)
		if !ok {
			found = fromCoder(baseerrors.ParseCoder(e.cause))
		}
		policy := e.policy
		found.ResponsePolicy = &policy
		// Explicit policy survives uncoded wrappers. A coded outer error still
		// wins before traversal and therefore does not inherit a cause's policy.
		found.native = true
		return found, true
	case *RemoteError:
		if e == nil {
			return Resolved{}, false
		}
		return Resolved{Code: e.Code, Message: e.Message, Remote: e, legacyCode: e.LegacyBusiness && e.Code == code.ErrBusinessCode}, true
	case *Error:
		if e == nil {
			return Resolved{}, false
		}
		found := fromCoder(registered(e.BusinessCode))
		if definition, ok := messages.LookupService(e.BusinessCode); ok {
			// Service codes belong to our immutable registry, not the external
			// legacy registry. Do not let ParseCoder turn them into unknown code 1.
			found.Code = definition.Code
			found.HTTPStatus = definition.HTTPStatus
			found.Owner = definition.Owner
			found.Message, _, _ = messages.RenderService(e.BusinessCode, locale.Chinese, e.params)
			if found.Message == "" || e.argumentErr != nil {
				found.Message, _ = messages.Error(code.ErrUnknown, locale.Chinese)
			}
		}
		found.Params = copyParams(e.params)
		found.ArgumentError = e.argumentErr
		found.native = true
		return found, true
	}
	if custom, ok := err.(baseerrors.CustomError); ok {
		if custom.GetErrCode() == code.ErrBusinessCode {
			found := Resolved{Code: code.ErrBusinessCode, Message: custom.GetErrMessage(), legacyCode: true}
			// The generic YFK client retains its old 9999 shell while carrying
			// provenance in the cause. An outer replacement message is produced
			// locally and must not inherit the downstream text's language/owner.
			// Its unchanged cause remains available to errors.As for diagnostics.
			if inner, ok := resolveCause(err, depth); ok && inner.Remote != nil && inner.Remote.LegacyBusiness && inner.Remote.Code == code.ErrBusinessCode && found.Message == inner.Remote.Message {
				found.Remote = inner.Remote
			}
			return found, true
		}
		return fromCoder(baseerrors.ParseCoder(err)), true
	}
	if baseerrors.IsCoder(err) {
		return fromCoder(baseerrors.ParseCoder(err)), true
	}
	return resolveCause(err, depth)
}

func resolveCause(err error, depth int) (Resolved, bool) {
	if many, ok := err.(interface{ Unwrap() []error }); ok {
		for _, cause := range many.Unwrap() {
			if found, ok := resolve(cause, depth+1); ok {
				return found, true
			}
		}
	}
	if old, ok := err.(interface{ Cause() error }); ok {
		// pkg-base.withStack.Unwrap can skip its directly wrapped error.
		// Cause retains that layer, including an explicitly selected code.
		if cause := old.Cause(); cause != nil {
			return resolve(cause, depth+1)
		}
	}
	if one, ok := err.(interface{ Unwrap() error }); ok {
		return resolve(one.Unwrap(), depth+1)
	}
	return Resolved{}, false
}
