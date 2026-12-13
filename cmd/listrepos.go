package cmd

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/go-github/v68/github"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// pageSize is the largest page both GitHub and GitLab accept
const pageSize = 100

// allPages reads every page of a listing. On error, the items of the pages already read are
// returned with it.
func allPages[T any](fetch func(page int) ([]T, int, error)) ([]T, error) {
	var all []T
	for page := 1; page != 0; {
		items, next, err := fetch(page)
		if err != nil {
			return all, err
		}
		all = append(all, items...)
		page = next
	}
	return all, nil
}

func githubPage(repos []*github.Repository, response *github.Response, err error) ([]*github.Repository, int, error) {
	if err != nil {
		return nil, 0, err
	}
	return repos, response.NextPage, nil
}

// listGithubRepos lists every repository of an organization, or of a user account when there is no
// organization of that name.
func listGithubRepos(ctx context.Context, client *github.Client, owner string) ([]*github.Repository, error) {
	notFound := false
	repos, err := allPages(func(page int) ([]*github.Repository, int, error) {
		repos, response, err := client.Repositories.ListByOrg(ctx, owner, &github.RepositoryListByOrgOptions{
			ListOptions: github.ListOptions{Page: page, PerPage: pageSize},
		})
		notFound = response != nil && response.StatusCode == http.StatusNotFound
		return githubPage(repos, response, err)
	})
	if !notFound || len(repos) > 0 {
		return repos, err
	}
	return listGithubUserRepos(ctx, client, owner)
}

// listGithubUserRepos lists the repositories a user owns, private ones included when the user is
// the owner of the token.
func listGithubUserRepos(ctx context.Context, client *github.Client, user string) ([]*github.Repository, error) {
	// An error is returned rather than falling back on the public listing, which would silently
	// leave the private repositories out
	me, _, err := client.Users.Get(ctx, "")
	if err != nil {
		return nil, err
	}
	return allPages(func(page int) ([]*github.Repository, int, error) {
		options := github.ListOptions{Page: page, PerPage: pageSize}
		if strings.EqualFold(me.GetLogin(), user) {
			return githubPage(client.Repositories.ListByAuthenticatedUser(ctx, &github.RepositoryListByAuthenticatedUserOptions{
				Affiliation: "owner", ListOptions: options,
			}))
		}
		return githubPage(client.Repositories.ListByUser(ctx, user, &github.RepositoryListByUserOptions{
			Type: "owner", ListOptions: options,
		}))
	})
}

// listGitlabProjects lists every project of a group and of its subgroups, archived ones excluded.
func listGitlabProjects(client *gitlab.Client, group string) ([]*gitlab.Project, error) {
	return allPages(func(page int) ([]*gitlab.Project, int, error) {
		projects, response, err := client.Groups.ListGroupProjects(group, &gitlab.ListGroupProjectsOptions{
			ListOptions:      gitlab.ListOptions{Page: page, PerPage: pageSize},
			Archived:         gitlab.Ptr(false),
			IncludeSubGroups: gitlab.Ptr(true),
		})
		if err != nil {
			return nil, 0, err
		}
		return projects, response.NextPage, nil
	})
}
