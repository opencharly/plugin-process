// Command serve runs the plugin as a process of its own, on the descriptors core hands it (D-PROTO-2).
package main

import (
	process "github.com/opencharly/plugin-process"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(process.NewServer(), process.CLIMain) }
