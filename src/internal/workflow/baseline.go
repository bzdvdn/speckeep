package workflow

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"speckeep/src/internal/trace"
)

// worktreeBaselinePrefix marks a Baseline recorded from working-tree contents
// instead of a commit. Agents do not commit, so a worktree snapshot is the
// honest baseline for the do-lane.
const worktreeBaselinePrefix = "worktree:"

// SnapshotCardBaseline records the current contents of every path the card
// declares in Touches: as `Baseline: worktree:<digest>` and returns the digest.
func SnapshotCardBaseline(root, cardPath string) (string, error) {
	content, err := os.ReadFile(cardPath)
	if err != nil {
		return "", fmt.Errorf("read task card: %w", err)
	}
	refs := extractTouchesRefs(string(content))
	if len(refs) == 0 {
		return "", fmt.Errorf("task card declares no Touches: refs — nothing to baseline")
	}
	digest, err := worktreeDigest(root, refs)
	if err != nil {
		return "", err
	}
	updated := replaceBaselineLine(string(content), worktreeBaselinePrefix+digest)
	if err := os.WriteFile(cardPath, []byte(updated), 0o644); err != nil {
		return "", fmt.Errorf("write task card: %w", err)
	}
	return digest, nil
}

// worktreeDigest hashes the declared paths in stable order. Missing paths are
// skipped: the next snapshot simply stops tracking them.
func worktreeDigest(root string, refs []string) (string, error) {
	paths, err := expandBaselinePaths(root, refs)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, rel := range paths {
		data, readErr := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if readErr != nil {
			if os.IsNotExist(readErr) {
				continue
			}
			return "", fmt.Errorf("read %s for baseline: %w", rel, readErr)
		}
		io.WriteString(h, rel)
		h.Write([]byte{0})
		h.Write(data)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}

func expandBaselinePaths(root string, refs []string) ([]string, error) {
	seen := map[string]bool{}
	var paths []string
	add := func(rel string) {
		rel = strings.TrimSpace(filepath.ToSlash(rel))
		if rel == "" || seen[rel] {
			return
		}
		seen[rel] = true
		paths = append(paths, rel)
	}

	for _, ref := range refs {
		ref = strings.Trim(strings.TrimSpace(ref), "`")
		if ref == "" {
			continue
		}
		if trace.HasGlob(ref) {
			matches, err := trace.GlobPaths(root, ref)
			if err != nil {
				return nil, err
			}
			for _, match := range matches {
				add(match)
			}
			continue
		}
		abs := filepath.Join(root, filepath.FromSlash(ref))
		info, err := os.Stat(abs)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			add(ref)
			continue
		}
		walkErr := filepath.WalkDir(abs, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.IsDir() {
				if d.Name() == ".git" {
					return filepath.SkipDir
				}
				return nil
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return nil
			}
			add(rel)
			return nil
		})
		if walkErr != nil {
			return nil, walkErr
		}
	}
	sort.Strings(paths)
	if len(paths) > 2000 {
		return nil, fmt.Errorf("baseline covers %d files; narrow Touches: to the real surfaces", len(paths))
	}
	return paths, nil
}

func replaceBaselineLine(content, value string) string {
	newline := "\n"
	if strings.Contains(content, "\r\n") {
		newline = "\r\n"
	}
	lines := strings.Split(content, newline)
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "Baseline:") {
			lines[i] = "Baseline: " + value
			return strings.Join(lines, newline)
		}
	}
	// No Baseline line: insert it after the title.
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		rest := append([]string{line, "Baseline: " + value}, lines[i+1:]...)
		return strings.Join(rest, newline)
	}
	return "Baseline: " + value + newline + content
}
