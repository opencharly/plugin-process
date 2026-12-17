package main_test

// main_test.go — the OUT-OF-PROCESS placement over the real transport: it builds this
// command's binary, launches it the way the host does (go-plugin with the shared handshake)
// and drives Describe and the method table's Check row over gRPC. A call naming another verb
// is refused with an #Error reply before the verb runs, so the test does not execute pgrep;
// it fails when cmd/serve is absent or NewServer() stops embedding sdk.Meta/sdk.CheckRow
// (D-PROTO-3).

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	plugin "github.com/hashicorp/go-plugin"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/transport"
)

func TestOutOfProcessServerAnswersDescribeAndRefusesForeignKey(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "plugin-process-serve")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Env = append(build.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build cmd/serve: %v\n%s", err, out)
	}

	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig:  transport.Handshake,
		Plugins:          transport.PluginMap(nil),
		Cmd:              exec.Command(bin),
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolGRPC},
		StartTimeout:     30 * time.Second,
	})
	defer client.Kill()
	rpcClient, err := client.Client()
	if err != nil {
		t.Fatalf("connect to the out-of-process server: %v", err)
	}
	raw, err := rpcClient.Dispense(transport.DispenseKey)
	if err != nil {
		t.Fatalf("dispense %q: %v", transport.DispenseKey, err)
	}
	conn, ok := raw.(*transport.Conn)
	if !ok {
		t.Fatalf("dispensed %T, want *transport.Conn", raw)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	caps, err := conn.Charly.Describe(ctx, &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe over gRPC: %v", err)
	}
	advertised := false
	for _, c := range caps.GetProvided() {
		if c.GetClass() == "verb" && c.GetWord() == "process" && c.GetInputDef() == "#ProcessInput" {
			advertised = true
		}
	}
	if !advertised {
		t.Fatal("Describe over gRPC does not advertise verb:process with #ProcessInput")
	}

	wire := []byte(`{"config":{"process":"charly-absent-probe","running":false},"venue":{"shell":{},"access":["exec","forward"]},"phase":"deployment"}`)
	header := []byte(`{"call_id":"call-1","key":"verb:other","project":"sha256:` + strings.Repeat("a", 64) + `","deadline":"60s"}`)
	out, err := conn.Charly.Check(ctx, &pb.CheckInput{Check: wire, HeaderJson: header})
	if err != nil {
		t.Fatalf("Check over gRPC: %v", err)
	}
	if len(out.GetErrorJson()) == 0 {
		t.Fatal("Check over gRPC accepted a call naming another verb")
	}
}
