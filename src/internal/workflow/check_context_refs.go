package workflow

import (
	"fmt"
	"path/filepath"
	"strings"
)

// checkContextFileRefs warns when a Context: header names a module contract
// that does not exist. The header is a manifest of what the feature relied on,
// so a stale path hides the real source of truth instead of helping review.
func checkContextFileRefs(result *CheckResult, root, display, text string) {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if !strings.HasPrefix(strings.ToLower(trimmed), "context:") {
			continue
		}
		value := trimmed[len("context:"):]
		for _, part := range strings.Split(value, ",") {
			ref := strings.Trim(strings.TrimSpace(part), "`")
			if !isModuleContextRef(ref) {
				continue
			}
			if fileExists(filepath.Join(root, filepath.FromSlash(ref))) {
				continue
			}
			result.AddStructuredWarn("context_reference_missing", CategoryConsistency, display,
				fmt.Sprintf("Context references %s but the file does not exist — run /spk-module-context for that module or drop the reference", ref))
		}
	}
}

func isModuleContextRef(ref string) bool {
	if ref == "" || strings.ContainsAny(ref, "<>") {
		return false
	}
	ref = strings.ReplaceAll(ref, "\\", "/")
	return strings.HasSuffix(ref, "/module-context/context.md") ||
		strings.HasSuffix(ref, "/.agent/context.md") ||
		strings.HasSuffix(ref, "/CONTEXT.md")
}

// checkContextManifest warns when a spec has no Context: header. The header is
// how a package records what it read (summary, map, module contracts); without
// it the artifact cannot be audited later.
func checkContextManifest(result *CheckResult, display, text string) {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(trimmed), "context:") && strings.TrimSpace(trimmed[len("context:"):]) != "" {
			return
		}
	}
	result.AddStructuredWarn("context_manifest_missing", CategoryConsistency, display,
		"spec has no Context: header — copy the Context: line from the spec template (summary, map, touched module-context files)")
}
