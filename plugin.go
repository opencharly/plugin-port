// Package port is the `port` check verb: it observes whether a program listens on a TCP port where the
// check runs, or answers at an endpoint of the check's stack (D-VERB-10).
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package port

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// module is the Go module that serves the plugin.
const module = "github.com/opencharly/plugin-port"

// NewMeta is the plugin's `describe` answer: its module and the method of its one key (D-PROTO-5).
func NewMeta() *sdk.Meta {
	d := spec.DescribeOutput{Module: module}
	d.Method.Verb = map[string][]spec.Word{"port": {"check"}}
	return sdk.NewMeta(d)
}

// server answers `describe` through sdk.Meta and `check` through sdk.CheckRow. Every other method of
// the table is refused.
type server struct {
	*sdk.Meta
	*sdk.CheckRow
}

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer { return server{NewMeta(), sdk.NewVerbRow("port", observe)} }

// CLIMain refuses: a verb is called in a check and has no command line.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-port: a verb has no command line (asked with %q)\n", args)
	return 2
}

// input is #PortCheck. Its two forms are one Go type here, because the generated one is a plain map.
type input struct {
	Port     spec.Port `json:"port"`
	Endpoint spec.Name `json:"endpoint"`
	Present  bool      `json:"present"`
}

func observe(ctx context.Context, check *sdk.VerbCheck, in input) (spec.CheckOutput, error) {
	var there bool
	var where string
	var err error
	switch {
	case (in.Port == 0) == (in.Endpoint == ""):
		return spec.CheckOutput{}, callerror.Errorf("invalid", "a check names either a port or an endpoint")
	case in.Endpoint == "":
		there, err = listens(ctx, check, in.Port)
		where = fmt.Sprintf("listens on port %d", in.Port)
	default:
		there, err = answers(ctx, check, in.Endpoint)
		where = fmt.Sprintf("answers at the endpoint %s", in.Endpoint)
	}
	if err != nil {
		return spec.CheckOutput{}, err
	}
	seen := "no program " + where
	if there {
		seen = "a program " + where
	}
	if there != in.Present {
		return kit.Failf("%s", seen), nil
	}
	return kit.Observe(seen), nil
}

// probe prints the kernel's lists of the TCP sockets of the place it runs in, which has the second only
// where IPv6 is there. It needs nothing but a shell and cat, which a small image has too.
const probe = "cat /proc/net/tcp && if [ -e /proc/net/tcp6 ]; then cat /proc/net/tcp6; fi"

func listens(ctx context.Context, check *sdk.VerbCheck, port spec.Port) (bool, error) {
	stdout, stderr, exit, err := check.Run(ctx, probe)
	if err != nil {
		return false, err
	}
	if exit != 0 || !strings.Contains(stdout, "local_address") { // the head of each list
		return false, callerror.Errorf("unavailable", "the sockets cannot be listed from /proc: %s", strings.TrimSpace(stderr))
	}
	return listening(stdout, port), nil
}

// listening reports whether a socket of these lists listens on the port, on any address. A line of
// proc_net_tcp(5) has a number, the local and the remote address and the state, all in hexadecimal.
func listening(sockets string, port spec.Port) bool {
	const listen = "0A" // TCP_LISTEN
	for line := range strings.Lines(sockets) {
		f := strings.Fields(line)
		if len(f) < 4 || f[3] != listen {
			continue
		}
		_, local, _ := strings.Cut(f[1], ":")
		if n, err := strconv.ParseUint(local, 16, 16); err == nil && spec.Port(n) == port {
			return true
		}
	}
	return false
}

// answers opens one connection to the endpoint and watches it. A forwarder accepts it also with no program
// behind it and then closes it, so only a byte, or a connection that stays open, shows a program.
func answers(ctx context.Context, check *sdk.VerbCheck, name spec.Name) (bool, error) {
	endpoint, err := check.Endpoint(name)
	if err != nil {
		return false, err
	}
	if endpoint.Transport != "tcp" {
		return false, callerror.Errorf("invalid", "the endpoint %s is reached over %s, and a port check opens a TCP connection", name, endpoint.Transport)
	}
	address, err := check.Forward(ctx, endpoint.Host, endpoint.Port)
	if err != nil {
		return false, err
	}
	end := time.Now().Add(check.DialTimeout())
	conn, err := (&net.Dialer{Deadline: end}).DialContext(ctx, "tcp", address)
	if err != nil {
		return false, ctx.Err()
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() }) // the check has ended
	defer stop()
	if err := conn.SetReadDeadline(end); err != nil {
		return false, err
	}
	n, err := conn.Read(make([]byte, 1))
	return n > 0 || errors.Is(err, os.ErrDeadlineExceeded), ctx.Err()
}
