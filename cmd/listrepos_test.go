package cmd

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/google/go-github/v68/github"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func githubTestClient(t *testing.T, handler http.HandlerFunc) *github.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := github.NewClient(nil)
	client.BaseURL, _ = url.Parse(server.URL + "/")
	return client
}

func TestListGithubReposReadsEveryPage(t *testing.T) {
	client := githubTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprint(w, `[{"name":"b"}]`)
			return
		}
		w.Header().Set("Link", `<http://x/orgs/o/repos?page=2>; rel="next"`)
		fmt.Fprint(w, `[{"name":"a"}]`)
	})

	repos, err := listGithubRepos(context.Background(), client, "o")

	if err != nil || len(repos) != 2 || repos[1].GetName() != "b" {
		t.Fatalf("got %v, %v", repos, err)
	}
}

func TestListGitlabProjectsReadsEveryPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprint(w, `[{"id":2}]`)
			return
		}
		w.Header().Set("X-Next-Page", "2")
		fmt.Fprint(w, `[{"id":1}]`)
	}))
	defer server.Close()
	client, err := gitlab.NewClient("", gitlab.WithBaseURL(server.URL), gitlab.WithoutRetries())
	if err != nil {
		t.Fatal(err)
	}

	projects, err := listGitlabProjects(client, "g")

	if err != nil || len(projects) != 2 || projects[1].ID != 2 {
		t.Fatalf("got %v, %v", projects, err)
	}
}
