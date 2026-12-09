package main

import (
	"testing"

	"github.com/yodamad/heimdall/commons"
)

// TestWorkDirFlagIsEmptyWithoutW : an empty work directory is how "-w was not given" is told from a
// directory the user asked for, and that is what makes -w win over the work_dir of the configuration
// file. Giving the flag a default again would silently put the configuration file back in front.
func TestWorkDirFlagIsEmptyWithoutW(t *testing.T) {
	flag := rootCmd.PersistentFlags().Lookup("work-dir")
	if flag == nil {
		t.Fatal("Expected heimdall to have a work-dir flag")
	}
	if flag.DefValue != "" {
		t.Errorf("Expected the work-dir flag to have no default, got '%s'", flag.DefValue)
	}
	// What every command reads before UseConfig resolves it
	if commons.WorkDir != "" {
		t.Errorf("Expected the work directory to be empty until it is resolved, got '%s'", commons.WorkDir)
	}
}
