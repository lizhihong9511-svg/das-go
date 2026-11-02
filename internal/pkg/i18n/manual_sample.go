package i18n

import (
	"bytes"
	"context"
	"encoding/json"
	"git.utapp.cn/das-go/internal/pkg/i18n/fieldpath"
	"github.com/gin-gonic/gin"
	"io"
)

// Samples are inspected in memory only and are never sent to a translator.
func previewManualSample(ctx context.Context, path string, sample []byte) (gin.H, error) {
	parsed, err := fieldpath.Parse(path)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(sample))
	decoder.UseNumber()
	var root any
	if err = decoder.Decode(&root); err != nil {
		return nil, err
	}
	if err = decoder.Decode(new(any)); err != io.EOF {
		return nil, errManagementInvalid
	}
	matched := 0
	examples := []string{}
	err = fieldpath.NewWalker(ctx).Walk(root, parsed, func(_ fieldpath.Reference, text string) error {
		matched++
		if len(examples) < 20 {
			runes := []rune(text)
			if len(runes) > 256 {
				text = string(runes[:256]) + "…"
			}
			examples = append(examples, text)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return gin.H{"valid": true, "matched": matched, "examples": examples}, nil
}
