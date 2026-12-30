package process

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

// run starts a process with this name, which runs until the returned function kills it. It is the
// child of this test, so it stays a process that has ended until the test waits for it.
func run(t *testing.T, name string) (kill func()) {
	t.Helper()
	script := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho ready\nread -r line\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(script)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := in.Close(); err != nil {
			t.Error(err)
		}
		_ = cmd.Wait() // the process is killed or its input ended
	})
	if _, err := io.ReadFull(out, make([]byte, len("ready\n"))); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadAll(out); err != nil { // its output ends when it has ended
			t.Fatal(err)
		}
	}
}

func TestThePluginSeesWhichProcessesRunInTheVenue(t *testing.T) {
	venue := plugintest.NewVenue("")
	plugin := plugintest.Start(t, "./cmd/serve", venue)

	run(t, "charly one) R x")
	run(t, "charly-with-a-long-name")
	kill := run(t, "charly-ended")
	kill()

	for name, runs := range map[string]bool{
		"charly one) R x":         true,
		"charly-with-a-long-name": true, // Linux keeps its first 15 bytes
		"charly-with-a-l":         true,
		"charly-with-a":           false, // the start of a name is no name
		"charly one":              false,
		"charly-ended":            false, // it waits for its parent and runs no more
		"charly-absent":           false,
	} {
		for _, present := range []bool{true, false} {
			seen, failed := plugintest.Check(t.Context(), t, plugin, "process", map[string]any{"name": name, "present": present}, map[string]any{"run_as": "daemon"})
			if failed != "" || (seen.ExitStatus == 0) != (runs == present) || !strings.Contains(seen.Stdout+seen.Stderr, name) {
				t.Errorf("%q, present %v: observed %+v, error %q; it runs: %v", name, present, seen, failed, runs)
			}
			if asked := venue.Asked(); len(asked) != 1 || asked[0].Run_as != "daemon" || asked[0].Identity != "" {
				t.Errorf("the venue was asked for %+v, want one command as daemon in the check's own venue", asked)
			}
		}
	}
}

// A check that saw no list of processes has no result, also when it expects that none runs.
func TestTheReaderOfTheListIsNoResult(t *testing.T) {
	for list, want := range map[string]string{
		"7\n1 (init) S 0 1\n7 (cat) R 1 7\n":             "false",
		"7\n1 (cat) S 0 1\n7 (cat) R 1 7\n":              "true",
		"7\n1 (cat) Z 0 1\n7 (cat) R 1 7\n":              "false",
		"7\n1 (cat) X 0 1\n7 (cat) R 1 7\n":              "false",
		"7\n1 (a\ncat) S 0 1\n2 (cat) \n7 (cat) R 1 7\n": "true",
		"7\n1 (cat) S 0 1\n":                             "error",
		"7\n":                                            "error",
		"":                                               "error",
	} {
		runs, err := running(list, "cat")
		got := map[bool]string{true: "true", false: "false"}[runs]
		if err != nil {
			got = "error"
		}
		if got != want {
			t.Errorf("%q: %s, %v; want %s", list, got, err, want)
		}
	}
}

func TestThePluginAnswersAnErrorWhenNothingWasSeen(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue("venue shell does not serve exec"))
	absent := map[string]any{"name": "charly-absent", "present": false}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "process", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("without exec: observed %+v, error %q", seen, failed)
	}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "port", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("a call for another verb was served: %+v, error %q", seen, failed)
	}
}

// The program that prints the list is the reader named in its first line, so a check for `cat` does not
// find the verb's own.
func TestTheReaderOfTheListIsTheProgramThatPrintsIt(t *testing.T) {
	list, err := exec.CommandContext(t.Context(), "sh", "-c", probe).Output()
	if exit := new(exec.ExitError); err != nil && !errors.As(err, &exit) { // a process may end while it is read
		t.Fatal(err)
	}
	reader, lines, _ := strings.Cut(string(list), "\n")
	if !strings.Contains("\n"+lines, "\n"+reader+" (cat) ") {
		t.Errorf("process %s is not the cat that printed the list", reader)
	}
}

// A list the plugin cannot read is an error from the plugin, not "does not run": a check with `present: false`
// must not pass on what nobody saw.
func TestAnUnreadListIsAnErrorFromThePlugin(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "cat"), []byte("#!/bin/sh\nprintf '1 (init) S 0 1\\n'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	for _, present := range []bool{true, false} {
		seen, failed := plugintest.Check(t.Context(), t, plugin, "process", map[string]any{"name": "charly-absent", "present": present}, map[string]any{"run_as": "daemon"})
		if !strings.HasPrefix(failed, "unavailable: ") || !strings.Contains(failed, "the processes cannot be listed from /proc") {
			t.Errorf("present %v: observed %+v, error %q; want unavailable from the unread list", present, seen, failed)
		}
	}
}
