package response

import (
	"net/http"

	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"github.com/gin-gonic/gin"
)

// fixedErrorCode is an explicitly selected local failure, never wire data.
type fixedErrorCode struct {
	value  int
	params []bizerr.Params
}

// recodeLocalFailure retains the old writer policy before replacing a generic
// local code. Rendered downstream errors and already specific codes keep their
// identity, even when a caller supplied a generic query-failed fallback.
func recodeLocalFailure(err error, selected *fixedErrorCode) error {
	if err == nil || selected == nil {
		return err
	}
	old := bizerr.Resolve(err)
	if old.Remote != nil || old.Owner != "" || !genericFailureCode(old.Code) {
		return err
	}
	policy := bizerr.ResponsePolicy{HTTPStatus: old.HTTPStatus, Success: true}
	if old.LegacyBusiness {
		policy = bizerr.ResponsePolicy{HTTPStatus: http.StatusOK, Success: false}
	}
	if old.ResponsePolicy != nil {
		policy = *old.ResponsePolicy
	}
	return bizerr.WithResponsePolicy(bizerr.Wrap(err, selected.value, selected.params...), policy)
}

func genericFailureCode(value int) bool {
	switch value {
	case 1, 400, 500, code.ErrBusinessCode, code.ErrUnknown, code.ErrBind,
		code.ErrValidation, code.ErrRecordNotFound, code.ErrCallApi,
		code.ErrDatabase, code.ErrInvalidJSON, code.ErrDecodingJSON:
		return true
	}
	return false
}

// FailWithCode renders an explicitly chosen local business error. ApiResult's
// existing HTTP 200, false, null envelope is retained.
func FailWithCode(c *gin.Context, value int, params ...bizerr.Params) {
	Fail(c, bizerr.New(value, params...))
}

// FailWithErrorCode changes only an unclassified local failure's code/prompt.
func FailWithErrorCode(c *gin.Context, err error, value int, params ...bizerr.Params) {
	Fail(c, recodeLocalFailure(err, &fixedErrorCode{value: value, params: params}))
}

// LocalizedError supports explicitly audited direct-JSON and embedded failure
// exits. The caller retains its JSON shape and supplies the actual HTTP status.
func LocalizedError(c *gin.Context, err error, actualHTTP int) (bizerr.Resolved, string) {
	resolved, message := resolveError(c, err)
	writeErrorHeaders(c, resolved, actualHTTP)
	return resolved, message
}

// WithYfkErrorCode selects a numeric local fallback without changing the old
// error's HTTP/success classification. Success and downstream errors ignore it.
func WithYfkErrorCode(value int, params ...bizerr.Params) YfkOption {
	return func(resp *YfkResponse) {
		resp.errorCode = &fixedErrorCode{value: value, params: params}
	}
}

// WithDasErrorCode is the DAS counterpart of WithYfkErrorCode.
func WithDasErrorCode(value int, params ...bizerr.Params) DasOption {
	return func(resp *DasResponse) {
		resp.errorCode = &fixedErrorCode{value: value, params: params}
	}
}
