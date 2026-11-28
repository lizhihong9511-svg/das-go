package service

// isolationBlockingTag uses immutable built-in codes. Keep the old name check as
// a compatibility fallback for legacy/custom tags without a recognized code.
func isolationBlockingTag(typeCode, typeName string) bool {
	switch typeCode {
	case "JIANXIU", "JIEDI", "JINZHICAOZUO", "SHIYAN", "JINGGAO":
		return true
	}
	return containsString(faTagList, typeName)
}
