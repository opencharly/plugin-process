package process

// schema_compose_test.go — the control the served schema needs: it composes through the
// module-aware compose the host and the params generator use, and #ProcessInput enforces its
// gate (a process name is required).

import (
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

func TestServedSchemaComposesAndEnforcesItsGate(t *testing.T) {
	ctx := cuecontext.New()
	schema, err := schemacompose.ServedSchema(ctx, schemaFS, "schema")
	if err != nil {
		t.Fatalf("compose the served schema: %v", err)
	}
	def := schema.LookupPath(cue.ParsePath("#ProcessInput"))
	if err := def.Err(); err != nil {
		t.Fatalf("#ProcessInput is not defined in the composed schema: %v", err)
	}
	good := ctx.CompileString(`{process: "redis-server"}`)
	if err := def.Unify(good).Validate(cue.Concrete(true)); err != nil {
		t.Errorf("#ProcessInput refused a conforming body: %v", err)
	}
	bad := ctx.CompileString(`{process: 5}`)
	if err := def.Unify(bad).Validate(cue.Concrete(true)); err == nil {
		t.Error("#ProcessInput accepted a non-string process name")
	}
}
