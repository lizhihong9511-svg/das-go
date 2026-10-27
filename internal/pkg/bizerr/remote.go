package bizerr

import (
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/text/language"
)

const (
	HeaderErrorSource     = "X-DAS-Error-Source"
	HeaderErrorLanguage   = "X-DAS-Error-Language"
	HeaderErrorHTTPStatus = "X-DAS-Error-HTTP-Status"
)

// RemoteError preserves the downstream application code and rendered message.
// Metadata describes the error origin, never authority or authentication.
type RemoteError struct {
	Code           int
	Message        string
	Source         string
	Language       string
	HTTPStatus     int
	LegacyBusiness bool
}

func (e *RemoteError) Error() string { return e.Message }

func NewRemote(resp *http.Response, _ *http.Request, value int, message, source string, legacyBusiness bool) *RemoteError {
	// Request language is a preference, not evidence of the downstream text's
	// actual language. Keep unknown metadata empty for legacy services.
	e := &RemoteError{Code: value, Message: message, Source: source, LegacyBusiness: legacyBusiness}
	if resp == nil {
		return e
	}
	e.HTTPStatus = resp.StatusCode
	if origin := strings.TrimSpace(resp.Header.Get(HeaderErrorSource)); origin != "" {
		e.Source = origin
	}
	e.Language = responseMessageLanguage(resp.Header)
	if status, err := strconv.Atoi(resp.Header.Get(HeaderErrorHTTPStatus)); err == nil && status >= 100 && status <= 599 {
		e.HTTPStatus = status
	}
	return e
}

func responseMessageLanguage(header http.Header) string {
	// An explicitly supplied error-language header is authoritative. If it is
	// malformed, do not replace it with a potentially conflicting body language.
	if values := header.Values(HeaderErrorLanguage); len(values) != 0 {
		return singleMessageLanguage(values)
	}
	return singleMessageLanguage(header.Values("Content-Language"))
}

func singleMessageLanguage(values []string) string {
	if len(values) != 1 {
		return ""
	}
	value := strings.TrimSpace(values[0])
	if value == "" || value == "*" || strings.ContainsAny(value, ",;_") {
		return ""
	}
	tag, err := language.Parse(value)
	if err != nil {
		return ""
	}
	base, _, _ := tag.Raw()
	if base.String() == "und" {
		return ""
	}
	// This is metadata, not locale negotiation: never map traditional Chinese
	// or another valid language to the application's simplified Chinese default.
	return tag.String()
}

// WriteHeaders allows intermediate services to retain provenance without
// adding fields to the existing response JSON.
func WriteHeaders(header http.Header, resolved Resolved, source, lang string) {
	status := resolved.HTTPStatus
	if remote := resolved.Remote; remote != nil {
		source, lang, status = remote.Source, remote.Language, remote.HTTPStatus
	}
	if source != "" {
		header.Set(HeaderErrorSource, source)
	}
	if lang = singleMessageLanguage([]string{lang}); lang != "" {
		header.Set(HeaderErrorLanguage, lang)
	} else {
		header.Del(HeaderErrorLanguage)
		// A downstream consumer also accepts Content-Language as evidence.
		// Remove a stale middleware value instead of re-inventing provenance.
		header.Del("Content-Language")
	}
	if status >= 100 && status <= 599 {
		header.Set(HeaderErrorHTTPStatus, strconv.Itoa(status))
	}
}
