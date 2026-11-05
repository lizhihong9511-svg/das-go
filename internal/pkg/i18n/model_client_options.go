package i18n

import (
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"text/template"
	"text/template/parse"
	"time"
	"unicode/utf8"
)

const (
	modelDefaultHTTPConcurrency = 4
	modelMaxHTTPConcurrency     = 16
)

type ModelGenerationOptions struct {
	Temperature   *float64 `json:"temperature,omitempty"`
	TopP          *float64 `json:"top_p,omitempty"`
	MinP          *float64 `json:"min_p,omitempty"`
	RepeatPenalty *float64 `json:"repeat_penalty,omitempty"`
	TopK          *int     `json:"top_k,omitempty"`
	MaxTokens     *int     `json:"max_tokens,omitempty"`
	Seed          *int64   `json:"seed,omitempty"`
}

type ModelClientOptions struct {
	Protocol, URL, Name, APIKeyEnv, TextPromptFile, HTMLPromptFile string
	HTTPConcurrency                                                int
	Generation                                                     ModelGenerationOptions
}

func modelOptionPointer[T any](value T) *T { return &value }

func DefaultModelClientOptions() ModelClientOptions {
	return ModelClientOptions{Protocol: "chat-completions", Name: "hy-mt2-7b", HTTPConcurrency: modelDefaultHTTPConcurrency,
		Generation: ModelGenerationOptions{Temperature: modelOptionPointer(0.7), TopP: modelOptionPointer(0.6), MaxTokens: modelOptionPointer(512)}}
}

const modelDefaultTextPrompt = "将以下文本翻译成{{.TargetLanguage}}，注意只需要输出翻译后的结果，不要额外解释：\n\n{{.SourceText}}"
const modelDefaultHTMLPrompt = "将以下受保护HTML中的{{.SourceLanguage}}文本翻译成{{.TargetLanguage}}。仅翻译span标签外的文本。原样保留全部span的完整标签、属性和内部内容，将每个span视为只能逐字符复制的不可修改片段。禁止改写、翻译或规范化受保护片段中的任何字符，包括全角括号（）、空格、数字、符号、字母大小写和单位。例如受保护的“（1#）”必须仍为“（1#）”，绝不能写成“(1#)”。保持所有data-das-token和translate=\"no\"属性原样。只输出翻译后的HTML，不增加解释、Markdown代码围栏或其他内容：\n\n{{.SourceText}}"

type modelPromptValues struct{ SourceText, SourceLanguage, TargetLanguage string }

// ValidateModelClientOptions also validates disabled configurations. An absent
// URL is permitted here; enabling a translator still requires a real endpoint.
// Validation reads configured template files and the API-key environment only.
func ValidateModelClientOptions(options ModelClientOptions) error {
	if strings.TrimSpace(options.URL) == "" {
		options.URL = "http://model.invalid"
	}
	_, err := NewModelTranslator(options, nil)
	return err
}

