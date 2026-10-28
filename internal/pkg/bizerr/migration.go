package bizerr

import "git.utapp.cn/das-go/internal/pkg/code"

// migratedError keeps the original diagnostic text for non-HTTP consumers.
// Only the error chain carries the new, explicitly selected response identity.
type migratedError struct {
	original error
	coded    error
}

type diagnosticCause struct{ original, cause error }

func (e *diagnosticCause) Error() string   { return e.original.Error() }
func (e *diagnosticCause) Unwrap() []error { return []error{e.cause, e.original} }

func (e *migratedError) Error() string { return e.original.Error() }
func (e *migratedError) Unwrap() error { return e.coded }

// MigrateLocal attaches a fixed response code at an audited local failure site.
// Internal Error() users keep their old text; HTTP writers can recover the code,
// parameters and explicit original policy. Already classified errors pass through.
func MigrateLocal(original error, value int, policy ResponsePolicy, params ...Params) error {
	if original == nil {
		return nil
	}
	old := Resolve(original)
	if old.Remote != nil || old.Owner != "" || !unclassifiedCode(old.Code) {
		return original
	}
	if old.ResponsePolicy != nil {
		policy = *old.ResponsePolicy
	}
	return &migratedError{original: original, coded: WithResponsePolicy(Wrap(original, value, params...), policy)}
}

// MigrateWithCause retains an exception that old string-formatting discarded.
// It preserves the outer path's audited policy even when the recovered identity
// belongs to a downstream service. No diagnostic text is used to select a code.
func MigrateWithCause(original, cause error, value int, policy ResponsePolicy, params ...Params) error {
	if original == nil {
		return nil
	}
	if cause == nil {
		return MigrateLocal(original, value, policy, params...)
	}
	combined := &diagnosticCause{original: original, cause: cause}
	return WithResponsePolicy(MigrateLocal(combined, value, policy, params...), policy)
}

func unclassifiedCode(value int) bool {
	switch value {
	case 1, 400, 500, code.ErrBusinessCode, code.ErrUnknown, code.ErrBind,
		code.ErrValidation, code.ErrRecordNotFound, code.ErrCallApi,
		code.ErrDatabase, code.ErrInvalidJSON, code.ErrDecodingJSON:
		return true
	}
	return false
}
