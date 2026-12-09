package utils

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yodamad/heimdall/utils/tui"
)

// TestSkipUnreadable pins the rule both searches follow, the one in this package and the one of the
// git-info command : the folder is left, and the search goes on. Nothing may return the error, which
// is what ends a walk.
func TestSkipUnreadable(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "folder"), 0700); err != nil {
		t.Fatalf("Failed to create the folder: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "file"), nil, 0600); err != nil {
		t.Fatalf("Failed to create the file: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("Failed to read the directory: %v", err)
	}

	// The root of the search itself, which the walk reports without an entry
	if got := SkipUnreadable(nil); got != fs.SkipDir {
		t.Errorf("Expected fs.SkipDir for the root, got %v", got)
	}
	for _, entry := range entries {
		want := error(nil)
		if entry.IsDir() {
			want = fs.SkipDir
		}
		if got := SkipUnreadable(entry); got != want {
			t.Errorf("Expected %v for '%s', got %v", want, entry.Name(), got)
		}
	}
}

// stoppedSpinner gives a program which swallows whatever the search sends it : its context is
// already cancelled, so Send returns at once instead of blocking on a program nobody runs
func stoppedSpinner() *tea.Program {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return tea.NewProgram(tui.SpinnerModel{}, tea.WithContext(ctx))
}

// TestSearchSkipsWhatItCannotRead : the search starts where the user is, which is a directory they
// do not necessarily own every folder of, so one unreadable folder must be skipped rather than cut
// the search short. The unreadable one is visited first, before the repository, on purpose.
func TestSearchSkipsWhatItCannotRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a folder whatever its mode, so there is nothing to skip")
	}
	root := t.TempDir()
	unreadable := filepath.Join(root, "a-unreadable")
	if err := os.Mkdir(unreadable, 0700); err != nil {
		t.Fatalf("Failed to create the unreadable directory: %v", err)
	}
	if err := os.Mkdir(filepath.Join(unreadable, "inside"), 0700); err != nil {
		t.Fatalf("Failed to fill the unreadable directory: %v", err)
	}
	if err := os.Chmod(unreadable, 0000); err != nil {
		t.Fatalf("Failed to make the directory unreadable: %v", err)
	}
	// Put back before the test ends : t.TempDir cleanup cannot remove what it cannot read
	defer os.Chmod(unreadable, 0700)

	repo := filepath.Join(root, "z-repo")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0700); err != nil {
		t.Fatalf("Failed to create the repository: %v", err)
	}

	found := checkDirAndSubdirs(root+"/", 3, stoppedSpinner())

	if len(found) != 1 {
		t.Fatalf("Expected to find 1 repository past the unreadable folder, got %d : %v", len(found), found)
	}
	if found[0].Path != repo {
		t.Errorf("Expected to find '%s', got '%s'", repo, found[0].Path)
	}
}

// TestSearchDepthDoesNotDependOnHowTheRootIsWritten : the work directory carries a trailing slash,
// what the user types when asked where to search does not, and the same directory has to be
// searched just as deep either way
func TestSearchDepthDoesNotDependOnHowTheRootIsWritten(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"one/.git", "two/deeper/.git", "three/deeper/deepest/.git"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatalf("Failed to create '%s': %v", dir, err)
		}
	}
	// The repository three folders down is out of reach of a search two deep, in both runs
	expected := []string{filepath.Join(root, "one"), filepath.Join(root, "two", "deeper")}

	for _, tc := range []struct {
		name string
		root string
	}{
		{"as the user types it", root},
		{"as the work directory holds it", root + "/"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			found := checkDirAndSubdirs(tc.root, 2, stoppedSpinner())

			if len(found) != len(expected) {
				t.Fatalf("Expected %v, got %v", expected, found)
			}
			for index, path := range expected {
				if found[index].Path != path {
					t.Errorf("Expected '%s', got '%s'", path, found[index].Path)
				}
			}
		})
	}
}

// TestSearchAcceptsADotAsTheWorkDir : -w . is how one run is told to look in the current directory
// when the configuration file says otherwise, and "./" is the shape it has once UseConfig has
// appended its slash. The repository is made in the current directory, which is what a relative
// work directory means, rather than by moving the test binary with os.Chdir.
func TestSearchAcceptsADotAsTheWorkDir(t *testing.T) {
	const here = "test_dot_work_dir"
	os.RemoveAll(here)
	if err := os.MkdirAll(filepath.Join(here, "repo", ".git"), 0700); err != nil {
		t.Fatalf("Failed to create the repository: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(here) })

	found := checkDirAndSubdirs("./", 2, stoppedSpinner())

	if len(found) != 1 {
		t.Fatalf("Expected to find 1 repository, got %d : %v", len(found), found)
	}
	if expected := filepath.Join(here, "repo"); found[0].Path != expected {
		t.Errorf("Expected to find '%s', got '%s'", expected, found[0].Path)
	}
}
