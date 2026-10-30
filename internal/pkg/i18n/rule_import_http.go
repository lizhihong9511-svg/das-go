package i18n

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const ruleImportBodyLimit = 1 << 20

// Read multipart parts directly: ParseMultipartForm may spill an uploaded file
// to disk. The entire request, including headers and form fields, is bounded.
func readRuleImportUpload(c *gin.Context, apply bool) (RuleImportPackage, RuleImportApplyRequest, error) {
	var pkg RuleImportPackage
	var request RuleImportApplyRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, ruleImportBodyLimit)
	reader, err := c.Request.MultipartReader()
	if err != nil {
		return pkg, request, errManagementInvalid
	}
	seen := map[string]bool{}
	var file []byte
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return pkg, request, errManagementInvalid
		}
		name := part.FormName()
		allowed := name == "file" || apply && (name == "baseVersion" || name == "catalogVersion" || name == "packageHash")
		if !allowed || seen[name] || (name == "file") != (part.FileName() != "") {
			_ = part.Close()
			return pkg, request, errManagementInvalid
		}
		seen[name] = true
		value, err := io.ReadAll(part)
		closeErr := part.Close()
		if err != nil || closeErr != nil {
			return pkg, request, errManagementInvalid
		}
		switch name {
		case "file":
			file = value
		case "baseVersion":
			request.BaseVersion = string(value)
		case "catalogVersion":
			request.CatalogVersion = string(value)
		case "packageHash":
			request.PackageHash = string(value)
		}
	}
	// Account for bytes after the final multipart boundary as well.
	if _, err := io.Copy(io.Discard, c.Request.Body); err != nil {
		return pkg, request, errManagementInvalid
	}
	if !seen["file"] || apply && (!seen["baseVersion"] || !seen["catalogVersion"] || !seen["packageHash"]) {
		return pkg, request, errManagementInvalid
	}
	decoder := json.NewDecoder(bytes.NewReader(file))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&pkg); err != nil {
		return pkg, request, errManagementInvalid
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return pkg, request, errManagementInvalid
	}
	return pkg, request, nil
}

func (f *Foundation) managementRuleImportPreview(c *gin.Context) {
	pkg, _, err := readRuleImportUpload(c, false)
	if err != nil {
		managementFailure(c, err)
		return
	}
	preview, err := f.engine.PreviewRuleImport(c.Request.Context(), pkg)
	if err != nil {
		managementFailure(c, err)
		return
	}
	managementResponse(c, http.StatusOK, 200, preview, nil)
}

func (f *Foundation) managementRuleImportApply(c *gin.Context) {
	pkg, request, err := readRuleImportUpload(c, true)
	if err != nil {
		managementFailure(c, err)
		return
	}
	result, err := f.engine.ApplyRuleImport(c.Request.Context(), pkg, request)
	if err != nil {
		managementFailure(c, err)
		return
	}
	code := http.StatusAccepted
	if result.Unchanged {
		code = http.StatusOK
	}
	if result.ReleaseID == "" || result.ReleaseID == "0" {
		managementResponse(c, code, 200, gin.H{"import": result, "status": gin.H{"status": "NOT_PUBLISHED", "scope": "CURRENT_INSTANCE", "saved": false}}, nil)
		return
	}
	// Publication is already committed. Reload/diagnostic failure cannot turn it
	// into an import failure, including when a duplicate import is a no-op.
	_ = f.engine.reloadContext(c.Request.Context())
	id, parseErr := strconv.ParseUint(result.ReleaseID, 10, 64)
	if parseErr == nil {
		status, err := f.releaseStatus(c.Request.Context(), id, f.engine.activeCatalog())
		if err == nil {
			managementResponse(c, code, 200, gin.H{"import": result, "status": status}, nil)
			return
		}
	}
	managementResponse(c, code, 200, gin.H{"import": result, "status": gin.H{"savedVersion": result.SavedVersion, "releaseId": result.ReleaseID, "saved": result.Saved, "status": "UNKNOWN", "scope": "CURRENT_INSTANCE", "reason": "STATUS_UNAVAILABLE"}}, nil)
}
