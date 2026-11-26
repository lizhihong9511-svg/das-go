package messages

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"git.utapp.cn/das-go/internal/pkg/locale"
)

// ResourceOptions is supplied after application configuration has been read.
// Relative paths are resolved against ConfigFile, never an implicit workdir.
type ResourceOptions struct {
	Directory            string
	ConfigFile           string
	DefaultErrorLanguage string
	BusinessLanguage     string
}

type ResourceFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type ResourceReport struct {
	Directory            string         `json:"directory,omitempty"`
	FixedLanguages       []string       `json:"fixedLanguages"`
	DefaultErrorLanguage string         `json:"defaultErrorLanguage"`
	BusinessLanguage     string         `json:"businessLanguage"`
	ServiceOwners        []string       `json:"serviceOwners"`
	BusinessOwners       []string       `json:"businessOwners"`
	Files                []ResourceFile `json:"files"`
}

type configuredCatalog struct {
	options  ResourceOptions
	public   map[string]map[int]string
	prompts  map[string]map[Key]string
	services *Registry
	business *BusinessRegistry
	report   ResourceReport
}

var configuredResources atomic.Pointer[configuredCatalog]
var startupCatalogMu sync.Mutex

const (
	successKey     Key = "public.response.success"
	apiSuccessKey  Key = "public.response.api_success"
	coreSuccessKey Key = "public.response.core_success"
)

func catalogSealed() bool { return configuredResources.Load() != nil }

func currentServiceRegistry() *Registry {
	if current := configuredResources.Load(); current != nil {
		return current.services
	}
	return serviceRegistry.Load()
}

func currentBusinessRegistry() *BusinessRegistry {
	if current := configuredResources.Load(); current != nil {
		return current.business
	}
	return businessTemplateRegistry.Load()
}

// ConfigureResources compiles all candidates before publishing one immutable
// snapshot. Repeating identical startup options is safe, but never reloads disk.
// Changing resources or language requires a new process.
func ConfigureResources(options ResourceOptions) (ResourceReport, error) {
	startupCatalogMu.Lock()
	defer startupCatalogMu.Unlock()
	options, err := normalizeResourceOptions(options)
	if err != nil {
		return ResourceReport{}, err
	}
	if current := configuredResources.Load(); current != nil {
		if current.options != options {
			return ResourceReport{}, fmt.Errorf("language resources are initialized; changing configuration requires a restart")
		}
		return copyResourceReport(current.report), nil
	}
	candidate, err := compileConfiguredCatalog(options)
	if err != nil {
		return ResourceReport{}, err
	}
	// No operation which can fail follows installation of the request selector.
	// Applications call this before starting HTTP, consumers, or scheduled jobs.
	if err := locale.InstallFixedLanguages(candidate.report.FixedLanguages, options.DefaultErrorLanguage); err != nil {
		return ResourceReport{}, err
	}
	configuredResources.Store(candidate)
	return copyResourceReport(candidate.report), nil
}

func normalizeResourceOptions(options ResourceOptions) (ResourceOptions, error) {
	for _, target := range []*string{&options.DefaultErrorLanguage, &options.BusinessLanguage} {
		if *target == "" {
			*target = locale.Chinese
		}
		tag, err := businessLanguageTag(*target)
		if err != nil {
			return options, err
		}
		*target = tag.String()
	}
	if options.Directory != "" {
		if strings.TrimSpace(options.Directory) != options.Directory {
			return options, fmt.Errorf("i18n.resource-dir contains surrounding whitespace")
		}
		if !filepath.IsAbs(options.Directory) {
			if options.ConfigFile == "" {
				return options, fmt.Errorf("relative i18n.resource-dir requires the service configuration file path")
			}
			config, err := filepath.Abs(options.ConfigFile)
			if err != nil {
				return options, err
			}
			options.Directory = filepath.Join(filepath.Dir(config), options.Directory)
		}
		options.Directory = filepath.Clean(options.Directory)
	}
	// Only the resolved resource path matters for repeat initialization.
	options.ConfigFile = ""
	return options, nil
}

