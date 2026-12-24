// Package process is the `process` check verb: it observes whether a process with the given name runs
// where the check runs (D-VERB-6).
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package process

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"strings"

	"github.com/opencharly/plugin-process/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed cue.mod schema
var module embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewVerbServer("github.com/opencharly/plugin-process", module, "schema", "process", observe)
}

// probe prints the process that reads the list and then the kernel's line about each process. It needs
// nothing but a shell and cat, which a small image has too. A process that ends in between is an error
// of cat for that process alone.
const probe = "echo $$; exec cat /proc/[0-9]*/stat"

func observe(ctx context.Context, check *sdk.VerbCheck, in params.ProcessCheck) (spec.CheckOutput, error) {
	stdout, stderr, _, err := check.Run(ctx, probe)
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
