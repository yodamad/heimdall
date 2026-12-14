package cmd

import (
	"context"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/google/go-github/v68/github"
	"github.com/yodamad/heimdall/utils"
)

var syncForksFlag bool
var maxSizeMB, jobs int
var excluded []string

func init() {
	GitClone.Flags().BoolVar(&syncForksFlag, "sync-forks", false, "With -g on GitHub, sync forks with their upstream (modifies them on GitHub)")
	GitClone.Flags().IntVar(&maxSizeMB, "max-size", 0, "With -g on GitHub, don't clone repositories bigger than this, in MB (0 : no limit)")
	GitClone.Flags().StringSliceVar(&excluded, "exclude", nil, "With -g, repositories to leave out, as name or owner/name")
	GitClone.Flags().IntVar(&jobs, "jobs", 1, "With -g, number of repositories cloned at once")
}

// isExcluded tells whether a repository is named by --exclude, by its name or its full path
func isExcluded(exclude []string, name, fullName string) bool {
	return slices.ContainsFunc(exclude, func(entry string) bool {
		return strings.EqualFold(entry, name) || strings.EqualFold(entry, fullName)
	})
}

// selectGithubURLs gives the URLs to clone, leaving out the excluded and the too big repositories
func selectGithubURLs(repos []*github.Repository, exclude []string, maxMB int) []string {
	urls := make([]string, 0, len(repos))
	for _, repo := range repos {
		if isExcluded(exclude, repo.GetName(), repo.GetFullName()) {
			continue
		}
		// The size given by GitHub is in KB
		if maxMB > 0 && repo.GetSize() > maxMB*1024 {
			utils.Trace(utils.ColorString("[light_yellow]⏭️  "+repo.GetFullName()+" not cloned : "+strconv.Itoa(repo.GetSize()/1024)+" MB"), false)
			continue
		}
		urls = append(urls, strings.TrimSuffix(repo.GetCloneURL(), ".git"))
	}
	return urls
}

// syncForks brings the default branch of each fork up to date with its upstream, on GitHub
func syncForks(ctx context.Context, client *github.Client, repos []*github.Repository, exclude []string) {
	for _, repo := range repos {
		if !repo.GetFork() || isExcluded(exclude, repo.GetName(), repo.GetFullName()) {
			continue
		}
		_, _, err := client.Repositories.MergeUpstream(ctx, repo.GetOwner().GetLogin(), repo.GetName(),
			&github.RepoMergeUpstreamRequest{Branch: repo.DefaultBranch})
		if err != nil {
			utils.TraceWarn(utils.ColorString("Cannot sync fork " + repo.GetFullName() + " : [red]" + err.Error()))
			continue
		}
		utils.Trace(utils.ColorString("[light_blue]🔄 Synced fork [cyan]"+repo.GetFullName()), false)
	}
}

// tokensFor resolves the token of each host once, before any clone starts : resolving may prompt,
// and several clones prompting at once would fight over the terminal
func tokensFor(urls []string) map[string]string {
	tokens := map[string]string{}
	for _, projectUrl := range urls {
		if parsed, err := url.Parse(projectUrl); err == nil {
			if _, done := tokens[parsed.Hostname()]; !done && !isCloned(projectUrl) {
				tokens[parsed.Hostname()] = utils.GetToken(parsed.Hostname(), nil)
			}
		}
	}
	return tokens
}

// forEach calls do on every index below count, with at most limit calls running at once. With a
// limit of 1 the calls are made in order.
func forEach(count, limit int, do func(int)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, max(limit, 1))
	for i := range count {
		slots <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			do(i)
		}()
	}
	wg.Wait()
}
