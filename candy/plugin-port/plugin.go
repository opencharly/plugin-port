// Package port is the importable host-coupled `port` check verb: the in-container
// listening probe (ss/netstat) or a host-side TCP dial for reachability. It implements
// kit.CheckVerbProvider — RunVerb makes one observation against the live kit.CheckContext
// (the engine's executor, run mode, and dial timeout) and the runner judges it (D-ROLE-5).
package port

import (
	"context"
	"embed"
	"fmt"
	"net"

	"github.com/opencharly/plugin-port/candy/plugin-port/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewCheckVerb returns the port verb as a kit.CheckVerbProvider for compiled-in
// registration (charly's registerCompiledCheckVerb wraps it + registers the schema).
func NewCheckVerb() kit.CheckVerbProvider { return verb{} }

// NewMeta advertises verb:port (plugin_input #PortInput) + the embedded CUE schema, via
// sdk.NewMeta — the ONE describe half a plugin serves (charly's compiled-in registration
// reads it through Describe).
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "verb", Word: "port", InputDef: "#PortInput"}},
		schemaFS)
}

type verb struct{}

func (verb) Reserved() string { return "port" }

// RunVerb makes the listening/reachability observation via the live CheckContext. The port
// number + modifiers ride step.Input (params.PortInput, generated from schema/port.cue);
// the runner judges the returned observation.
func (verb) RunVerb(ctx context.Context, cc kit.CheckContext, step *spec.Step) spec.CheckOutput {
	var in params.PortInput
	if fields, ok := step.Input.(map[string]any); ok {
		kit.DecodeInput(fields, &in)
	}

	wantListening := true
	if in.Listening != nil {
		wantListening = *in.Listening
	}

	// Outside-in reachability: dial from host when reachable is set, or when the
	// caller explicitly asked for listening:false.
	if in.Reachable != nil || (in.Listening != nil && !*in.Listening) {
		if cc.Mode() == kit.ModeBox {
			// A disposable build container publishes no ports, so a host dial there
			// observes the container's own absence, never the deployment's reachability.
			return kit.Failf("host-side reachability is not observable under charly check box")
		}
		return dialPort(cc, in.Port, in.IP, in.Reachable)
	}

	// In-container listening probe: ss first, netstat fallback.
	probe := fmt.Sprintf(
		`(ss -tlnH 2>/dev/null || netstat -tln 2>/dev/null) | awk '{print $4}' | grep -E ':%d$' >/dev/null`,
		in.Port)
	_, stderr, exit, err := cc.Exec().RunCapture(ctx, probe)
	if err != nil {
		return kit.Failf("probe failed: %v (%s)", err, stderr)
	}
	isListening := exit == 0
	if isListening != wantListening {
		return kit.Failf("listening=%v, want %v (on port %d)", isListening, wantListening, in.Port)
	}
	return kit.Observe(fmt.Sprintf("port %d listening=%v", in.Port, isListening))
}

func dialPort(cc kit.CheckContext, port int, ip string, reachable *bool) spec.CheckOutput {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	if ip != "" {
		addr = fmt.Sprintf("%s:%d", ip, port)
	}
	conn, err := net.DialTimeout("tcp", addr, cc.DialTimeout())
	wantReachable := true
	if reachable != nil {
		wantReachable = *reachable
	}
	if err != nil {
		if !wantReachable {
			return kit.Observe(fmt.Sprintf("%s unreachable (as expected)", addr))
		}
		return kit.Failf("dial %s: %v", addr, err)
	}
	_ = conn.Close()
	if !wantReachable {
		return kit.Failf("%s reachable but wanted unreachable", addr)
	}
	return kit.Observe(fmt.Sprintf("%s reachable", addr))
}
