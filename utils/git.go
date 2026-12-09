package utils

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/yodamad/heimdall/commons"
	"github.com/yodamad/heimdall/entity"
	"github.com/yodamad/heimdall/utils/tui"
)

func GetRootDir() string {
	rootDir := commons.WorkDir
	interactiveMode := commons.Interactive
	answer := "n"

	for interactiveMode && !strings.EqualFold(answer, "y") {
		answer = tui.AskQuestion(ColorString("🔍 Search in directory "+tui.PathColor+rootDir+"[default] [light_gray][Y/n][default] : "), "Y")
		if strings.EqualFold(answer, "n") {
			if strings.EqualFold(answer, "n") {
				answer = tui.AskQuestion(ColorString("➡️ Directory to search in : "), rootDir)
			}
			rootDir = answer
		} else if answer == "" {
			answer = "y"
		} else if !strings.EqualFold(answer, "y") {
			fmt.Println(ColorString("[yellow]Unknown option value : [light_gray]" + answer))
			// Reset answer
			answer = "n"
		}
	}

	if !interactiveMode {
		Trace(ColorString("🔍 Search in directory "+tui.PathColor+rootDir+"[default]"), false)
	}
	return rootDir
}

func ListGitDirectories(searchDepth int) []entity.GitFolder {

	rootDir := GetRootDir()

	// Initialize the spinner
	s := spinner.New()
	s.Spinner = spinner.Points
	s.Style = tui.SpinnerStyle

	// Create the model
	m := tui.SpinnerModel{
		Spinner: s,
	}

	m.Text = ColorString("Searching in " + tui.PathColor + "'" + rootDir + "'[default] ...")

	// Start the spinner
	prg := tea.NewProgram(m)

	go func() {
		if _, err := prg.Run(); err != nil {
			err := prg.ReleaseTerminal()
			if err != nil {
				return
			}
		}
	}()

	return checkDirAndSubdirs(rootDir, searchDepth, prg)
}

// How often the walk says where it is : one message per visited entry would flood the program
const scanTickEvery = 200

// DepthOf tells how far a folder is from the root of the search, the folders of the root being at
// depth 1. It reads the two paths rather than counting their separators, so that the depth of a
// folder is the same whichever way the root was written : with a trailing slash, as the work
// directory has it, relative, or as the user typed it when asked where to search.
func DepthOf(root string, path string) int {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return 0
	}
	if rel == "." {
		return 0
	}
	return strings.Count(rel, string(os.PathSeparator)) + 1
}

// SkipUnreadable tells a search what to do with an entry it cannot read : leave that folder and
// keep going. A search starts where the user is, and they do not own every folder there, so one
// unreadable folder must not cut the whole search short. A nil entry is the root itself.
func SkipUnreadable(d fs.DirEntry) error {
	if d == nil || d.IsDir() {
		return fs.SkipDir
	}
	return nil
}

func checkDirAndSubdirs(rootDir string, searchDepth int, spinner *tea.Program) []entity.GitFolder {
	// How deep a folder is, is read from the root itself and not from how its path is written :
	// counting separators made "/work" and "/work/", the same directory, search one level apart
	root := filepath.Clean(rootDir)
	gitFoldersFound := make([]entity.GitFolder, 0)

	_, err := isGitDir(rootDir)
	if err != nil {
		// The walk does not know how many repositories there are before it is over, so the count
		// grows instead of being an X of N
		nbVisited := 0
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				Trace("Skip "+path+" : "+err.Error(), true)
				return SkipUnreadable(d)
			}
			// Saying where the walk is on every single entry floods the program and slows it down
			nbVisited++
			if nbVisited%scanTickEvery == 0 {
				spinner.Send(tui.UpdateMessage{Message: fmt.Sprintf("🔍 %d repositories found, scanning %s", len(gitFoldersFound), path)})
			}
			if d.IsDir() && DepthOf(root, path) > searchDepth {
				Trace("Skip "+path, true)
				return fs.SkipDir
			} else if d.IsDir() {
				err = nil
				gitFolder, err := isGitDir(path)
				if err == nil && gitFolder.Path != "" {
					gitFoldersFound = append(gitFoldersFound, gitFolder)
					spinner.Send(tui.UpdateMessage{Message: fmt.Sprintf("🔍 %d repositories found, scanning %s", len(gitFoldersFound), path)})
					spinner.Send(tui.InfoMessage{Message: ColorString("[green]✔[default] " + path)})
					return fs.SkipDir
				}
			}
			// ... process entry
			return nil
		})

		spinner.Send(tui.TheEndMessage())
		spinner.ReleaseTerminal()
	} else {
		gitFoldersFound = append(gitFoldersFound, entity.GitFolder{Path: rootDir})
	}
	return gitFoldersFound
}

func isGitDir(path string) (entity.GitFolder, error) {
	Trace("Inspecting "+path, true)
	_, err := os.Stat(path + "/.git")
	if err == nil {
		Trace("Found a .git folder : "+path, true)
		return entity.GitFolder{Path: path}, nil
	}
	return entity.GitFolder{}, err
}