func compileConfiguredCatalog(options ResourceOptions) (*configuredCatalog, error) {
	MustLoad()
	candidate := &configuredCatalog{options: options, public: maps.Clone(catalog), prompts: builtinPrompts(), services: serviceRegistry.Load(), business: businessTemplateRegistry.Load()}
	var files fs.FS
	if options.Directory != "" {
		info, err := os.Stat(options.Directory)
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("i18n.resource-dir must be a readable directory: %s", options.Directory)
		}
		files = &cachedResourceFS{FS: os.DirFS(options.Directory), contents: make(map[string][]byte)}
		if err := validateExternalLayout(files); err != nil {
			return nil, err
		}
		public, err := externalLanguageFiles(files, "public/errors", &candidate.report)
		if err != nil {
			return nil, err
		}
		for lang, data := range public {
			entries, err := decode(data)
			if err != nil {
				return nil, fmt.Errorf("public errors %s: %w", lang, err)
			}
			if err := validate(entries, lang); err != nil {
				return nil, err
			}
			candidate.public[lang] = entries
		}
		prompts, err := externalLanguageFiles(files, "public/prompts", &candidate.report)
		if err != nil {
			return nil, err
		}
		for lang, data := range prompts {
			entries, err := decodeBusiness(data)
			if err != nil {
				return nil, fmt.Errorf("public prompts %s: %w", lang, err)
			}
			if err := validatePrompts(entries); err != nil {
				return nil, fmt.Errorf("public prompts %s: %w", lang, err)
			}
			candidate.prompts[lang] = entries
		}
	}
	if candidate.services != nil {
		bundles := make([]ServiceResources, 0, len(candidate.services.sources))
		for _, owner := range slices.Sorted(maps.Keys(candidate.services.sources)) {
			bundle := candidate.services.sources[owner]
			bundle.Languages = maps.Clone(bundle.Languages)
			if files != nil {
				additional, err := externalLanguageFiles(files, owner+"/errors", &candidate.report)
				if err != nil {
					return nil, err
				}
				maps.Copy(bundle.Languages, additional)
			}
			bundles = append(bundles, bundle)
		}
		compiled, err := CompileServices(bundles...)
		if err != nil {
			return nil, err
		}
		candidate.services = compiled
		candidate.report.ServiceOwners = slices.Sorted(maps.Keys(compiled.sources))
	}
	if candidate.business != nil {
		bundles := make([]BusinessResources, 0, len(candidate.business.sources))
		for _, owner := range slices.Sorted(maps.Keys(candidate.business.sources)) {
			baseline := candidate.business.sources[owner]
			bundle := baseline
			bundle.Languages = maps.Clone(baseline.Languages)
			if files != nil {
				root := owner + "/biztext"
				if _, err := fs.Stat(files, root); err == nil {
					external, err := LoadBusinessResources(owner, baseline.Definitions, files, root)
					if err != nil {
						return nil, err
					}
					for lang, data := range external.Languages {
						if err := validateExternalBusinessContract(baseline, lang, data); err != nil {
							return nil, err
						}
						bundle.Languages[lang] = data
					}
					if err := recordBusinessFiles(files, root, &candidate.report); err != nil {
						return nil, err
					}
				} else if !os.IsNotExist(err) {
					return nil, fmt.Errorf("read %s: %w", root, err)
				}
			}
			bundles = append(bundles, bundle)
		}
		compiled, err := CompileBusiness(bundles...)
		if err != nil {
			return nil, err
		}
		if err := compiled.ValidateLanguage(options.BusinessLanguage); err != nil {
			return nil, err
		}
		candidate.business = compiled
		candidate.report.BusinessOwners = slices.Sorted(maps.Keys(compiled.sources))
	}
	// A fixed language is an all-or-nothing package across every linked owner,
	// public errors and legacy prompts. Never silently advertise a partial one.
	languages := make(map[string]bool)
	for lang := range candidate.public {
		languages[lang] = true
	}
	for lang := range candidate.prompts {
		languages[lang] = true
	}
	if candidate.services != nil {
		for _, bundle := range candidate.services.sources {
			for lang := range bundle.Languages {
				languages[lang] = true
			}
		}
	}
	for _, lang := range slices.Sorted(maps.Keys(languages)) {
		if candidate.public[lang] == nil {
			return nil, fmt.Errorf("missing %s public error resources", lang)
		}
		if candidate.prompts[lang] == nil {
			return nil, fmt.Errorf("missing %s public prompt resources", lang)
		}
		if candidate.services != nil {
			for owner, bundle := range candidate.services.sources {
				if bundle.Languages[lang] == nil {
					return nil, fmt.Errorf("missing %s error resources for %s", lang, owner)
				}
			}
		}
		candidate.report.FixedLanguages = append(candidate.report.FixedLanguages, lang)
	}
	if !languages[options.DefaultErrorLanguage] {
		return nil, fmt.Errorf("missing %s default error resources", options.DefaultErrorLanguage)
	}
	if files != nil && len(candidate.report.Files) == 0 {
		return nil, fmt.Errorf("i18n.resource-dir contains no resources for this process: %s", options.Directory)
	}
	candidate.report.Directory = options.Directory
	candidate.report.DefaultErrorLanguage = options.DefaultErrorLanguage
	candidate.report.BusinessLanguage = options.BusinessLanguage
	slices.SortFunc(candidate.report.Files, func(a, b ResourceFile) int { return strings.Compare(a.Path, b.Path) })
	return candidate, nil
}

