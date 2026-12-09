package gitops

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/spf13/viper"
	"github.com/yodamad/heimdall/commons"
	"github.com/yodamad/heimdall/entity"
	"github.com/yodamad/heimdall/utils"
)

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@test.io", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed : %v\n%s", args, err, out)
	}
}

func commit(t *testing.T, dir string, file string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(file), 0644); err != nil {
		t.Fatal(err)
	}
	run(t, dir, "add", file)
	run(t, dir, "commit", "-m", "add "+file)
}

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"a/.git", "b/c/.git", "a/nested/.git", "w/x/y/z/.git"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}

	found := Discover(root+"/", 3)
	expected := []string{filepath.Join(root, "a"), filepath.Join(root, "b", "c")}
	if len(found) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, found)
	}
	for i := range expected {
		if found[i] != expected[i] {
			t.Errorf("expected %s, got %s", expected[i], found[i])
		}
	}

	if found = Discover(root, 4); len(found) != 3 {
		t.Errorf("expected 3 folders with depth 4, got %v", found)
	}
	if found = Discover(filepath.Join(root, "a"), 3); len(found) != 1 || found[0] != filepath.Join(root, "a") {
		t.Errorf("expected root itself, got %v", found)
	}
}

func TestStatusFetchPull(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	commons.TUIMode = true
	root := t.TempDir()
	remote := filepath.Join(root, "remote.git")
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")

	run(t, root, "init", "--bare", remote)
	run(t, root, "clone", remote, first)
	run(t, first, "checkout", "-b", "main")
	commit(t, first, "one.txt")
	run(t, first, "push", "origin", "main")
	run(t, root, "clone", "-b", "main", remote, second)
	commit(t, first, "two.txt")
	run(t, first, "push", "origin", "main")

	gf := LocalStatus(second)
	if gf.Err != "" {
		t.Fatalf("unexpected error : %s", gf.Err)
	}
	if gf.CurrentBranch != "main" || gf.HasLocalChanges || entity.HasRemoteChanges(gf) || gf.RemoteURL != remote || !gf.FetchedAt.IsZero() {
		t.Errorf("unexpected status before fetch : %+v", gf)
	}

	if err := Fetch(second); err != nil {
		t.Fatalf("fetch failed : %v", err)
	}
	if err := Fetch(second); err != nil {
		t.Fatalf("second fetch failed : %v", err)
	}
	gf = LocalStatus(second)
	if gf.RemoteChanges != "1" || !entity.CanPull(gf) || gf.FetchedAt.IsZero() {
		t.Errorf("expected 1 remote change after fetch : %+v", gf)
	}
	if commits := IncomingCommits(second, "main"); len(commits) != 1 {
		t.Errorf("expected 1 incoming commit, got %v", commits)
	}

	if err := os.WriteFile(filepath.Join(second, "local.txt"), []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	gf = LocalStatus(second)
	if !gf.HasLocalChanges || len(gf.ChangedFiles) != 1 || entity.CanPull(gf) {
		t.Errorf("expected 1 local change : %+v", gf)
	}
	os.Remove(filepath.Join(second, "local.txt"))

	if err := Pull(second); err != nil {
		t.Fatalf("pull failed : %v", err)
	}
	gf = LocalStatus(second)
	if entity.HasRemoteChanges(gf) || gf.HasLocalChanges {
		t.Errorf("expected clean status after pull : %+v", gf)
	}
	if _, err := os.Stat(filepath.Join(second, "two.txt")); err != nil {
		t.Errorf("two.txt should have been pulled : %v", err)
	}

	// Branches, the current one first
	run(t, second, "checkout", "-b", "spike")
	commit(t, second, "three.txt")
	run(t, second, "checkout", "main")
	branches := Branches(second)
	if len(branches) != 2 || branches[0].Name != "main" || !branches[0].Current || branches[0].Upstream != "origin/main" ||
		branches[1].Name != "spike" || branches[1].Current || branches[1].Upstream != "" {
		t.Errorf("expected main then spike : %+v", branches)
	}
	if commits := RecentCommits(second, 1); len(commits) != 1 || !strings.HasSuffix(commits[0], "add two.txt") {
		t.Errorf("expected the last commit of main, got %v", commits)
	}

	// Switch tells why git refuses
	if err := os.WriteFile(filepath.Join(second, "three.txt"), []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Switch(second, "spike"); err == nil || !strings.Contains(err.Error(), "three.txt") {
		t.Errorf("switch should be refused because of three.txt : %v", err)
	}
	run(t, second, "stash", "-u")
	if nb := Stashes(second); nb != 1 {
		t.Errorf("expected 1 stash, got %d", nb)
	}
	if err := Switch(second, "spike"); err != nil {
		t.Fatalf("switch failed : %v", err)
	}
	if gf = LocalStatus(second); gf.CurrentBranch != "spike" {
		t.Errorf("expected to be on spike : %+v", gf)
	}
}

// An https remote may hold a user too. Taking it for an ssh one sent the user looking for a key
// instead of a token, and reported a missing ssh key for a repository cloned over https.
func TestConnectionTypeAndHostOfLookAtTheSchemeFirst(t *testing.T) {
	cases := []struct {
		remote     string
		connection string
		host       string
	}{
		{"https://github.com/yodamad/heimdall.git", "HTTPS", "github.com"},
		{"https://yodamad@github.com/yodamad/heimdall.git", "HTTPS", "github.com"},
		{"http://user@gitlab.corp.example/group/repo.git", "HTTP", "gitlab.corp.example"},
		{"https://www.github.com/yodamad/heimdall.git", "HTTPS", "github.com"},
		{"git@github.com:yodamad/heimdall.git", "SSH", "github.com"},
		{"ssh://git@gitlab.corp.example:2222/group/repo.git", "SSH", "gitlab.corp.example"},
		{"/a/local/path", "", ""},
	}
	for _, c := range cases {
		if got := ConnectionType(c.remote); got != c.connection {
			t.Errorf("ConnectionType(%q) = %q, expected %q", c.remote, got, c.connection)
		}
		if got := HostOf(c.remote); got != c.host {
			t.Errorf("HostOf(%q) = %q, expected %q", c.remote, got, c.host)
		}
	}
}

// A search now starts where the user is, so it reaches repositories they did not clone themselves,
// and it fetches every one of them. The token of a platform is theirs : it goes to the host the
// remote names, and not to a host whose name merely contains it.
func TestAuthForSendsTheTokenOnlyToTheHostItIsConfiguredFor(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required")
	}
	defer viper.Reset()
	viper.Reset()
	// Read as a file would be : viper splits a key on its dots, so a host cannot be set as a map
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(strings.NewReader("platforms:\n  example.com:\n    type: github\n    token: a-token\n")); err != nil {
		t.Fatalf("Failed to read the configuration: %v", err)
	}
	utils.BuildPlatforms()

	for _, c := range []struct {
		name          string
		origin        string
		authenticated bool
	}{
		{"the configured host", "https://example.com/group/repo.git", true},
		{"a host which only reads like it", "https://www.example.com/group/repo.git", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			run(t, dir, "init")
			run(t, dir, "remote", "add", commons.RemoteName, c.origin)
			repo, err := git.PlainOpen(dir)
			if err != nil {
				t.Fatalf("Failed to open the repository: %v", err)
			}

			_, auth, err := authFor(repo, nil)

			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if c.authenticated != (auth != nil) {
				t.Fatalf("Expected authenticated=%v for '%s', got %v", c.authenticated, c.origin, auth)
			}
			if auth == nil {
				return
			}
			basic, isBasic := auth.(*http.BasicAuth)
			if !isBasic || basic.Password != "a-token" {
				t.Errorf("Expected the configured token, got %v", auth)
			}
		})
	}
}
