package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"unicode/utf8"

	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/internal/pkg/locale"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

const TextTranslationPath = "/config/i18n/v2/translate/batch"
const textTranslationMaxBody = 256 << 10

// InstallTextTranslationRouter shares the application's existing Foundation.
// A disabled foundation still has a stable, explicit unavailable response.
func InstallTextTranslationRouter(router *gin.Engine, foundation *i18n.Foundation) {
	g := router.Group("/config/i18n/v2/translate")
	g.Use(dasmiddleware.RequestIDMiddleware())
	g.POST("/batch", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("Vary", "lang, Accept-Language, X-DAS-Response-Mode")
		fail := func(value, status int) {
			response.WriteYfkTextBatch(c, bizerr.WithResponsePolicy(bizerr.New(value), bizerr.ResponsePolicy{HTTPStatus: status, Success: false}), nil, nil)
		}
		body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, textTranslationMaxBody))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				fail(code.ErrValidation, http.StatusRequestEntityTooLarge)
			} else {
				fail(code.ErrBind, http.StatusBadRequest)
			}
			return
		}
		if !utf8.Valid(body) {
			fail(code.ErrBind, http.StatusBadRequest)
			return
		}
		var wire struct {
			SceneCode *string `json:"sceneCode"`
			Items     *[]struct {
				ItemID *string `json:"itemId"`
				Text   *string `json:"text"`
			} `json:"items"`
		}
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&wire); err != nil {
			fail(code.ErrBind, http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			fail(code.ErrBind, http.StatusBadRequest)
			return
		}
		if wire.SceneCode == nil || wire.Items == nil {
			fail(code.ErrValidation, http.StatusBadRequest)
			return
		}
		request := i18n.TextBatchRequest{SceneCode: *wire.SceneCode, Items: make([]i18n.TextBatchItem, len(*wire.Items))}
		for n, item := range *wire.Items {
			if item.ItemID == nil || item.Text == nil {
				fail(code.ErrValidation, http.StatusBadRequest)
				return
			}
			request.Items[n] = i18n.TextBatchItem{ItemID: *item.ItemID, Text: *item.Text}
		}
		result, err := foundation.ResolveTextBatch(c.Request.Context(), request, locale.FromRequest(c.Request), locale.IsRaw(c.Request.Context()))
		if err != nil {
			if errors.Is(err, i18n.ErrTextBatchInvalid) {
				fail(code.ErrValidation, http.StatusBadRequest)
			} else {
				log.Errorf("public text batch unavailable: %v", err)
				fail(code.ErrTranslationUnavailable, http.StatusOK)
			}
			return
		}
		response.WriteYfkTextBatch(c, nil, result, func() { foundation.RecordTextBatchUsage(result.UsedIDs) })
	})
}
