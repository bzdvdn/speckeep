// Package scoperef parses and matches the Scope In: entries of a card.
//
// One implementation is shared by the card check and by the `task` writer, so
// a task can never be added under one rule and warned about under another.
package scoperef

import (
	"path/filepath"
	"strings"
)

// In parses the `In:` entries from a Scope section body.
//
//   - In: server/report_export/, tests/report_export/
//
// A body without an In: list returns nil; the caller then skips the
// consistency check, because a missing Scope is a readiness problem, not a
// scope one.
func In(sectionBody string) []string {
	var refs []string
	for _, line := range strings.Split(sectionBody, "\n") {
		trimmed := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "-*"))
		if len(trimmed) < 3 || !strings.EqualFold(trimmed[:3], "in:") {
			continue
		}
		for _, part := range strings.Split(trimmed[3:], ",") {
			part = strings.Trim(strings.TrimSpace(part), "`")
			if part != "" {
				refs = append(refs, strings.TrimSuffix(filepath.ToSlash(part), "/"))
			}
		}
	}
	return refs
}

// Covers reports whether a Touches: ref is inside a Scope In: entry. Matching
// is prefix-based: a scope entry covers itself and everything under it, and a
// trailing /**, /* is accepted as a directory wildcard.
func Covers(ref, entry string) bool {
	ref = normalize(ref)
	entry = normalize(entry)
	entry = strings.TrimSuffix(entry, "/**")
	entry = strings.TrimSuffix(entry, "/*")
	if entry == "" {
		return false
	}
	return ref == entry || strings.HasPrefix(ref, entry+"/")
}

// Outside returns the refs that no scope entry covers.
func Outside(refs, scope []string) []string {
	var out []string
	for _, ref := range refs {
		covered := false
		for _, entry := range scope {
			if Covers(ref, entry) {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, ref)
		}
	}
	return out
}

func normalize(value string) string {
	value = strings.Trim(strings.TrimSpace(value), "`")
	value = strings.ReplaceAll(value, "\\", "/")
	return strings.TrimSuffix(value, "/")
}
