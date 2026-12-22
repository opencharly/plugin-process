// Package process is the `process` check verb: it observes whether a process with the given name runs
// where the check runs (D-VERB-6).
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package process

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/opencharly/plugin-process/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// module is the Go module that serves the plugin.
const module = "github.com/opencharly/plugin-process"

// NewMeta is the plugin's `describe` answer: its module and the method of its one key (D-PROTO-5).
func NewMeta() *sdk.Meta {
	d := spec.DescribeOutput{Module: module}
	d.Method.Verb = map[string][]spec.Word{"process": {"check"}}
	return sdk.NewMeta(d)
}

// server answers `describe` through sdk.Meta and `check` through sdk.CheckRow. Every other method of
// the table is refused.
type server struct {
	*sdk.Meta
	*sdk.CheckRow
}

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer { return server{NewMeta(), sdk.NewVerbRow("process", observe)} }

// CLIMain refuses: a verb is called in a check and has no command line.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-process: a verb has no command line (asked with %q)\n", args)
	return 2
}

// probe prints the process that reads the list and then the kernel's line about each process. It needs
// nothing but a shell and cat, which a small image has too. A process that ends in between is an error
// of cat for that process alone.
const probe = "echo $$; exec cat /proc/[0-9]*/stat"

func observe(ctx context.Context, cc spec.CheckContext, in params.ProcessCheck) (spec.CheckOutput, error) {
	stdout, stderr, _, err := cc.Exec().RunCapture(ctx, probe)
	if err != nil {
		return spec.CheckOutput{}, err
	}
	runs, err := running(stdout, string(in.Name))
	if err != nil {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: %s", err, strings.TrimSpace(stderr))
	}
	seen := fmt.Sprintf("no process %q runs", in.Name)
	if runs {
		seen = fmt.Sprintf("a process %q runs", in.Name)
	}
	if runs != in.Present {
		return kit.Failf("%s", seen), nil
	}
	return kit.Observe(seen), nil
}

// commLength is how many bytes of a process's name Linux keeps: TASK_COMM_LEN without its last byte.
const commLength = 15

// running reports whether the probe's list has a process of this name. The reader of the list is none,
// and neither is a process that has ended and only waits for its parent to notice. A list without its
// reader is no list.
func running(list, name string) (bool, error) {
	name = name[:min(len(name), commLength)]
	reader, lines, _ := strings.Cut(list, "\n")
	read, runs := false, false
	for line := range strings.Lines(lines) {
		// proc_pid_stat(5): `<pid> (<name>) <state> …`. The name may have a blank or a bracket itself.
		pid, rest, _ := strings.Cut(line, " (")
		end := strings.LastIndex(rest, ") ")
		if end < 0 {
			continue
		}
		if pid == reader {
			read = true
			continue
		}
		if rest[:end] == name && strings.IndexAny(rest[end+2:], "ZXx") != 0 {
			runs = true
		}
	}
	if !read {
		return false, errors.New("the processes cannot be listed from /proc")
	}
	return runs, nil
}
