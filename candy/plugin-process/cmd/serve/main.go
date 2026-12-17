// Command serve is the OUT-OF-PROCESS entrypoint for the process verb plugin: a thin shim
// serving the importable CharlyServer over go-plugin gRPC (the SAME server compiles INTO charly
// in-process via plugins_generated.go, its default compiled-in placement).
package main

import (
	process "github.com/opencharly/plugin-process/candy/plugin-process"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(process.NewServer(), process.CLIMain) }