func builtinPrompts() map[string]map[Key]string {
	result := make(map[string]map[Key]string)
	for lang, source := range businessCatalog {
		entries := maps.Clone(source)
		entries[successKey], entries[apiSuccessKey], entries[coreSuccessKey] = "成功", "success", "ok"
		if lang == locale.English {
			entries[successKey], entries[apiSuccessKey] = "Success", "Success"
		}
		result[lang] = entries
	}
	return result
}

func validatePrompts(entries map[Key]string) error {
	if len(entries) != len(businessKeys)+3 {
		return fmt.Errorf("resources and registered fixed prompts differ")
	}
	for _, key := range append(append([]Key(nil), businessKeys[:]...), successKey, apiSuccessKey, coreSuccessKey) {
		if strings.TrimSpace(entries[key]) == "" {
			return fmt.Errorf("missing fixed prompt %q", key)
		}
	}
	return nil
}

func validateExternalLayout(files fs.FS) error {
	owners, err := fs.ReadDir(files, ".")
	if err != nil {
		return fmt.Errorf("read resource root: %w", err)
	}
	for _, owner := range owners {
		_, known := ownerSegment(owner.Name())
		if !owner.IsDir() || (owner.Name() != "public" && !known) {
			return fmt.Errorf("unknown resource root entry %q; expected public or a service owner directory", owner.Name())
		}
		categories, err := fs.ReadDir(files, owner.Name())
		if err != nil {
			return err
		}
		for _, category := range categories {
			valid := category.Name() == "errors" || (owner.Name() == "public" && category.Name() == "prompts") || (owner.Name() != "public" && category.Name() == "biztext")
			if !category.IsDir() || !valid {
				return fmt.Errorf("unknown resource category %s/%s", owner.Name(), category.Name())
			}
		}
	}
	return nil
}

func externalLanguageFiles(files fs.FS, directory string, report *ResourceReport) (map[string][]byte, error) {
	entries, err := fs.ReadDir(files, directory)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", directory, err)
	}
	result := make(map[string][]byte)
	for _, entry := range entries {
		if entry.IsDir() || path.Ext(entry.Name()) != ".json" {
			return nil, fmt.Errorf("expected language JSON below %s: %s", directory, entry.Name())
		}
		if !entry.Type().IsRegular() {
			return nil, fmt.Errorf("resource is not a regular file: %s", entry.Name())
		}
		tag, err := businessLanguageTag(strings.TrimSuffix(entry.Name(), ".json"))
		if err != nil {
			return nil, err
		}
		lang := tag.String()
		if _, found := result[lang]; found {
			return nil, fmt.Errorf("duplicate normalized language %s below %s", lang, directory)
		}
		name := path.Join(directory, entry.Name())
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		result[lang] = data
		recordResourceFile(report, name, data)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("empty resource directory: %s", directory)
	}
	return result, nil
}

func recordResourceFile(report *ResourceReport, name string, data []byte) {
	hash := sha256.Sum256(data)
	report.Files = append(report.Files, ResourceFile{Path: name, SHA256: hex.EncodeToString(hash[:])})
}

