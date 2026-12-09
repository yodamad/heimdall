package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/go-git/go-git/v5"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/yodamad/heimdall/commons"
	"github.com/yodamad/heimdall/entity"
	"github.com/yodamad/heimdall/gitops"
	"github.com/yodamad/heimdall/utils"
	"github.com/yodamad/heimdall/utils/tui"
)

var searchDepth = commons.MaxDepth
var gitFolders []entity.GitFolder

var GitInfo = &cobra.Command{
	Use:     "git-info",
	Aliases: []string{"gi"},
	Short:   "List all directories containing a `.git` folder",
	Run: func(cmd *cobra.Command, args []string) {
		utils.UseConfig()
		utils.PrintBanner()
		utils.OverrideLogFile()
		if commons.Verbose {
			log.SetLevel(log.DebugLevel)
		}
		listGitDirs()
	},
}

func init() {
	GitInfo.Flags().IntVarP(&searchDepth, "depth", "d", commons.MaxDepth, "search depth")
	GitInfo.Flags().BoolVarP(&commons.Interactive, "interactive-mode", "i", false, "interactive mode")
}

func listGitDirs() {
	rootDir := commons.WorkDir
	interactiveMode := commons.Interactive
	answer := "n"

	for interactiveMode && !strings.EqualFold(answer, "y") {
		answer = tui.AskQuestion(utils.ColorString("🔍 Search in directory "+tui.PathColor+rootDir+"[default] [light_gray][Y/n][default] : "), "Y")
		if strings.EqualFold(answer, "n") {
			if strings.EqualFold(answer, "n") {
				answer = tui.AskQuestion(utils.ColorString("➡️ Directory to search in : "), rootDir)
			}
			rootDir = answer
		} else if answer == "" {
			answer = "y"
		} else if !strings.EqualFold(answer, "y") {
			fmt.Println(utils.ColorString("[yellow]Unknown option value : [light_gray]" + answer))
			// Reset answer
			answer = "n"
		}
	}

	if !interactiveMode {
		utils.Trace(utils.ColorString("🔍 Search in directory "+tui.PathColor+rootDir+"[default]"), false)
	}

	// Initialize the spinner
	s := spinner.New()
	s.Spinner = spinner.Points
	s.Style = tui.SpinnerStyle

	// Create the model
	m := tui.SpinnerModel{
		Spinner: s,
	}

	m.Text = utils.ColorString("Searching in " + tui.PathColor + "'" + rootDir + "'[default] ...")

	// Start the spinner
	prg := tea.NewProgram(m)

	go func() {
		if _, err := prg.Run(); err != nil {
			prg.ReleaseTerminal()
		}
	}()

	checkDir(rootDir, prg)
}

// How often the walk says where it is : one message per visited entry would flood the program
const scanTickEvery = 200

