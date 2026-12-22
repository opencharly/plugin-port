// Command serve runs the plugin as a process of its own, on the descriptors core hands it (D-PROTO-2).
package main

import (
	port "github.com/opencharly/plugin-port"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(port.NewServer(), port.CLIMain) }
