package cmd

import (
	"context"

	"github.com/google/go-github/v68/github"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// pageSize is the largest page both GitHub and GitLab accept
const pageSize = 100

// listGithubRepos lists every repository of an organization. On error, the repositories of the
// pages already read are returned with it.
func listGithubRepos(ctx context.Context, client *github.Client, org string) ([]*github.Repository, error) {
	options := &github.RepositoryListByOrgOptions{ListOptions: github.ListOptions{PerPage: pageSize}}
	var all []*github.Repository
	for {
		repos, response, err := client.Repositories.ListByOrg(ctx, org, options)
		if err != nil {
			return all, err
		}
		all = append(all, repos...)
		if response.NextPage == 0 {
			return all, nil
		}
		options.Page = response.NextPage
	}
}

// listGitlabProjects lists every project of a group and of its subgroups, archived ones excluded.
// On error, the projects of the pages already read are returned with it.
func listGitlabProjects(client *gitlab.Client, group string) ([]*gitlab.Project, error) {
	options := &gitlab.ListGroupProjectsOptions{
		ListOptions:      gitlab.ListOptions{PerPage: pageSize},
		Archived:         gitlab.Ptr(false),
		IncludeSubGroups: gitlab.Ptr(true),
	}
	var all []*gitlab.Project
	for {
		projects, response, err := client.Groups.ListGroupProjects(group, options)
		if err != nil {
			return all, err
		}
		all = append(all, projects...)
		if response.NextPage == 0 {
			return all, nil
		}
		options.Page = response.NextPage
	}
}
