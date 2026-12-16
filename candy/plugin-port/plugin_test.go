package port

import (
	"bytes"
	"context"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/spec"
)

// fakeExec is a kit.Executor returning a canned exit (the in-container ss listening probe).
type fakeExec struct{ exit int }

func (f *fakeExec) RunCapture(context.Context, string) (string, string, int, error) {
	return "", "", f.exit, nil
}
func (f *fakeExec) Kind() string { return "container" }

// realExec runs a script on this host — the executor contract's local case, so a test can
// drive the verb's own probe command against a real socket.
type realExec struct{}

func (realExec) RunCapture(ctx context.Context, script string) (string, string, int, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", script)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		return stdout.String(), stderr.String(), ee.ExitCode(), nil
	}
	return stdout.String(), stderr.String(), 0, err
}
func (realExec) Kind() string { return "host" }

// fakeCC is a fake kit.CheckContext exercising the port verb's Exec + Mode + DialTimeout legs.
type fakeCC struct {
	mode kit.RunMode
	exec kit.Executor
}

func (c *fakeCC) Exec() kit.Executor { return c.exec }
func (c *fakeCC) Mode() kit.RunMode  { return c.mode }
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

// step builds a port step whose authored input is the port verb's value.
func step(input map[string]any) *spec.Step {
	return &spec.Step{Verb: "port", Input: input}
}

// TestPortVerb_ListeningPass proves the in-container listening probe (cc.Exec, exit 0 =>
// listening) observes a zero exit and names the port — the runner then judges it (D-ROLE-5).
func TestPortVerb_ListeningPass(t *testing.T) {
	cc := &fakeCC{mode: kit.ModeLive, exec: &fakeExec{exit: 0}}
	res := verb{}.RunVerb(context.Background(), cc, step(map[string]any{"port": 6379, "listening": true}))
	if res.ExitStatus != 0 {
		t.Fatalf("listening: want exit 0, got %d: %s", res.ExitStatus, res.Stderr)
	}
	if !strings.Contains(res.Stdout, "port 6379 listening=true") {
		t.Fatalf("listening: observation = %q, want it to name port 6379 listening=true", res.Stdout)
	}
}

// TestPortVerb_ListeningMismatchFails proves a probe that observed the wrong state returns a
// failed comparison (exit 1 with the reason on stderr), never a claim of success.
func TestPortVerb_ListeningMismatchFails(t *testing.T) {
	cc := &fakeCC{mode: kit.ModeLive, exec: &fakeExec{exit: 1}}
	res := verb{}.RunVerb(context.Background(), cc, step(map[string]any{"port": 6379, "listening": true}))
	if res.ExitStatus == 0 {
		t.Fatalf("mismatch: want a failed comparison, got exit 0: %q", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "listening=false, want true") {
		t.Fatalf("mismatch: stderr = %q, want it to name the observed and wanted state", res.Stderr)
	}
}

// TestPortVerb_ListeningProbeRunsLive drives the verb's own listening probe — the exact
// command it sends the executor — against a real listener on this host, so the changed
// branch is proven live and not only against a canned exit code.
func TestPortVerb_ListeningProbeRunsLive(t *testing.T) {
	if _, err := exec.LookPath("ss"); err != nil {
		if _, err := exec.LookPath("netstat"); err != nil {
			t.Skip("neither ss nor netstat is installed")
		}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	port := ln.Addr().(*net.TCPAddr).Port

	cc := &fakeCC{mode: kit.ModeLive, exec: realExec{}}
	res := verb{}.RunVerb(context.Background(), cc, step(map[string]any{"port": port, "listening": true}))
	if res.ExitStatus != 0 {
		t.Fatalf("live probe: want exit 0, got %d: %s", res.ExitStatus, res.Stderr)
	}
	if !strings.Contains(res.Stdout, "port "+strconv.Itoa(port)+" listening=true") {
		t.Fatalf("live probe: observation = %q, want it to name the listening port", res.Stdout)
	}
}

// TestPortVerb_ReachableDialsTheHost proves the host-vantage reachability probe observes a
// live listener: a real TCP listener on 127.0.0.1, dialed through cc.DialTimeout.
func TestPortVerb_ReachableDialsTheHost(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	port := ln.Addr().(*net.TCPAddr).Port

	cc := &fakeCC{mode: kit.ModeLive, exec: &fakeExec{}}
	res := verb{}.RunVerb(context.Background(), cc, step(map[string]any{"port": port, "reachable": true}))
	if res.ExitStatus != 0 {
		t.Fatalf("reachable: want exit 0, got %d: %s", res.ExitStatus, res.Stderr)
	}
	if !strings.Contains(res.Stdout, strconv.Itoa(port)+" reachable") {
		t.Fatalf("reachable: observation = %q, want it to name the reachable address", res.Stdout)
	}
}

// TestPortVerb_ReachableFailsUnderBox proves a host-side reachability probe under ModeBox
// returns a failed comparison: a disposable build container publishes no ports, so the dial
// cannot observe the deployment's reachability.
func TestPortVerb_ReachableFailsUnderBox(t *testing.T) {
	cc := &fakeCC{mode: kit.ModeBox, exec: &fakeExec{}}
	res := verb{}.RunVerb(context.Background(), cc, step(map[string]any{"port": 6379, "reachable": true}))
	if res.ExitStatus == 0 {
		t.Fatalf("reachable under box: want a failed comparison, got exit 0: %q", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "not observable under charly check box") {
		t.Fatalf("reachable under box: stderr = %q, want it to name the mode", res.Stderr)
	}
}
