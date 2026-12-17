// Package process is the importable `process` check verb: a `pgrep -x` exact-name match against
// the live deployment. It implements kit.CheckVerbProvider — RunVerb runs the probe via the live
// kit.CheckContext. The same server is COMPILED INTO charly in-process (charly imports this
// package and registers NewCheckVerb()/NewMeta() via plugins_generated.go) or served
// OUT-OF-PROCESS by cmd/serve through transport.Main (D-PROTO-3).
package process

import (
	"context"
	"embed"
	"fmt"
	"os"

	"github.com/opencharly/plugin-process/candy/plugin-process/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/shellquote"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewCheckVerb returns the process verb as a kit.CheckVerbProvider for compiled-in
// registration (charly's registerCompiledCheckVerb wraps it + registers the schema).
func NewCheckVerb() kit.CheckVerbProvider { return verb{} }

// NewMeta advertises verb:process (plugin_input #ProcessInput) + the embedded CUE schema,
// via sdk.NewMeta — the ONE meta a kit verb serves (charly's compiled-in
// registerCompiledCheckVerb reads it via Describe; the fetched placement's Describe answers the
// same capability over gRPC).
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "verb", Word: "process", InputDef: "#ProcessInput"}},
		schemaFS)
}

// server is the plugin's CharlyServer: sdk.Meta answers `describe`, sdk.CheckRow answers the
// method table's `check` row from the validated #CheckInput and runs the same NewCheckVerb() the
// compiled-in placement calls. Every other row refuses as unimplemented.
type server struct {
	*sdk.Meta
	*sdk.CheckRow
}

// NewServer is the plugin's CharlyServer for the fetched (out-of-process) placement: the one
// constructor cmd/serve passes to transport.Main.
func NewServer() pb.CharlyServer {
	return server{NewMeta(), sdk.NewCheckRow(NewCheckVerb())}
}

type verb struct{}

func (verb) Reserved() string { return "process" }

// RunVerb runs the pgrep probe via the live CheckContext. The process name + optional
// running expectation come from the verb input (params.ProcessInput).
func (verb) RunVerb(ctx context.Context, cc kit.CheckContext, step *spec.Step) spec.CheckOutput {
	var in params.ProcessInput
	fields, _ := step.Input.(map[string]any)
	kit.DecodeInput(fields, &in)

	wantRunning := true
	if in.Running != nil {
		wantRunning = *in.Running
	}
	probe := "pgrep -x " + shellquote.ShellQuote(in.Process) + " >/dev/null 2>&1"
	_, _, exit, err := cc.Exec().RunCapture(ctx, probe)
	if err != nil {
		return kit.Failf("probe: %v", err)
	}
	isRunning := exit == 0
	if isRunning != wantRunning {
		return kit.Failf("running=%v, want %v", isRunning, wantRunning)
	}
	return kit.Observe(fmt.Sprintf("running=%v", isRunning))
}

// CLIMain is this plugin's command mode: a verb serves the `check` row and has no command of its
// own, so it refuses loudly rather than reporting success for work it never did.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-process: no command mode (asked with %v); a verb serves the `check` row\n", args)
	return 2
}
