package commons

import (
	"fmt"
	"github.com/mitchellh/colorstring"
	"github.com/yodamad/heimdall/build"
	"os"
	"runtime"
)

var DefaultConfFolderFunc = func() string {
	home, _ := os.UserConfigDir()
	if runtime.GOOS == "darwin" {
		home = os.Getenv("HOME")
		return home + "/.heimdall/"
	} else {
		return home + "/heimdall/"
	}
}

// DefaultConfFolder DefaultFolder /* Default folder for git-info search */
var DefaultConfFolder = DefaultConfFolderFunc()

// DefaultConfigFile /* Default config file name */
var DefaultConfigFile = "heimdall.yml"

// DefaultWorkDirFunc gives the directory Heimdall works in when it is told no other one : the
// current directory, because that is where the user is working. The home directory is the fallback
// when the current one cannot be read, as this value is walked and built upon.
//
// It is read when -w is absent and the configuration file has no work_dir : see SetWorkDir.
var DefaultWorkDirFunc = func() string { return workDirFrom(os.Getwd) }

// workDirFrom is DefaultWorkDirFunc with the reading of the current directory handed to it : a test
// cannot leave the process without one, so the fallback is reachable no other way
func workDirFrom(getwd func() (string, error)) string {
	if cwd, err := getwd(); err == nil && cwd != "" {
		return cwd
	}
	home, _ := os.UserHomeDir()
	return home
}

var DefaultLogFolder = DefaultLogDirFunc()
var DefaultLogDirFunc = func() string {
	home, _ := os.UserCacheDir()
	if runtime.GOOS == "darwin" {
		home = DefaultConfFolder
		return home
	} else {
		return home + "/heimdall/"
	}
}

// DefaultWorkDir /* Default work folder : the directory Heimdall was started from, without a
// trailing slash, which UseConfig appends */
var DefaultWorkDir = DefaultWorkDirFunc()

// MaxDepth /* Depth of search */
const MaxDepth = 3

// PublickeyPath /* Path for public key for ssh authentication */
var PublickeyPath = os.Getenv("HOME") + "/.ssh/id_rsa"

// SshkeyPassword /* Default password for ssh authentication key opening */
const SshkeyPassword = ""

// RemoteName /* Name of the remote URL */
const RemoteName = "origin"

// WorkDir /* Which directory to start from */
var WorkDir string

// LogDir /* Which directory to log in */
var LogDir string

// Verbose /* Verbose log */
var Verbose bool

// Interactive /* Interactive mode */
var Interactive bool

// TUIMode /* TUI is running, nothing must be printed on stdout */
var TUIMode bool

// NoColor /* No color output */
var NoColor bool

// The themes the TUI can be drawn in. ThemeAuto reads the background of the terminal, the two
// others say it, for the terminals which do not answer and for a taste the terminal cannot know.
const (
	ThemeAuto  = "auto"
	ThemeLight = "light"
	ThemeDark  = "dark"
)

// Theme /* Which theme the TUI starts in : auto, light or dark */
var Theme = ThemeAuto

// InputConfigFile /* The config file to use */
var InputConfigFile = DefaultConfFolder + DefaultConfigFile

// EnvVariable /* Prefix for env. variable in config file */
const EnvVariable = "env."

// KeyringPrefix /* Prefix for an entry of the keyring of the operating system in config file */
const KeyringPrefix = "keyring."

var HelpMessageTemplate = colorstring.Color(`[light_blue]            _               _       _ _
  /\  /\___(_)_ __ ___   __| | __ _| | |
 / /_/ / _ \ | '_ `+"`"+` _ \ / _`+"`"+` |/ _`+"`"+` | | |
/ __  /  __/ | | | | | | (_| | (_| | | |
\/ /_/ \___|_|_| |_| |_|\__,_|\__,_|_|_|

[default]`) + fmt.Sprintf(colorstring.Color("Version [bold][light_gray]%s[reset]\n"), build.BuildInfos.GitVersion) + colorstring.Color(`
[bold]Usage[reset]:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

[bold]Aliases[reset]:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

[bold]Examples[reset]:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

[bold]Available Commands[reset]:{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

Additional Commands:{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

[bold]Flags[reset]:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

[bold]Global Flags[reset]:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}`) + fmt.Sprintf("\n")

// TokenUser is the user name sent along a token : any one does, but GitHub refuses an empty one
const TokenUser = "oauth2"
