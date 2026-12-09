package utils

import (
	"strings"
	"testing"

	"github.com/yodamad/heimdall/commons"
)

// TestVisualDisplayRepoDimsTheWorkDirOnce : the work directory is the prefix of the path, and it is
// now whichever directory Heimdall was started from, so it can be "/" : dimming every occurrence
// then paints the separators of the whole path instead of its first folders.
func TestVisualDisplayRepoDimsTheWorkDirOnce(t *testing.T) {
	originalWorkDir := commons.WorkDir
	originalNoColor := commons.NoColor
	defer func() {
		commons.WorkDir = originalWorkDir
		commons.NoColor = originalNoColor
	}()
	commons.NoColor = false

	for _, tc := range []struct {
		name    string
		workDir string
		repo    string
	}{
		{"a folder", "/home/someone/work/", "/home/someone/work/group/repo"},
		{"the filesystem root", "/", "/opt/group/repo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			commons.WorkDir = tc.workDir

			displayed := VisualDisplayRepo(tc.repo)

			// Whatever it is painted with, the path has to read as itself once the colors are out
			if plain := CleanForLog(displayed); plain != tc.repo {
				t.Errorf("Expected the path to stay '%s', got '%s'", tc.repo, plain)
			}
			if count := strings.Count(displayed, "[dark_gray]"); count != 0 {
				t.Errorf("Expected the colors to be expanded, got %d unexpanded ones", count)
			}
			// Once, so the work directory is dimmed where it is the prefix and nowhere else
			if count := strings.Count(displayed, "\x1b[90m"); count != 1 {
				t.Errorf("Expected the work directory to be dimmed once, got %d times : %q", count, displayed)
			}
		})
	}
}