// NewModelTranslator snapshots configuration without contacting a service.
// Options, templates and the API secret remain fixed until restart.
func NewModelTranslator(options ModelClientOptions, client *http.Client) (Translator, error) {
	if options.Protocol == "" {
		options.Protocol = "chat-completions"
	}
	if options.Name == "" {
		options.Name = "hy-mt2-7b"
	}
	if options.HTTPConcurrency == 0 {
		options.HTTPConcurrency = modelDefaultHTTPConcurrency
	}
	if options.Protocol != "chat-completions" {
		return nil, errors.New("unsupported i18n model protocol")
	}
	if strings.TrimSpace(options.Name) != options.Name || len(options.Name) > 256 || strings.ContainsAny(options.Name, "\r\n\x00") || !utf8.ValidString(options.Name) {
		return nil, errors.New("invalid i18n model name")
	}
	if options.HTTPConcurrency < 1 || options.HTTPConcurrency > modelMaxHTTPConcurrency {
		return nil, fmt.Errorf("i18n model HTTP concurrency must be between 1 and %d", modelMaxHTTPConcurrency)
	}
	endpoint, err := modelChatEndpoint(options.URL)
	if err != nil {
		return nil, err
	}
	if err := validateModelGeneration(options.Generation); err != nil {
		return nil, err
	}
	textPrompt, err := loadModelPrompt(options.TextPromptFile, modelDefaultTextPrompt)
	if err != nil {
		return nil, err
	}
	htmlPrompt, err := loadModelPrompt(options.HTMLPromptFile, modelDefaultHTMLPrompt)
	if err != nil {
		return nil, err
	}
	var apiKey string
	if options.APIKeyEnv != "" {
		if !regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`).MatchString(options.APIKeyEnv) {
			return nil, errors.New("invalid i18n model API key environment variable name")
		}
		var exists bool
		apiKey, exists = os.LookupEnv(options.APIKeyEnv)
		if !exists || strings.TrimSpace(apiKey) == "" || strings.ContainsAny(apiKey, "\r\n\x00") {
			return nil, errors.New("i18n model API key environment variable is missing or invalid")
		}
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	copyClient := *client
	copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &ChatTranslator{endpoint: endpoint, name: options.Name, apiKey: apiKey, client: &copyClient,
		generation: cloneModelGeneration(options.Generation), textPrompt: textPrompt, htmlPrompt: htmlPrompt,
		permits: make(chan struct{}, options.HTTPConcurrency)}, nil
}

func modelChatEndpoint(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return "", errors.New("invalid translation service URL")
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return "", errors.New("invalid translation service URL port")
		}
	}
	path := strings.TrimRight(u.Path, "/")
	switch {
	case strings.HasSuffix(path, "/chat/completions"):
	case strings.HasSuffix(path, "/v1"):
		path += "/chat/completions"
	default:
		path += "/v1/chat/completions"
	}
	u.Path, u.RawPath = path, ""
	return u.String(), nil
}

func validateModelGeneration(g ModelGenerationOptions) error {
	for _, p := range []*float64{g.Temperature, g.TopP, g.MinP, g.RepeatPenalty} {
		if p != nil && (math.IsNaN(*p) || math.IsInf(*p, 0)) {
			return errors.New("model generation parameters must be finite")
		}
	}
	if g.Temperature != nil && (*g.Temperature < 0 || *g.Temperature > 2) {
		return errors.New("model temperature must be between 0 and 2")
	}
	if g.TopP != nil && (*g.TopP <= 0 || *g.TopP > 1) {
		return errors.New("model top_p must be greater than 0 and at most 1")
	}
	if g.MinP != nil && (*g.MinP < 0 || *g.MinP > 1) {
		return errors.New("model min_p must be between 0 and 1")
	}
	if g.RepeatPenalty != nil && *g.RepeatPenalty <= 0 {
		return errors.New("model repeat_penalty must be positive")
	}
	if g.TopK != nil && *g.TopK < 0 {
		return errors.New("model top_k must be nonnegative")
	}
	if g.MaxTokens != nil && *g.MaxTokens < 1 {
		return errors.New("model max_tokens must be positive")
	}
	return nil
}

func modelClonePointer[T any](p *T) *T {
	if p == nil {
		return nil
	}
	return modelOptionPointer(*p)
}
func cloneModelGeneration(g ModelGenerationOptions) ModelGenerationOptions {
	return ModelGenerationOptions{Temperature: modelClonePointer(g.Temperature), TopP: modelClonePointer(g.TopP), MinP: modelClonePointer(g.MinP), RepeatPenalty: modelClonePointer(g.RepeatPenalty), TopK: modelClonePointer(g.TopK), MaxTokens: modelClonePointer(g.MaxTokens), Seed: modelClonePointer(g.Seed)}
}

func loadModelPrompt(path, fallback string) (*template.Template, error) {
	source := fallback
	if path != "" {
		file, err := os.Open(path)
		if err != nil {
			return nil, errors.New("cannot read model prompt template")
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, (64<<10)+1))
		if err != nil || len(data) > 64<<10 || !utf8.Valid(data) {
			return nil, errors.New("invalid model prompt template size or encoding")
		}
		source = string(data)
	}
	if strings.TrimSpace(source) == "" || strings.ContainsRune(source, '\x00') {
		return nil, errors.New("invalid model prompt template")
	}
	prompt, err := template.New("model-prompt").Option("missingkey=error").Parse(source)
	if err != nil || len(prompt.Templates()) != 1 {
		return nil, errors.New("invalid model prompt template syntax")
	}
	sourceCount := 0
	for _, node := range prompt.Tree.Root.Nodes {
		switch node := node.(type) {
		case *parse.TextNode:
		case *parse.ActionNode:
			if len(node.Pipe.Decl) != 0 || len(node.Pipe.Cmds) != 1 || len(node.Pipe.Cmds[0].Args) != 1 {
				return nil, errors.New("model prompt accepts only simple placeholders")
			}
			field, ok := node.Pipe.Cmds[0].Args[0].(*parse.FieldNode)
			if !ok || len(field.Ident) != 1 {
				return nil, errors.New("model prompt accepts only simple placeholders")
			}
			switch field.Ident[0] {
			case "SourceText":
				sourceCount++
			case "SourceLanguage", "TargetLanguage":
			default:
				return nil, errors.New("unknown model prompt placeholder")
			}
		default:
			return nil, errors.New("model prompt accepts only text and placeholders")
		}
	}
	if sourceCount != 1 {
		return nil, errors.New("model prompt must contain SourceText exactly once")
	}
	return prompt, nil
}