func checkDir(rootDir string, spinner *tea.Program) tea.Cmd {
	// How deep a folder is, is read from the root itself and not from how its path is written :
	// counting separators made "/work" and "/work/", the same directory, search one level apart
	root := filepath.Clean(rootDir)
	nbGitFolders := 0
	nbSkippedFolders := 0

	rootIsGit, err := checkIsGitDir(rootDir, spinner)
	if err != nil && rootIsGit {
		utils.Trace("Skip .git folder "+rootDir, false)
		nbSkippedFolders++
	}
	if !rootIsGit {
		// The walk does not know how many repositories there are before it is over, so the count
		// grows instead of being an X of N
		nbVisited := 0
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				// Reported with the other skipped folders, under '-v'. A root which cannot be read
				// at all is not one of them : it is no folder of the search, and what is printed
				// when nothing is found already asks whether the path was the right one.
				utils.Trace("Skip "+path+" : "+err.Error(), true)
				if d != nil {
					nbSkippedFolders++
				}
				return utils.SkipUnreadable(d)
			}
			// Saying where the walk is on every single entry floods the program and slows it down
			nbVisited++
			if nbVisited%scanTickEvery == 0 {
				spinner.Send(tui.UpdateMessage{Message: fmt.Sprintf("🔍 %d repositories found, scanning %s", nbGitFolders, path)})
			}
			if d.IsDir() && utils.DepthOf(root, path) > searchDepth {
				utils.Trace("Skip "+path, true)
				return fs.SkipDir
			} else if d.IsDir() {
				err = nil
				foundGit, err := checkIsGitDir(path, spinner)
				if err == nil && foundGit {
					nbGitFolders++
					spinner.Send(tui.UpdateMessage{Message: fmt.Sprintf("🔍 %d repositories found, scanning %s", nbGitFolders, path)})
					spinner.Send(tui.InfoMessage{Message: utils.ColorString("[green]✔[default] " + path)})
					return fs.SkipDir
				} else if err != nil && foundGit {
					spinner.Send(tui.PrintMessage{Path: path})
					if commons.Verbose {
						spinner.Send(tui.ErrorMessage{Error: err.Error()})
					}
					nbSkippedFolders++
					return fs.SkipDir
				}
			}
			// ... process entry
			return nil
		})
	} else {
		nbGitFolders++
	}
	spinner.Send(tui.TheEndMessage())
	spinner.ReleaseTerminal()

	utils.PrintSeparation()
	if nbGitFolders > 0 {
		utils.PrintTable(gitFolders)
		if nbSkippedFolders > 0 {
			utils.Trace(utils.ColorString("Found [green]"+strconv.Itoa(nbGitFolders)+"[default] folder(s) (Skip [yellow]"+strconv.Itoa(nbSkippedFolders)+"[default] folders because of errors, use '-v' to check in details)"), false)
		} else {
			utils.Trace(utils.ColorString("Found [green]"+strconv.Itoa(nbGitFolders)+"[default] folder(s)"), false)
		}
		if commons.Interactive {
			chooseInteractiveOption(spinner)
		}
	} else {
		if nbSkippedFolders > 0 {
			utils.Trace(utils.ColorString("😕 [red]No git folder found[default] (Skip [yellow]"+strconv.Itoa(nbSkippedFolders)+"[default] folders because of errors, use '-v' to check in details)"), false)
		} else {
			utils.Trace(utils.ColorString("😕 [red]No git folder found"), false)
		}
		utils.Trace(utils.ColorString("🤔 Is "+tui.PathColor+rootDir+"[default] the correct path ?"), false)
	}

	return tea.Quit
}

func checkIsGitDir(path string, spinner *tea.Program) (bool, error) {
	utils.Trace("Inspecting "+path, true)
	_, err := os.Stat(path + "/.git")
	if err == nil {
		utils.Trace("Found a .git folder : "+path, true)
		_, err = checkIfUpToDate(path, spinner)

		if err != nil {
			return true, err
		}

		return true, nil
	}
	return false, err
}

func checkIfUpToDate(path string, spinner *tea.Program) (git.Status, error) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return nil, err
	} else {
		connectionType, err := gitFetch(repo, spinner)
		// A credential problem is reported, but must not make the repository disappear from the
		// listing : what is known locally is still worth displaying
		var authErr *gitops.AuthError
		if errors.As(err, &authErr) {
			utils.TraceWarn(utils.ColorString("[light_yellow]" + path + " : " + authErr.Error()))
			err = nil
		}
		if err != nil && err.Error() != "already up-to-date" {
			return nil, err
		} else {
			w, err := repo.Worktree()
			s, err := w.Status()
			ref, _ := repo.Head()

			utils.Trace("Check "+path, true)
			utils.Trace("Is up-to-date ? "+s.String(), true)
			utils.Trace("Exec : git rev-list --count "+ref.Name().Short()+"..origin/"+ref.Name().Short(), true)

			out, err := exec.Command("git", "-C", path, "rev-list", "--count", ref.Name().Short()+"..origin/"+ref.Name().Short()).Output()
			gitFolders = append(gitFolders, entity.GitFolder{
				Path:                 path,
				CurrentBranch:        ref.Name().Short(),
				HasLocalChanges:      !s.IsClean(),
				DetailedLocalChanges: s.String(),
				RemoteChanges:        string(out),
				ConnectionType:       connectionType,
			})

			return s, err
		}
	}
}

