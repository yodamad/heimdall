package main

import (
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/yodamad/heimdall/cmd"
	"github.com/yodamad/heimdall/commons"
	"github.com/yodamad/heimdall/utils"
)

var rootCmd = &cobra.Command{
	Use:   "heimdall",
	Short: utils.ColorString("[yellow]Heimdall[default] helps you with your git folders"),
	Long: utils.ColorString(`
[yellow]Heimdall[default] is a CLI tool to help you with your git folders.
You can check, update, ... everything easily
          `),
	Args:    cobra.ArbitraryArgs,
	Example: utils.ColorString("[light_blue]heimdall -h"),
	RunE: func(c *cobra.Command, args []string) error {
		if len(args) == 0 && cmd.IsTerminal() {
			cmd.RunTui()
			return nil
		}
		c.Help()
		if len(args) == 0 {
			return nil
		}
		utils.Trace("", false)
		utils.Trace(utils.ColorString("🚨 [light_red]Unknown command: [bold][yellow]"+args[0]), false)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(cmd.GitInfo)
	rootCmd.AddCommand(cmd.GitClone)
	rootCmd.AddCommand(cmd.EnvInfo)
	rootCmd.AddCommand(cmd.GoodMorning)
	rootCmd.AddCommand(cmd.Credentials)
	rootCmd.AddCommand(cmd.Tui)
	rootCmd.PersistentFlags().BoolVarP(&commons.Verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().StringVarP(&commons.LogDir, "log-dir", "l", commons.DefaultLogFolder, "log directory")
	// Left empty on purpose : that is how UseConfig tells -w was not given, and -w then wins
	rootCmd.PersistentFlags().StringVarP(&commons.WorkDir, "work-dir", "w", "", "work directory (default: work_dir from the config file, else the directory you are in)")
	rootCmd.PersistentFlags().StringVarP(&commons.InputConfigFile, "config-file", "c", commons.InputConfigFile, "config file")
	rootCmd.PersistentFlags().BoolVarP(&commons.NoColor, "no-color", "n", false, "no color output")

	// Create directory for configuration. It holds the config file, which may reference credentials,
	// so it is readable by its owner only.
	_, err := os.Stat(commons.DefaultConfFolder)
	if os.IsNotExist(err) {
		if err := os.Mkdir(commons.DefaultConfFolder, 0700); err != nil {
			fmt.Println("Cannot create dir " + commons.DefaultConfFolder + " : " + err.Error())
			commons.DefaultConfFolder = os.TempDir()
		}
	}

	// Create cache directory for logs
	_, err = os.Stat(commons.DefaultLogFolder)
	if os.IsNotExist(err) {
		if err := os.Mkdir(commons.DefaultLogFolder, 0700); err != nil {
			fmt.Println("Cannot create dir " + commons.DefaultLogFolder + " : " + err.Error())
			commons.DefaultLogFolder = os.TempDir()
		}
	}

	log.SetFormatter(&log.TextFormatter{
		DisableLevelTruncation: true,
	})
	// Output to stdout instead of the default stderr
	// Can be any io.Writer, see below for File example
	f, _ := os.OpenFile(commons.DefaultLogFolder+"/heimdall.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	log.SetOutput(f)

	// Only log the warning severity or above.
	log.SetLevel(log.InfoLevel)
	rootCmd.SetHelpTemplate(commons.HelpMessageTemplate)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		utils.OverrideLogFile()
		fmt.Println(err)
		os.Exit(1)
	}
}

func main() {
	Execute()
}
