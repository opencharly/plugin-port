# DESIGN.md — plugin-port: the word `port`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the word `port`, which this repository serves. Its rules have ids of their own, `D-PORT-<n>`.

**D-PORT-1 A `port` check names exactly one of a `port` and an `endpoint` its stack provides, and `present`
(default true) says whether it expects a program there.**

**D-PORT-2 With `port`, the verb observes whether a program listens on that TCP port where the check runs, on
any address, loopback alone included.** It reads the kernel's listening sockets where the check runs and
opens no connection. A place whose list cannot be read ends the check with an error.

**D-PORT-3 With `endpoint`, the verb opens one TCP connection to that endpoint and watches it for at most
the check's `dial_timeout`.** A program is there when the connection carries a byte from it or is still
open when the time ends; none is there when the connection is refused, does not come about in that time, or
closes without a byte. An endpoint the stack does not provide, one reached only through a published port
that is not published, and one that is not reached over TCP each end the check with an error.

**D-PORT-4 A published host port is leased at the address it binds:** a second holder of one address and port
is refused, naming both; an entry without a port derives one from the node's identity within `port_range`,
stable across realizations and recorded in the state; `auto` leases any free port of the range at each
realization and never one another node's pinned or derived port. `port_range` is `40000`–`49999` unless
the machine's document sets one. The `host` of a cluster node's port is leased at every address because it
names none, and `0` takes a free one, leased from the node's resolved body before the driver is called.
