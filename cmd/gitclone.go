package cmd

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/yodamad/heimdall/commons"
	"github.com/yodamad/heimdall/creds"
	"github.com/yodamad/heimdall/gitops"
	"github.com/yodamad/heimdall/utils"
	"io"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var hostname, keepSuffix, isGroupClone bool

// apiTimeout caps a call to the API of a platform while listing the repositories of a group
const apiTimeout = 30 * time.Second

var GitClone = &cobra.Command{
	Use:     "git-clone",
	Aliases: []string{"gc"},
	Args: func(cmd *cobra.Command, args []string) error {
		if err := cobra.MinimumNArgs(1)(cmd, args); err != nil {
			return err
		}
		_, err := url.ParseRequestURI(args[0])
		if err == nil {
			return nil
		}
		return fmt.Errorf("invalid color specified: %s", args[0])
	},
	Short: "Git clone given repository to a folder based on the path of the repo",
	Run: func(cmd *cobra.Command, args []string) {
		utils.UseConfig()
		utils.PrintBanner()
		utils.OverrideLogFile()
		if commons.Verbose {
			log.SetLevel(log.DebugLevel)
		}
		if keepSuffix && !hostname {
			utils.TraceWarn(utils.ColorString("[bold]keep-suffix[reset][light_yellow] option is ignored because [bold]host[reset][light_yellow] option is not enabled"))
		}
		// UseConfig has appended the trailing slash, and leaves the work directory empty only when
		// there is nowhere to work in at all. Cloning then would write to the filesystem root,
		// because the path of a repository starts with its own slash : nothing is cloned instead.
		if commons.WorkDir == "" {
			utils.TraceWarn(utils.ColorString("[light_yellow]Nowhere to clone into : no [bold]-w[reset][light_yellow], no [bold]work_dir[reset][light_yellow] and no current directory"))
			return
		}
		if !isGroupClone && (syncForksFlag || maxSizeMB > 0 || len(excluded) > 0 || jobs > 1) {
			utils.TraceWarn(utils.ColorString("[light_yellow]sync-forks, max-size, exclude and jobs are ignored without [bold]clone-group"))
		}
		clone(args[0])
	},
}

func init() {
	GitClone.Flags().BoolVarP(&hostname, "include-hostname", "i", false, "Include hostname in path created ?")
	GitClone.Flags().BoolVarP(&keepSuffix, "keep-hostname-suffix", "k", false, "Include hostname suffix (.com, .fr,...) in path created ?")
	GitClone.Flags().BoolVarP(&isGroupClone, "clone-group", "g", false, "Clone all repositories under the given URL")
}

func clone(urlArg string) {
	if isGroupClone {
		parsedUrl, _ := url.Parse(urlArg)
		hostnameOfRepo := parsedUrl.Hostname()
		// A platform declared without a token is listed, so that the credentials command can fix it,
		// but calling the API with no token would only fail with a confusing error
		if !utils.IsComplete(hostnameOfRepo) {
			utils.TraceWarn(utils.ColorString("[light_yellow]No usable credential for [blue]" + hostnameOfRepo + "[light_yellow]. Run [blue]heimdall credentials check[light_yellow] to see why"))
			return
		}
		switch utils.GetPlatformType(hostnameOfRepo) {
		case "gitlab":
			cloneGitlabGroup(urlArg)
		case "github":
			cloneGithubGroup(urlArg)
		default:
			utils.TraceWarn("Platform type not supported yet (only gitlab & github for now)")
		}
	} else {
		cloneRepo(urlArg, 1, 1, func(host string) string { return utils.GetToken(host, nil) })
	}
}

func cloneGitlabGroup(groupUrl string) {
	parsedUrl, _ := url.Parse(groupUrl)
	hostnameOfRepo := parsedUrl.Hostname()
	groupPath := parsedUrl.Path

	utils.Trace(utils.ColorString("[light_blue] Listing projects in [yellow]GitLab[light_blue] group [cyan]"+groupPath), false)

	// The client has to be built for this host : a self hosted instance has its API on its own host,
	// and talking to gitlab.com with its token would fail in a confusing way
	gitlabClient, err := creds.GitLabClient(hostnameOfRepo, utils.GetToken(hostnameOfRepo, nil), apiTimeout)
	if err != nil {
		utils.TraceWarn("Impossible to log to " + hostnameOfRepo)
		return
	}

	projects, err := listGitlabProjects(gitlabClient, strings.TrimPrefix(groupPath, "/"))
	if err != nil {
		utils.TraceWarn(utils.ColorString("Cannot retrieve projects from group : [red]" + err.Error()))
	}

	if syncForksFlag || maxSizeMB > 0 {
		utils.TraceWarn("sync-forks and max-size are only supported on GitHub, ignored")
	}
	urls := make([]string, 0, len(projects))
	for _, project := range projects {
		if !isExcluded(excluded, project.Path, project.PathWithNamespace) {
			urls = append(urls, project.WebURL)
		}
	}
	cloneGroup(urls)
}

