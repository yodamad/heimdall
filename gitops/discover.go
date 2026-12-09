package gitops

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/yodamad/heimdall/utils"
)

func IsGitDir(path string) bool {
	_, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil
}

// Discover lists the git folders found under root, down to depth levels.
// If root is itself a git folder, it is the only one returned.
func Discover(root string, depth int) []string {
	root = filepath.Clean(root)
	if IsGitDir(root) {
		return []string{root}
	}
	found := make([]string, 0)
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return utils.SkipUnreadable(d)
		}
		if !d.IsDir() || path == root {
			return nil
		}
		if utils.DepthOf(root, path) > depth {
			return fs.SkipDir
		}
		if IsGitDir(path) {
			found = append(found, path)
			return fs.SkipDir
		}
		return nil
	})
	return found
}
