package cmd

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/google/go-github/v68/github"
	"github.com/yodamad/heimdall/commons"
)

func TestListGithubReposFallsBackToUserAccount(t *testing.T) {
	for owner, want := range map[string]string{"me": "private", "other": "public"} {
		client := githubTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/user":
				fmt.Fprint(w, `{"login":"Me"}`)
			case "/user/repos":
				fmt.Fprint(w, `[{"name":"private"}]`)
			case "/users/other/repos":
				fmt.Fprint(w, `[{"name":"public"}]`)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})

		repos, err := listGithubRepos(context.Background(), client, owner)

		if err != nil || len(repos) != 1 || repos[0].GetName() != want {
			t.Errorf("%s: got %v, %v", owner, repos, err)
		}
	}
}

func githubRepo(name string, sizeKB int, fork bool) *github.Repository {
	return &github.Repository{
		Name:          github.Ptr(name),
		FullName:      github.Ptr("o/" + name),
		Owner:         &github.User{Login: github.Ptr("o")},
		CloneURL:      github.Ptr("https://github.com/o/" + name + ".git"),
		DefaultBranch: github.Ptr("main"),
		Size:          github.Ptr(sizeKB),
		Fork:          github.Ptr(fork),
	}
}

func TestSelectGithubURLs(t *testing.T) {
	repos := []*github.Repository{githubRepo("keep", 1024, false), githubRepo("big", 1025, false), githubRepo("byname", 1, false), githubRepo("byfull", 1, false)}

	urls := selectGithubURLs(repos, []string{"byname", "O/byfull"}, 1)

	if !slices.Equal(urls, []string{"https://github.com/o/keep"}) {
		t.Fatalf("got %v", urls)
	}
}

func TestSyncForksOnlyTouchesForksNotExcluded(t *testing.T) {
	var synced []string
	client := githubTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		synced = append(synced, r.Method+" "+r.URL.Path)
		fmt.Fprint(w, `{}`)
	})

	syncForks(context.Background(), client, []*github.Repository{githubRepo("fork", 1, true), githubRepo("own", 1, false), githubRepo("left", 1, true)}, []string{"left"})

	if !slices.Equal(synced, []string{"POST /repos/o/fork/merge-upstream"}) {
		t.Fatalf("got %v", synced)
	}
}

func TestCloneGroupSkipsExistingRepositories(t *testing.T) {
	oldDir, oldJobs := commons.WorkDir, jobs
	t.Cleanup(func() { commons.WorkDir, jobs = oldDir, oldJobs })
	commons.WorkDir, jobs = t.TempDir()+"/", 4
	urls := []string{}
	for i := range 8 {
		name := fmt.Sprintf("o/r%d", i)
		if err := os.MkdirAll(commons.WorkDir+name+"/.git", 0o755); err != nil {
			t.Fatal(err)
		}
		urls = append(urls, "https://example.invalid/"+name)
	}

	cloned, skipped, failed := cloneGroup(urls)

	if cloned != 0 || skipped != 8 || failed != 0 {
		t.Fatalf("got %d cloned, %d skipped, %d failed", cloned, skipped, failed)
	}
}

// Real clones from local repositories, so that the concurrent path runs under -race
func TestCloneGroupClonesInParallelThenSkips(t *testing.T) {
	oldDir, oldJobs := commons.WorkDir, jobs
	t.Cleanup(func() { commons.WorkDir, jobs = oldDir, oldJobs })
	commons.WorkDir, jobs = t.TempDir()+"/", 4
	source := t.TempDir()
	urls := []string{}
	for i := range 8 {
		path := fmt.Sprintf("%s/r%d", source, i)
		for _, args := range [][]string{
			{"init", "-q", path + ".git"},
			{"-C", path + ".git", "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "init"},
		} {
			if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %s", args, out)
			}
		}
		urls = append(urls, "file://"+path)
	}

	if cloned, skipped, failed := cloneGroup(urls); cloned != 8 || skipped != 0 || failed != 0 {
		t.Fatalf("first run: %d cloned, %d skipped, %d failed", cloned, skipped, failed)
	}
	if cloned, skipped, failed := cloneGroup(urls); cloned != 0 || skipped != 8 || failed != 0 {
		t.Fatalf("second run: %d cloned, %d skipped, %d failed", cloned, skipped, failed)
	}
}

// GitHub refuses a token sent with an empty user name, and answers that the repository is not found
func TestDoCloneSendsAUserNameWithTheToken(t *testing.T) {
	var user, password string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, _ = r.BasicAuth()
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_ = doClone(server.URL+"/o/r", t.TempDir()+"/r", "secret")

	if user == "" || password != "secret" {
		t.Fatalf("got user %q and a password of %d characters", user, len(password))
	}
}