func cloneGithubGroup(orgUrl string) {
	parsedUrl, _ := url.Parse(orgUrl)
	hostnameOfOrg := parsedUrl.Hostname()
	orgPath := parsedUrl.Path

	utils.Trace(utils.ColorString("[light_blue] Listing projects in [yellow]GitHub[light_blue] owner [cyan]"+orgUrl), false)

	// Built for this host too, so that a GitHub Enterprise organization is listed on its own instance
	githubClient, err := creds.GitHubClient(hostnameOfOrg, utils.GetToken(hostnameOfOrg, nil), apiTimeout)
	if err != nil {
		utils.TraceWarn("Impossible to log to " + hostnameOfOrg)
		return
	}
	cleanUrl := strings.TrimSuffix(strings.TrimPrefix(orgPath, "/"), "/")
	repos, err := listGithubRepos(context.Background(), githubClient, cleanUrl)
	if err != nil {
		utils.TraceWarn(utils.ColorString("Cannot retrieve projects from group : [red]" + err.Error()))
	}
	if syncForksFlag {
		syncForks(context.Background(), githubClient, repos, excluded)
	}
	urls := selectGithubURLs(repos, excluded, maxSizeMB)
	cloneGroup(urls)
}

// cloneGroup clones the repositories of a group, --jobs at a time, saying how far along it is.
// The ones already cloned are skipped, so that the command can be run again.
func cloneGroup(urls []string) (cloned, skipped, failed int) {
	utils.Trace(utils.ColorString("[light_blue]📦 "+strconv.Itoa(len(urls))+" repositories to clone"), false)

	tokens := tokensFor(urls)
	results := make([]error, len(urls))
	forEach(len(urls), jobs, func(i int) {
		results[i] = cloneRepo(urls[i], i+1, len(urls), func(host string) string { return tokens[host] })
	})
	for _, err := range results {
		switch {
		case err == nil:
			cloned++
		case errors.Is(err, errAlreadyCloned):
			skipped++
		default:
			failed++
		}
	}

	summary := "[light_blue]🏁 " + strconv.Itoa(cloned) + " cloned"
	if skipped > 0 {
		summary += "[light_blue], " + strconv.Itoa(skipped) + " already there"
	}
	if failed > 0 {
		summary += "[light_blue], [red]" + strconv.Itoa(failed) + " failed"
	}
	utils.Trace(utils.ColorString(summary), false)
	return cloned, skipped, failed
}

// progressPrefix numbers a repository in a group clone. It is empty when there is only one, so
// that cloning a single repository prints exactly what it printed before.
func progressPrefix(index, total int) string {
	if total < 2 {
		return ""
	}
	return "[" + strconv.Itoa(index) + "/" + strconv.Itoa(total) + "] "
}

var errAlreadyCloned = errors.New("already cloned")

// targetPath is where a repository is cloned : the work directory followed by the path of its URL
func targetPath(inputUrl string) string {
	parsedUrl, _ := url.Parse(inputUrl)
	path := commons.WorkDir + parsedUrl.Path
	if hostname {
		host := parsedUrl.Hostname()
		if !keepSuffix {
			host = regexp.MustCompile(`\.[a-zA-Z]+$`).ReplaceAllString(host, "")
		}
		path = commons.WorkDir + host + parsedUrl.Path
	}
	return strings.ReplaceAll(path, "//", "/")
}

// shortcut: a .git folder is enough, so a clone killed halfway is skipped too. Check HEAD if it happens.
func isCloned(inputUrl string) bool {
	return gitops.IsGitDir(targetPath(inputUrl))
}

func cloneRepo(inputUrl string, index, total int, tokenFor func(host string) string) error {
	prefix := progressPrefix(index, total)
	if isCloned(inputUrl) {
		utils.Trace(utils.ColorString("[light_blue]⏭️  "+prefix+"[cyan]"+targetPath(inputUrl)+"[light_blue] is already a git repository, skipped"), false)
		return errAlreadyCloned
	}
	utils.Trace(utils.ColorString("[light_blue]🧬 "+prefix+"Cloning [cyan]"+inputUrl+"..."), false)

	parsedUrl, _ := url.Parse(inputUrl)
	if err := doClone(inputUrl, targetPath(inputUrl), tokenFor(parsedUrl.Hostname())); err != nil {
		// doClone has already said what went wrong
		return err
	}
	utils.Trace(utils.ColorString("[light_blue]✅ "+prefix+"[cyan]"+inputUrl+"[light_blue] cloned"), false)
	return nil
}

func doClone(inputUrl string, path string, token string) error {
	utils.Trace("Create directory "+path, true)
	err := os.MkdirAll(path, os.ModePerm)
	if err != nil {
		utils.TraceWarn(utils.ColorString("❌ Cannot create path : [red] " + err.Error()))
		return err
	}

	// The progress of git is a sideband redrawing itself with carriage returns : it is only asked
	// for when the user asked to be told everything, and goes through a writer cutting it in lines
	var progress io.Writer
	if commons.Verbose {
		lines := utils.NewLineWriter(func(line string) { utils.Trace(line, true) })
		defer lines.Close()
		progress = lines
	}

	_, err = git.PlainClone(path, false, &git.CloneOptions{
		Auth:     &http.BasicAuth{Username: commons.TokenUser, Password: token},
		URL:      inputUrl + ".git",
		Progress: progress,
	})
	if err != nil {
		utils.TraceWarn(utils.ColorString("❌ Git clone failed: [red] " + err.Error()))
		return err
	}
	return nil
}