func chooseInteractiveOption(spinner *tea.Program) {
	utils.PrintSeparation()

	var choices = []string{}
	if checkIfAtLeastOne(gitFolders, func(folder entity.GitFolder) bool { return folder.HasLocalChanges }) {
		choices = append(choices, "📤 Display local changes of a repository")
	}
	if checkIfAtLeastOne(gitFolders, func(folder entity.GitFolder) bool { return entity.HasRemoteChanges(folder) }) {
		choices = append(choices, "📥 Display remote commits of a repository")
	}
	if checkIfAtLeastOne(gitFolders, func(folder entity.GitFolder) bool { return entity.CanPull(folder) }) {
		choices = append(choices, utils.ColorString("🔃 Update one or several repositories ([dim]git pull[reset])"))
	}
	choices = append(choices, "✅ I'm done")

	p := tea.NewProgram(tui.InitialChoiceModel("Interactive mode options", choices))
	m, err := p.Run()
	if err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

	choice := m.(tui.ChoiceModel).Picked()
	switch choice {
	case "📤 Display local changes of a repository":
		folder := pickSingleItem(gitFolders, func(folder entity.GitFolder) bool { return folder.HasLocalChanges })
		utils.PrintSeparation()
		listLocalChanges(folder, spinner)
	case "📥 Display remote commits of a repository":
		utils.PrintSeparation()
		folder := pickSingleItem(gitFolders, func(folder entity.GitFolder) bool { return entity.HasRemoteChanges(folder) })
		listRemoteChanges(folder)
	case utils.ColorString("🔃 Update one or several repositories ([dim]git pull[reset])"):
		toUpdate := selectItems(gitFolders, func(folder entity.GitFolder) bool { return entity.CanPull(folder) })
		utils.PrintSeparation()
		if len(toUpdate) > 0 {
			utils.Trace(utils.ColorString(tui.TitleColor+"Pulling repositories :[default]\n"), false)
		}
		for _, folder := range toUpdate {
			gitPull(folder)
		}
		chooseInteractiveOption(spinner)
	case "✅ I'm done":
		os.Exit(0)
	}

	choices = []string{"🔄 Check another folder", "✅ I'm done"}
	p = tea.NewProgram(tui.InitialChoiceModel("What to do next", choices))
	m, err = p.Run()
	if err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

	choice = m.(tui.ChoiceModel).Picked()

	switch choice {
	case "🔄 Check another folder":
		chooseInteractiveOption(spinner)
	case "✅ I'm done":
		return
	}
}

func listLocalChanges(path string, spinner *tea.Program) {
	repo, _ := git.PlainOpen(path)
	_, err := gitFetch(repo, spinner)
	if err != nil {
		utils.TraceWarn("Impossible to fetch : " + err.Error())
	}
	w, _ := repo.Worktree()
	s, _ := w.Status()

	utils.Trace(utils.ColorString("🚦 [dark_gray]"+strconv.Itoa(len(s))+" files"), false)
	for filename, _ := range s {
		fileStatus := s.File(filename)
		fmt.Printf("%s - %s \n", filename, string(fileStatus.Worktree))
	}
	utils.PrintSeparation()
}

func listRemoteChanges(gitFolder string) {
	repo, _ := git.PlainOpen(gitFolder)
	ref, _ := repo.Head()
	out, _ := exec.Command("git", "-C", gitFolder, "log", "--oneline", ref.Name().Short()+"..origin/"+ref.Name().Short()).Output()

	fullOutput := string(out)

	utils.Trace(utils.ColorString("🚦 [dark_gray]"+strconv.Itoa(strings.Count(fullOutput, "\n"))+" commits"), false)
	utils.Trace(string(out), false)
}

type filterFolder func(folder entity.GitFolder) bool

func checkIfAtLeastOne(items []entity.GitFolder, fn filterFolder) bool {
	for _, item := range items {
		if fn(item) {
			return true
		}
	}
	return false
}

func pickSingleItem(items []entity.GitFolder, fn filterFolder) string {
	var choices []string
	for _, item := range items {
		if fn(item) {
			choices = append(choices, item.Path)
		}
	}
	p := tea.NewProgram(tui.InitialChoiceModel("Pick one", choices))
	m, err := p.Run()
	if err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

	choice := m.(tui.ChoiceModel).Picked()
	return choice
}

func selectItems(items []entity.GitFolder, fn filterFolder) []entity.GitFolder {
	utils.PrintSeparation()
	var q = utils.ColorString(tui.TitleColor + "Pick repositories to update:[default]")

	var filteredItems []entity.GitFolder
	for _, item := range items {
		if fn(item) {
			filteredItems = append(filteredItems, item)
		}
	}

	p := tea.NewProgram(tui.InitialMenuModel(q, filteredItems))
	m, err := p.Run()
	if err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

	var picked []entity.GitFolder
	for index, _ := range m.(tui.MenuModel).Selected {
		picked = append(picked, m.(tui.MenuModel).Selected[index])
	}
	return picked
}

func gitFetch(repo *git.Repository, spinner *tea.Program) (string, error) {
	return gitops.FetchRepo(repo, spinner)
}

func gitPull(folder entity.GitFolder) {
	if err := gitops.Pull(folder.Path); err != nil {
		utils.TraceWarn(utils.ColorString("Cannot pull [bold]" + folder.Path + "[reset] : [red]" + err.Error()))
		return
	}
	utils.Trace(utils.ColorString("✅ [bold]"+folder.Path+"[reset] pulled"), false)
}