// Keep evidence hashes tied to the exact bytes used by the compiler, even if
// an operator edits a file while startup is still assembling the catalog.
type cachedResourceFS struct {
	fs.FS
	contents map[string][]byte
}

func (files *cachedResourceFS) ReadFile(name string) ([]byte, error) {
	if data, found := files.contents[name]; found {
		return slices.Clone(data), nil
	}
	data, err := fs.ReadFile(files.FS, name)
	if err != nil {
		return nil, err
	}
	files.contents[name] = slices.Clone(data)
	return data, nil
}

func recordBusinessFiles(files fs.FS, root string, report *ResourceReport) error {
	cached, ok := files.(*cachedResourceFS)
	if !ok {
		return fmt.Errorf("resource evidence requires the startup file cache")
	}
	for name, data := range cached.contents {
		if strings.HasPrefix(name, root+"/") && path.Ext(name) == ".json" {
			recordResourceFile(report, name, data)
		}
	}
	return nil
}
func validateExternalBusinessContract(baseline BusinessResources, lang string, data []byte) error {
	// Derive contracts from embedded resources; no handwritten parameter schema.
	base, err := decodeBusinessMessages(baseline.Languages[locale.English])
	if err != nil {
		return err
	}
	additional, err := decodeBusinessMessages(data)
	if err != nil {
		return fmt.Errorf("%s %s: %w", baseline.Owner, lang, err)
	}
	for key, forms := range additional {
		original, known := base[key]
		if !known {
			continue
		} // CompileBusiness reports unknown keys.
		names := func(forms map[string]string) ([]string, error) {
			set := make(map[string]bool)
			for _, value := range forms {
				parsed, err := parseBusinessTemplate(value)
				if err != nil {
					return nil, err
				}
				for _, name := range parsed.names {
					set[name] = true
				}
			}
			return slices.Sorted(maps.Keys(set)), nil
		}
		before, err := names(original)
		if err != nil {
			return err
		}
		after, err := names(forms)
		if err != nil {
			return fmt.Errorf("%s %s %q: %w", baseline.Owner, lang, key, err)
		}
		if !slices.Equal(before, after) {
			return fmt.Errorf("%s %s key %q changes embedded parameter names", baseline.Owner, lang, key)
		}
		// Existing plain RenderBusiness calls do not provide a plural count.
		if len(forms) > 1 && len(original) == 1 {
			pluralBaseline := false
			for _, source := range baseline.Languages {
				messages, err := decodeBusinessMessages(source)
				if err != nil {
					return err
				}
				if len(messages[key]) > 1 {
					pluralBaseline = true
				}
			}
			if !pluralBaseline {
				return fmt.Errorf("%s %s key %q introduces plural selection; adapt the call to RenderBusinessPlural before publishing this resource", baseline.Owner, lang, key)
			}
		}
	}
	return nil
}

func copyResourceReport(source ResourceReport) ResourceReport {
	source.FixedLanguages = slices.Clone(source.FixedLanguages)
	source.ServiceOwners = slices.Clone(source.ServiceOwners)
	source.BusinessOwners = slices.Clone(source.BusinessOwners)
	source.Files = slices.Clone(source.Files)
	return source
}

func fixedPrompt(key Key, lang string) (string, bool) {
	if current := configuredResources.Load(); current != nil {
		tag, err := businessLanguageTag(lang)
		if err != nil {
			return "", false
		}
		text, found := current.prompts[tag.String()][key]
		return text, found
	}
	if lang != locale.English {
		lang = locale.Chinese
	}
	switch key {
	case successKey:
		if lang == locale.English {
			return "Success", true
		}
		return "成功", true
	case apiSuccessKey:
		if lang == locale.English {
			return "Success", true
		}
		return "success", true
	case coreSuccessKey:
		return "ok", true
	}
	text, found := businessCatalog[lang][key]
	return text, found
}

func APISuccess(lang string) string  { text, _ := fixedPrompt(apiSuccessKey, lang); return text }
func CoreSuccess(lang string) string { text, _ := fixedPrompt(coreSuccessKey, lang); return text }
