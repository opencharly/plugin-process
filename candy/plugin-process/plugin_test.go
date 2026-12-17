package process

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/opencharly/sdk/kit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// fakeResponse is a canned matchPrefix→output entry for fakeExec.
type fakeResponse struct {
	matchPrefix string
	exit        int
}

// fakeExec is a kit.Executor returning canned RunCapture output by command prefix (the
// pgrep probe).
type fakeExec struct{ responses []fakeResponse }

func (f *fakeExec) RunCapture(_ context.Context, cmd string) (string, string, int, error) {
	for _, r := range f.responses {
		if strings.HasPrefix(cmd, r.matchPrefix) || strings.Contains(cmd, r.matchPrefix) {
			return "", "", r.exit, nil
		}
	}
	return "", "no fake response for: " + cmd, 127, nil
}
func (f *fakeExec) Kind() string { return "container" }

// fakeCC is a fake kit.CheckContext exercising the process verb's Exec leg.
type fakeCC struct{ exec kit.Executor }

func (c *fakeCC) Exec() kit.Executor { return c.exec }
func (c *fakeCC) Mode() kit.RunMode  { return kit.ModeLive }
func (c *fakeCC) HTTPDo(context.Context, kit.HTTPRequest) (kit.HTTPResponse, error) {
	return kit.HTTPResponse{}, nil
}
func (c *fakeCC) ResolveEndpoint(context.Context, int) (string, error) { return "", nil }
func (c *fakeCC) ResolveGraphicsEndpoint(context.Context, string) (kit.GraphicsEndpoint, error) {
	return kit.GraphicsEndpoint{}, nil
}
func (c *fakeCC) ResolveImageLabel(context.Context, string) (string, error) { return "", nil }
func (c *fakeCC) DialTimeout() time.Duration                                { return 3 * time.Second }
func (c *fakeCC) Box() string                                               { return "" }
func (c *fakeCC) Instance() string                                          { return "" }
func (c *fakeCC) Distros() []string                                         { return nil }
func (c *fakeCC) AddBackground(int)                                         {}
func (c *fakeCC) InvokeProvider(context.Context, string, string, string, []byte, []byte) ([]byte, error) {
	return nil, nil
}

// TestProcessVerb: pgrep exit status. Relocated from charly/checkrun_verbs_test.go's
// TestRunner_ProcessPlugin (#55 decoupling cone, Batch D) — mirrors candy/plugin-port and
// candy/plugin-http's own test pattern (R3).
func TestProcessVerb(t *testing.T) {
	t.Run("running", func(t *testing.T) {
		cc := &fakeCC{exec: &fakeExec{responses: []fakeResponse{{matchPrefix: "pgrep -x 'redis-server'", exit: 0}}}}
		res := verb{}.RunVerb(context.Background(), cc, &spec.Step{Input: map[string]any{"process": "redis-server"}})
		if res.ExitStatus != 0 {
			t.Errorf("got %+v", res)
		}
	})
	t.Run("expected absent", func(t *testing.T) {
		cc := &fakeCC{exec: &fakeExec{responses: []fakeResponse{{matchPrefix: "pgrep -x 'worm'", exit: 1}}}}
		res := verb{}.RunVerb(context.Background(), cc, &spec.Step{Input: map[string]any{"process": "worm", "running": false}})
		if res.ExitStatus != 0 {
			t.Errorf("got %+v", res)
		}
	})
	t.Run("absent but wanted running", func(t *testing.T) {
		cc := &fakeCC{exec: &fakeExec{responses: []fakeResponse{{matchPrefix: "pgrep -x 'absent'", exit: 1}}}}
		res := verb{}.RunVerb(context.Background(), cc, &spec.Step{Input: map[string]any{"process": "absent", "running": true}})
		if res.ExitStatus == 0 {
			t.Errorf("got %+v", res)
		}
	})
}

// checkHeader frames one `check` call the way the transport does: the call header whose registry
// key names the verb.
func checkHeader(key string) []byte {
	return []byte(`{"call_id":"call-1","key":"` + key + `","project":"sha256:` + strings.Repeat("a", 64) + `","deadline":"60s"}`)
}

// TestNewServerDescribeAdvertisesTheVerb — the fetched placement's Describe advertises the same
// capability the compiled-in NewMeta does.
func TestNewServerDescribeAdvertisesTheVerb(t *testing.T) {
	caps, err := NewServer().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	for _, c := range caps.GetProvided() {
		if c.GetClass() == "verb" && c.GetWord() == "process" {
			if c.GetInputDef() != "#ProcessInput" {
				t.Fatalf("InputDef = %q, want #ProcessInput", c.GetInputDef())
			}
			return
		}
	}
	t.Fatal("Describe does not advertise verb:process")
}

// TestNewServerCheckRefusesForeignKeyAndBadInput — the fetched placement answers the method
// table's `check` row through sdk.CheckRow: a call naming another verb, and an invalid
// #CheckInput, are refused with an #Error reply before the verb runs.
func TestNewServerCheckRefusesForeignKeyAndBadInput(t *testing.T) {
	wire := []byte(`{"config":{"process":"charly-absent-probe","running":false},"venue":{"shell":{},"access":["exec","forward"]},"phase":"deployment"}`)
	refused, err := NewServer().Check(context.Background(), &pb.CheckInput{Check: wire, HeaderJson: checkHeader("verb:other")})
	if err != nil {
		t.Fatalf("Check wrong key: %v", err)
	}
	if len(refused.GetErrorJson()) == 0 {
		t.Fatal("Check accepted a call naming another verb")
	}
	bad, err := NewServer().Check(context.Background(), &pb.CheckInput{Check: []byte(`{"config":`), HeaderJson: checkHeader("verb:process")})
	if err != nil {
		t.Fatalf("Check bad input: %v", err)
	}
	if len(bad.GetErrorJson()) == 0 {
		t.Fatal("Check accepted an invalid #CheckInput")
	}
}
