package workflow

import (
	"fmt"
	"strings"
)

// Navigation docs that a behavior/entrypoint change should refresh.
var docsSyncDocPrefixes = []string{"docs", "documentation"}

// Keys are lowercase: Windows and macOS filesystems are case-insensitive,
// so CONTEXT.md and context.md must both count as navigation docs.
var docsSyncDocNames = map[string]bool{
	"readme.md":         true,
	"readme":            true,
	"repository_map.md": true,
	"context.md":        true,
}

// Entrypoint directories and files whose change usually alters how the
// project is run, wired, or deployed.
var docsSyncEntrypointSegments = map[string]bool{
	"cmd":         true,
	"api":         true,
	"routes":      true,
	"handlers":    true,
	"controllers": true,
	"pages":       true,
	"migrations":  true,
	"alembic":     true,
	"deploy":      true,
	"helm":        true,
	"charts":      true,
	"k8s":         true,
	"infra":       true,
}

var docsSyncEntrypointNames = map[string]bool{
	"main.go":             true,
	"main.py":             true,
	"main.rs":             true,
	"main.ts":             true,
	"index.ts":            true,
	"index.tsx":           true,
	"index.js":            true,
	"index.jsx":           true,
	"app.py":              true,
	"server.py":           true,
	"asgi.py":             true,
	"wsgi.py":             true,
	"manage.py":           true,
	"Dockerfile":          true,
	"docker-compose.yml":  true,
	"docker-compose.yaml": true,
	"compose.yml":         true,
	"compose.yaml":        true,
	"pyproject.toml":      true,
	"package.json":        true,
	"go.mod":              true,
	"Cargo.toml":          true,
	"Makefile":            true,
}

// checkDocsSync warns when a feature touches run/wiring entrypoints but no
// navigation docs. It reads Touches: declarations, so it works in the
// no-commit lane without guessing from diffs.
func checkDocsSync(result *CheckResult, display, content string) {
	refs := uniqueStrings(extractTouchesRefs(content))
	var entrypoints []string
	docsTouched := false
	for _, ref := range refs {
		segments := refSegments(ref)
		if isDocsRef(segments) {
			docsTouched = true
			continue
		}
		if isEntrypointRef(segments) {
			entrypoints = append(entrypoints, ref)
		}
	}
	if docsTouched || len(entrypoints) == 0 {
		return
	}
	result.AddStructuredWarn("docs_sync_missing", CategoryConsistency, display,
		fmt.Sprintf("entrypoints are touched (%s) but README.md / REPOSITORY_MAP.md / module module-context/context.md / docs are not — update navigation docs or add a docs task",
			strings.Join(entrypoints, ", ")))
}

func refSegments(ref string) []string {
	ref = strings.Trim(strings.TrimSpace(ref), "`")
	ref = strings.ReplaceAll(ref, "\\", "/")
	ref = strings.Trim(ref, "/")
	if ref == "" {
		return nil
	}
	parts := strings.Split(ref, "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.Trim(part, "*?[]")
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func isDocsRef(segments []string) bool {
	for _, segment := range segments {
		for _, prefix := range docsSyncDocPrefixes {
			if strings.EqualFold(segment, prefix) {
				return true
			}
		}
	}
	if len(segments) == 0 {
		return false
	}
	name := strings.ToLower(segments[len(segments)-1])
	if docsSyncDocNames[name] {
		return true
	}
	return strings.HasPrefix(name, "readme")
}

func isEntrypointRef(segments []string) bool {
	for _, segment := range segments {
		if docsSyncEntrypointSegments[segment] {
			return true
		}
	}
	if len(segments) == 0 {
		return false
	}
	return docsSyncEntrypointNames[segments[len(segments)-1]]
}
