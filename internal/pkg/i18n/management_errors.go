package i18n

import (
	_ "embed"
	"errors"
	"log"
	"net/http"

	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/das-go/internal/pkg/messages"
	"github.com/gin-gonic/gin"
)

const (
	ManagementGone                  = 201512
	ManagementVersionConflict       = 201501
	ManagementBaseConflict          = 201502
	ManagementCatalogChanged        = 201503
	ManagementCursorInvalid         = 201509
	ManagementCatalogSyncDisabled   = 201510
	ManagementCatalogPreviewChanged = 201511
)

// The management module uses the existing immutable bilingual resource compiler.
// Its local registry does not replace a service's already installed business codes.
//
//go:embed management_resources/zh-CN.json
var managementChinese []byte

//go:embed management_resources/en.json
var managementEnglish []byte

var managementMessages = func() *messages.Registry {
	r, err := messages.CompileServices(messages.ServiceResources{
		Owner: "das-config-server", Chinese: managementChinese, English: managementEnglish,
		Definitions: []messages.Definition{
			{Code: ManagementVersionConflict, HTTPStatus: 409},
			{Code: ManagementGone, HTTPStatus: 410},
			{Code: ManagementBaseConflict, HTTPStatus: 409},
			{Code: ManagementCatalogChanged, HTTPStatus: 409},
			{Code: ManagementCursorInvalid, HTTPStatus: 400},
			{Code: ManagementCatalogSyncDisabled, HTTPStatus: 403},
			{Code: ManagementCatalogPreviewChanged, HTTPStatus: 409},
		},
	})
	if err != nil {
		panic(err)
	}
	return r
}()

var (
	errManagementGone     = errors.New("history is no longer available; use current configuration")
	errManagementInvalid  = errors.New("invalid management request")
	errManagementNotFound = errors.New("management record not found")
	errTranslationVersion = errors.New("translation version changed")
	errManagementCursor   = errors.New("invalid translation cursor")
)

type managementEnvelope struct {
	Code      int    `json:"code"`
	Msg       string `json:"msg"`
	RequestID string `json:"requestId"`
	Data      any    `json:"data"`
	Details   any    `json:"details,omitempty"`
}

func managementText(value int, lang string) string {
	if value == 200 {
		return messages.Success(lang)
	}
	if text, found, err := managementMessages.Render(value, lang, nil); found && err == nil {
		return text
	}
	text, _ := messages.Error(value, lang)
	return text
}

func managementResponse(c *gin.Context, status, value int, data, details any) {
	c.Header("Cache-Control", "no-store")
	c.Header("Vary", "lang, Accept-Language")
	if status >= 400 {
		c.JSON(status, gin.H{"code": value, "msg": managementText(value, locale.FromRequest(c.Request)), "requestId": c.Writer.Header().Get("X-Request-ID"), "data": nil, "details": details})
		return
	}
	c.JSON(status, managementEnvelope{Code: value, Msg: managementText(value, locale.FromRequest(c.Request)), RequestID: c.Writer.Header().Get("X-Request-ID"), Data: data, Details: details})
}

func managementFailure(c *gin.Context, err error) {
	status, value := http.StatusInternalServerError, code.ErrUnknown
	switch {
	case errors.Is(err, errManagementGone), errors.Is(err, errTranslationRetired):
		status, value = 410, ManagementGone
	case errors.Is(err, errCatalogSyncDisabled):
		status, value = 403, ManagementCatalogSyncDisabled
	case errors.Is(err, errCatalogPreviewChanged):
		status, value = 409, ManagementCatalogPreviewChanged
	case errors.Is(err, errTranslationVersion):
		status, value = 409, ManagementVersionConflict
	case errors.Is(err, ErrRuleVersionConflict):
		status, value = 409, ManagementBaseConflict
	case errors.Is(err, ErrRuleCatalogChanged):
		status, value = 409, ManagementCatalogChanged
	case errors.Is(err, errManagementCursor):
		status, value = 400, ManagementCursorInvalid
	case errors.Is(err, errManagementNotFound), errors.Is(err, ErrRuleNotFound):
		status, value = 404, code.ErrRecordNotFound
	case errors.Is(err, errManagementInvalid), errors.Is(err, ErrRuleInvalid):
		status, value = 400, code.ErrValidation
	default:
		log.Printf("国际化管理请求异常 requestId=%s：%v", c.Writer.Header().Get("X-Request-ID"), err)
	}
	managementResponse(c, status, value, nil, nil)
}
