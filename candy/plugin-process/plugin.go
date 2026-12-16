// Package process is the importable, COMPILED-IN host-coupled `process` check verb:
// a `pgrep -x` exact-name match against the live deployment. It implements
// kit.CheckVerbProvider — RunVerb runs the probe via the live kit.CheckContext.
package process

import (
	"context"
	"embed"
	"fmt"

	"github.com/opencharly/plugin-process/candy/plugin-process/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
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
// registerCompiledCheckVerb reads it via Describe); the verb is compiled-in only.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "verb", Word: "process", InputDef: "#ProcessInput"}},
		schemaFS)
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
