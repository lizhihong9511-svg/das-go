package response

import (
	"fmt"

	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/das-go/internal/pkg/messages"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// resolveError localizes registered local errors while retaining the original
// message of a remote error, whose numeric code may have a different meaning.
func resolveError(c *gin.Context, err error) (bizerr.Resolved, string) {
	return localizeResolved(c, bizerr.Resolve(err))
}

func resolveResponseError(c *gin.Context, err error, key *messages.Key) (bizerr.Resolved, string) {
	return responseErrorMessage(c, bizerr.Resolve(err), key)
}

func responseErrorMessage(c *gin.Context, resolved bizerr.Resolved, key *messages.Key) (bizerr.Resolved, string) {
	resolved, message := localizeResolved(c, resolved)
	if resolved.Remote != nil {
		return resolved, message
	}
	if key != nil {
		lang := locale.FromRequest(c.Request)
		var ok bool
		message, ok = messages.Business(*key, lang)
		if !ok {
			log.Errorf("国际化固定错误提示未注册；key=%q", *key)
			message, _ = messages.Error(code.ErrUnknown, lang)
		}
		resolved.MessageLanguage = lang
	} else if resolved.LegacyBusiness {
		if translated, ok := i18n.TranslateResponseMessage(c, message); ok {
			message = translated
			resolved.MessageLanguage = locale.English
		}
	}
	return resolved, message
}

func localizeResolved(c *gin.Context, resolved bizerr.Resolved) (bizerr.Resolved, string) {
	lang := locale.FromRequest(c.Request)
	message := resolved.Message
	if resolved.Remote == nil && !resolved.LegacyBusiness {
		if translated, found, err := messages.RenderService(resolved.Code, lang, resolved.Params); found {
			if resolved.ArgumentError != nil {
				err = resolved.ArgumentError
			}
			if err != nil {
				message = invalidTemplateMessage(resolved.Code, lang, err)
			} else {
				message = translated
			}
			resolved.MessageLanguage = lang
		} else if translated, ok := messages.Error(resolved.Code, lang); ok {
			message = translated
			if resolved.ArgumentError != nil || len(resolved.Params) != 0 {
				message = invalidTemplateMessage(resolved.Code, lang, fmt.Errorf("public code does not accept template parameters"))
			}
			resolved.MessageLanguage = lang
		}
	}
	return resolved, message
}

func invalidTemplateMessage(value int, lang string, err error) string {
	// Validation errors contain parameter names/types, never parameter values
	// or the underlying technical cause. The response keeps its original code.
	log.Errorf("invalid business error template parameters for code %d: %v", value, err)
	message, _ := messages.Error(code.ErrUnknown, lang)
	return message
}

func writeErrorHeaders(c *gin.Context, resolved bizerr.Resolved, status int) {
	source := ""
	if c.Request != nil {
		source = locale.Service(c.Request.Context())
	}
	if resolved.Owner != "" {
		source = resolved.Owner
	}
	// ApiResult deliberately uses HTTP 200 even for errors. Record the actual
	// origin response status, not the status suggested by its registered code.
	resolved.HTTPStatus = status
	bizerr.WriteHeaders(c.Writer.Header(), resolved, source, resolved.MessageLanguage)
}

func apiSuccessMessage(c *gin.Context) string {
	lang := locale.FromRequest(c.Request)
	if lang == "en" {
		return messages.Success(lang)
	}
	// ApiResult historically uses an English literal even for Chinese requests.
	return "success"
}
