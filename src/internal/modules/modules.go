// Package modules resolves a repository path to the module that owns it.
//
// A module is the nearest ancestor directory that carries a module bundle:
// module-context/context.md (current layout), a legacy .agent/context.md, or a
// pre-bundle CONTEXT.md. Keeping the resolution here means `where`, `resume`,
// `log` and the history checks agree on boundaries, including paths written
// with Windows separators.
package modules

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	// CanonicalDir is the module bundle directory.
	CanonicalDir = "module-context"
	// LegacyBundleDir is the pre-rename bundle directory, still readable.
	LegacyBundleDir = ".agent"
	// ContextFile is the contract inside a bundle.
	ContextFile = "context.md"
	// HistoryDir is the change history inside a bundle.
	HistoryDir = "changelog"
	// LegacyContextFile is the pre-bundle contract file.
	LegacyContextFile = "CONTEXT.md"
)

// Kinds of module layout, newest first.
const (
	KindBundle       = CanonicalDir
	KindLegacyBundle = LegacyBundleDir
	KindLegacyFile   = LegacyContextFile
)

// Module is a resolved module boundary.
type Module struct {
	// Path is repo-relative with forward slashes; "" means the project root.
	Path string `json:"path"`
	// ContextPath is the contract file, repo-relative with forward slashes.
	ContextPath string `json:"context_path,omitempty"`
	// HistoryDir is the directory holding change fragments, if it exists.
	HistoryDir string `json:"history_dir,omitempty"`
	// Kind names the layout that matched: module-context, .agent, or CONTEXT.md.
	Kind string `json:"kind,omitempty"`
	// Legacy is true for any layout older than module-context.
	Legacy bool `json:"legacy,omitempty"`
}

// IsRoot reports whether the module is the project root fallback.
func (m Module) IsRoot() bool { return m.Path == "" }

// Resolve finds the module that owns target, walking up to root. target may be
// a file or a directory, relative or absolute, and may use either separator.
func Resolve(root, target string) (Module, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return Module{}, err
	}
	if strings.TrimSpace(target) == "" {
		target = root
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(root, filepath.FromSlash(strings.ReplaceAll(target, "\\", "/")))
	}
	target, err = filepath.Abs(target)
	if err != nil {
		return Module{}, err
	}
	info, statErr := os.Stat(target)
	if statErr == nil && !info.IsDir() {
		target = filepath.Dir(target)
	}
	for {
		if module, ok := at(root, target); ok {
			return module, nil
		}
		if samePath(root, target) {
			break
		}
		parent := filepath.Dir(target)
		if samePath(parent, target) {
			break
		}
		target = parent
	}
	return Module{}, nil
}

// at reports whether dir is a module boundary, preferring the current layout.
func at(root, dir string) (Module, bool) {
	canonical := filepath.Join(dir, CanonicalDir, ContextFile)
	if isFile(canonical) {
		module := Module{
			Path:        rel(root, dir),
			ContextPath: rel(root, canonical),
			Kind:        KindBundle,
		}
		if history := filepath.Join(dir, CanonicalDir, HistoryDir); isDir(history) {
			module.HistoryDir = rel(root, history)
		}
		return module, true
	}
	legacyBundle := filepath.Join(dir, LegacyBundleDir, ContextFile)
	if isFile(legacyBundle) {
		module := Module{
			Path:        rel(root, dir),
			ContextPath: rel(root, legacyBundle),
			Kind:        KindLegacyBundle,
			Legacy:      true,
		}
		if history := filepath.Join(dir, LegacyBundleDir, HistoryDir); isDir(history) {
			module.HistoryDir = rel(root, history)
		}
		return module, true
	}
	legacyFile := filepath.Join(dir, LegacyContextFile)
	if isFile(legacyFile) {
		return Module{
			Path:        rel(root, dir),
			ContextPath: rel(root, legacyFile),
			Kind:        KindLegacyFile,
			Legacy:      true,
		}, true
	}
	return Module{}, false
}

// VerifyCommands returns the commands listed under "## Verify" in the module
// contract. It reads at most the contract file and understands "- cmd" and
// fenced blocks, so a Windows checkout with CRLF parses the same.
func VerifyCommands(root, contextPath string) []string {
	if contextPath == "" {
		return nil
	}
	content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(contextPath)))
	if err != nil {
		return nil
	}
	text := strings.ReplaceAll(string(content), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	var out []string
	inSection, inFence := false, false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			heading := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "##")))
			inSection = heading == "verify" || strings.HasPrefix(heading, "verify ")
			inFence = false
			continue
		}
		if !inSection {
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			continue
		}
		if trimmed == "" {
			continue
		}
		if inFence {
			out = append(out, strings.Trim(trimmed, "`"))
			continue
		}
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			value := strings.TrimSpace(trimmed[2:])
			// A bullet may be `command` — an explanation; keep only the code.
			if strings.HasPrefix(value, "`") && !strings.HasPrefix(value, "``") {
				if end := strings.Index(value[1:], "`"); end >= 0 {
					value = value[1 : end+1]
				}
			}
			out = append(out, strings.Trim(value, "`"))
		}
	}
	return out
}

func rel(root, path string) string {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	if relative == "." {
		return ""
	}
	return filepath.ToSlash(relative)
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func samePath(a, b string) bool {
	if a == b {
		return true
	}
	// Windows and macOS compare case-insensitively; Linux would not, but
	// treating these as equal only affects the walk-up bound, never a match.
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}
