package port

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/opencharly/sdk/plugintest"
	pb "github.com/opencharly/spec/proto"
)

// program listens on a port of this address, treats each connection as told and returns the port.
func program(t *testing.T, address string, with func(net.Conn)) int {
	t.Helper()
	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", net.JoinHostPort(address, "0"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go with(conn)
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

func leave(net.Conn)       {}                   // it waits for the client to speak first
func hangUp(conn net.Conn) { _ = conn.Close() } // as a forwarder with no program behind it
func reset(conn net.Conn)  { _ = conn.(*net.TCPConn).SetLinger(0); _ = conn.Close() }
func greet(conn net.Conn)  { _, _ = conn.Write([]byte("220 ready\r\n")); _ = conn.Close() }
func hesitate(c net.Conn)  { time.Sleep(200 * time.Millisecond); hangUp(c) }

// unused is a port of this machine that nothing listens on, and that stays so during the test: the test holds
// it on every address, without listening.
func unused(t *testing.T) int {
	t.Helper()
	socket, err := syscall.Socket(syscall.AF_INET6, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Close(socket) })
	if err := syscall.SetsockoptInt(socket, syscall.IPPROTO_IPV6, syscall.IPV6_V6ONLY, 0); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Bind(socket, &syscall.SockaddrInet6{}); err != nil {
		t.Fatal(err)
	}
	held, err := syscall.Getsockname(socket)
	if err != nil {
		t.Fatal(err)
	}
	return held.(*syscall.SockaddrInet6).Port
}

const (
	met     = "met"
	unmet   = "unmet"
	invalid = "invalid"
	denied  = "denied"
)

// result is what became of a check: met, unmet or the code of its error.
func result(t *testing.T, plugin pb.CharlyClient, input map[string]any, endpoint map[string]any) (result, text string) {
	t.Helper()
	with := map[string]any{"run_as": "daemon", "dial_timeout": "600ms"}
	if endpoint != nil {
		with["endpoint"] = endpoint
	}
	seen, failed := plugintest.Check(t.Context(), t, plugin, "port", input, with)
	switch {
	case failed != "":
		code, _, _ := strings.Cut(failed, ":")
		return code, failed
	case seen.ExitStatus == 0:
		return met, seen.Stdout
	}
	return unmet, seen.Stderr
}

func TestThePluginSeesWhichPortsAreListenedOn(t *testing.T) {
	venue := plugintest.NewVenue("")
	plugin := plugintest.Start(t, "./cmd/serve", venue)

	for port, listens := range map[int]bool{
		program(t, "127.0.0.1", leave): true,
		program(t, "127.0.0.9", leave): true, // an address of the loopback that a client seldom tries
		program(t, "::1", leave):       true,
		program(t, "0.0.0.0", leave):   true,
		unused(t):                      false,
	} {
		for _, present := range []bool{true, false} {
			want := unmet
			if present == listens {
				want = met
			}
			if got, text := result(t, plugin, map[string]any{"port": port, "present": present}, nil); got != want || !strings.Contains(text, fmt.Sprint(port)) {
				t.Errorf("port %d, present %v: %s %q, want %s", port, present, got, text, want)
			}
			if asked := venue.Asked(); len(asked) != 1 || asked[0].Run_as != "daemon" {
				t.Errorf("the venue was asked for %+v, want one command as daemon", asked)
			}
		}
	}
}

// A connection to a port is no program that listens on it: its own end has a port as well.
func TestOnlyASocketThatListensCounts(t *testing.T) {
	const head = "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"
	for line, want := range map[string]bool{
		"   0: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 1 1 0 100 0 0 10 0\n":                                                 true,
		"  10: 00000000000000000000000001000000:1F90 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 1 1 0 100 0 0 10 0\n": true,
		"   0: 0100007F:1F90 0100007F:C350 01 00000000:00000000 00:00000000 00000000     0        0 1 1 0 100 0 0 10 0\n":                                                 false,
		"   0: 0100007F:C350 0100007F:1F90 0A 00000000:00000000 00:00000000 00000000     0        0 1 1 0 100 0 0 10 0\n":                                                 false,
		"   0: 0100007F:1F9": false,
		"":                   false,
	} {
		if got := listening(head+line, 8080); got != want {
			t.Errorf("%q: %v, want %v", line, got, want)
		}
	}
}

