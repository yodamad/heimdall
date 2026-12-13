package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Smoke tests : the built binary is run as a user would, with its own home directory, so that
// neither the configuration of the developer nor the network is involved.
func TestSmoke(t *testing.T) {
	home := t.TempDir()
	binary := filepath.Join(home, "heimdall")
	if runtime.GOOS == "windows" {
		t.Skip("Heimdall is not available on Windows")
	}
	mustRun(t, "go", "build", "-o", binary, ".")

	// A repository to find, and a bare one to clone
	work := filepath.Join(home, "work")
	project := filepath.Join(work, "project")
	source := filepath.Join(home, "source", "lib")
	mustRun(t, "git", "init", "-q", source+".git")
	mustRun(t, "git", "-C", source+".git", "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false",
		"commit", "-q", "--allow-empty", "-m", "init")
	// Cloned rather than initialized : git-info skips a repository which has no remote
	mustRun(t, "git", "clone", "-q", source+".git", project)

	heimdall := func(t *testing.T, args ...string) string {
		t.Helper()
		command := exec.Command(binary, append(args, "-n", "-w", work, "-l", home, "-c", filepath.Join(home, "none.yml"))...)
		command.Env = append(os.Environ(), "HOME="+home, "XDG_CONFIG_HOME="+home, "XDG_CACHE_HOME="+home)
		out, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("heimdall %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	expect := func(t *testing.T, out, want string) {
		t.Helper()
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in:\n%s", want, out)
		}
	}

	t.Run("help lists the commands", func(t *testing.T) {
		out := heimdall(t, "--help")
		for _, name := range []string{"git-info", "git-clone", "good-morning", "credentials", "env-info", "tui"} {
			if !strings.Contains(out, name) {
				t.Errorf("command %s is missing from the help", name)
			}
		}
	})
	t.Run("unknown command is reported", func(t *testing.T) {
		expect(t, heimdall(t, "nope"), "Unknown command")
	})
	t.Run("env-info", func(t *testing.T) {
		expect(t, heimdall(t, "env-info"), runtime.GOOS)
	})
	t.Run("git-info finds a repository", func(t *testing.T) {
		expect(t, heimdall(t, "git-info"), "project")
	})
	t.Run("good-morning runs a command in each repository", func(t *testing.T) {
		heimdall(t, "good-morning", "-f", "-o", "-r", "touch morning")
		if _, err := os.Stat(filepath.Join(project, "morning")); err != nil {
			t.Error("the command was not run in the repository")
		}
	})
	t.Run("git-clone clones following the path of the URL", func(t *testing.T) {
		out := heimdall(t, "git-clone", "file://"+source)
		if _, err := os.Stat(filepath.Join(work, source, ".git")); err != nil {
			t.Errorf("repository not cloned:\n%s", out)
		}
	})
}

func mustRun(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}
