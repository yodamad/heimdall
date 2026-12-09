package commons

import (
	"errors"
	"os"
	"testing"
)

// TestDefaultWorkDirIsTheCurrentDirectory pins the default of the -w flag : Heimdall works where it
// was started from, which is what every command reads when -w is not given
func TestDefaultWorkDirIsTheCurrentDirectory(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to read the current directory: %v", err)
	}

	if got := DefaultWorkDirFunc(); got != cwd {
		t.Errorf("Expected DefaultWorkDirFunc to be '%s', got '%s'", cwd, got)
	}
	if DefaultWorkDir != cwd {
		t.Errorf("Expected DefaultWorkDir to be '%s', got '%s'", cwd, DefaultWorkDir)
	}
}

// TestWorkDirFallsBackOnTheHomeDirectory covers the case where the current directory cannot be
// read : the fallback has to be a directory which exists, because it is walked and built upon
func TestWorkDirFallsBackOnTheHomeDirectory(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("Failed to read the home directory: %v", err)
	}

	for _, tc := range []struct {
		name  string
		getwd func() (string, error)
	}{
		{"the current directory cannot be read", func() (string, error) { return "", errors.New("no current directory") }},
		{"the current directory is empty", func() (string, error) { return "", nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := workDirFrom(tc.getwd); got != home {
				t.Errorf("Expected '%s', got '%s'", home, got)
			}
		})
	}
}