func TestThePluginSeesAProgramAtAnEndpoint(t *testing.T) {
	venue := plugintest.NewVenue("")
	plugin := plugintest.Start(t, "./cmd/serve", venue)
	endpoint := map[string]any{
		"quiet":  map[string]any{"port": 7001, "host": "web.internal", "transport": "tcp"},
		"lookup": map[string]any{"port": 53, "host": "127.0.0.1", "transport": "udp"},
	}
	venue.Listen("web.internal:7001", fmt.Sprintf("127.0.0.1:%d", program(t, "127.0.0.1", leave)))
	for name, port := range map[string]int{
		"greets": program(t, "127.0.0.1", greet), "forwarder": program(t, "127.0.0.1", hangUp), "resets": program(t, "127.0.0.1", reset),
		"hesitates": program(t, "127.0.0.1", hesitate), "nobody": unused(t),
	} {
		endpoint[name] = map[string]any{"port": port, "host": "127.0.0.1", "transport": "tcp"}
	}
	for name, there := range map[string]bool{"quiet": true, "greets": true, "forwarder": false, "resets": false, "hesitates": false, "nobody": false} {
		for _, present := range []bool{true, false} {
			want := unmet
			if present == there {
				want = met
			}
			if got, text := result(t, plugin, map[string]any{"endpoint": name, "present": present}, endpoint); got != want || !strings.Contains(text, name) {
				t.Errorf("endpoint %s, present %v: %s %q, want %s", name, present, got, text, want)
			}
		}
	}
	for _, name := range []string{"lookup", "unknown"} { // no TCP, and not provided where the check runs
		if got, text := result(t, plugin, map[string]any{"endpoint": name, "present": false}, endpoint); got != invalid || !strings.Contains(text, name) {
			t.Errorf("endpoint %s: %s %q, want invalid", name, got, text)
		}
	}
	if asked := venue.Asked(); asked != nil {
		t.Errorf("a command ran for an endpoint: %+v", asked)
	}
}

func TestThePluginAnswersAnErrorWhenNothingWasSeen(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue("venue shell does not serve it"))
	endpoint := map[string]any{"web": map[string]any{"port": 1, "host": "127.0.0.1", "transport": "tcp"}}
	for _, form := range []string{"port", "endpoint"} {
		input := map[string]any{"present": false, form: map[string]any{"port": 1, "endpoint": "web"}[form]}
		if got, text := result(t, plugin, input, endpoint); got != denied {
			t.Errorf("%v: %s %q, want denied", input, got, text)
		}
	}
	for _, input := range []map[string]any{{"present": false}, {"port": 1, "endpoint": "web", "present": false}} {
		if got, text := result(t, plugin, input, endpoint); got != invalid {
			t.Errorf("%v: %s %q, want invalid", input, got, text)
		}
	}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "dns", map[string]any{"port": 1}, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("a call for another verb was served: %+v, error %q", seen, failed)
	}
}

// A place without cat, or without /proc, cannot say whether something listens.
func TestAListThatWasNotReadIsNoResult(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	t.Setenv("PATH", emptyPath(t))
	if got, text := result(t, plugin, map[string]any{"port": 1, "present": false}, nil); got != "unavailable" {
		t.Errorf("without cat: %s %q", got, text)
	}
}

// emptyPath is a directory with nothing but the shell.
func emptyPath(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	for _, shell := range []string{"sh", "bash"} {
		if err := os.Symlink("/bin/"+shell, filepath.Join(bin, shell)); err != nil {
			t.Fatal(err)
		}
	}
	return bin
}

// A list without the head of the kernel's lists is no list: exit status 0 alone is not a reading.
func TestAListWithoutItsHeadIsNoResult(t *testing.T) {
	bin := t.TempDir()
	for _, shell := range []string{"sh", "bash"} {
		if err := os.Symlink("/bin/"+shell, filepath.Join(bin, shell)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "cat"), []byte("#!/bin/sh\necho 'garbage'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	t.Setenv("PATH", bin)
	if got, text := result(t, plugin, map[string]any{"port": 1, "present": false}, nil); got != "unavailable" || !strings.Contains(text, "the sockets cannot be listed") {
		t.Errorf("without a head: %s %q", got, text)
	}
}
