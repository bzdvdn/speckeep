package doctor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"speckeep/src/internal/archivepath"
	"speckeep/src/internal/config"
)

// archiveFindings checks that every archived snapshot still has a human
// summary with a goal. Older archives are left untouched; the warning points
// at the ones worth regenerating.
func archiveFindings(cfg config.Config, root string) []Finding {
	archiveDir, err := cfg.ArchiveDir(root)
	if err != nil {
		return nil
	}
	snapshots, err := archivepath.ListSnapshots(archiveDir)
	if err != nil {
		return nil
	}
	var findings []Finding
	for _, snapshot := range snapshots {
		path := filepath.Join(snapshot.Dir, "summary.md")
		content, err := os.ReadFile(path)
		if err != nil {
			findings = append(findings, Finding{
				Level:   "warning",
				Message: fmt.Sprintf("archive %s/%s has no summary.md — regenerate the snapshot summary", snapshot.Date, snapshot.Slug),
			})
			continue
		}
		goal := summaryGoal(string(content))
		if goal == "" {
			findings = append(findings, Finding{
				Level:   "warning",
				Message: fmt.Sprintf("archive %s/%s has no goal in summary.md — fill goal: so the close is readable", snapshot.Date, snapshot.Slug),
			})
		}
	}
	return findings
}

func summaryGoal(text string) string {
	inFront := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "---" {
			inFront = !inFront
			continue
		}
		if inFront && strings.HasPrefix(trimmed, "goal:") {
			value := strings.TrimSpace(strings.TrimPrefix(trimmed, "goal:"))
			value = strings.Trim(value, `"'`)
			return value
		}
	}
	return ""
}
