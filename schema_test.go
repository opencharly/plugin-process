package process

import (
	"os"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

func TestTheSchemaTakesANameAndWhetherItRuns(t *testing.T) {
	ctx := cuecontext.New()
	module, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatal(err)
	}
	def := module.LookupPath(cue.ParsePath("#ProcessCheck"))
	if err := def.Err(); err != nil {
		t.Fatal(err)
	}
	for input, valid := range map[string]bool{
		`{"name":"nginx"}`:                 true,
		`{"name":"nginx","present":false}`: true,
		`{"name":"tmux: server"}`:          true,
		`{"name":""}`:                      false,
		`{"present":true}`:                 false,
		`"nginx"`:                          false,
		`{"name":"nginx","running":true}`:  false,
		`{"name":"nginx","present":"yes"}`: false,
		`{"name":"nginx","phase":"ready"}`: false,
		`{"process":{"name":"nginx"}}`:     false,
	} {
		err := def.Unify(ctx.CompileString(input)).Validate(cue.Concrete(true))
		if (err == nil) != valid {
			t.Errorf("%s: %v, want valid=%v", input, err, valid)
		}
	}
}
