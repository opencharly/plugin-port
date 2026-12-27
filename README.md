# plugin-port

The `port` check verb: whether a program listens on a TCP port where the check runs, or answers at an endpoint of the
check's stack.

## What it provides

- `verb:port` — a check writes exactly one of the first two fields:

  | Field | Meaning |
  |---|---|
  | `port` | a TCP port of the place the check runs in |
  | `endpoint` | the name of an endpoint that the check's stack provides |
  | `present` | whether the check expects a program there; `true` unless it writes `false` |

With `port`, the verb reads the list of listening sockets where the check runs, from `/proc/net/tcp` and
`/proc/net/tcp6`. A program counts on whichever address it listens, `127.0.0.1` or `::1` as well. The verb opens no
connection. A place whose list cannot be read ends the check with an error.

With `endpoint`, the verb opens one TCP connection to that endpoint. A program is there when it sends something, or
when the connection is still open after the check's `dial_timeout`. A connection that is refused or closed at once
counts as no program, because a published port also accepts connections when nothing is behind it. An endpoint that is
not reached over TCP ends the check with an error.

## Use it

The verb is built into charly, so a check in a candy or a deployment names only the port or the endpoint:

```yaml
- check: the database listens
  port: {port: 5432}

- check: the debug port is closed
  port: {port: 9229, present: false}

- check: the web server answers from outside
  on: {host: {}}
  port: {endpoint: web}
```

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-port/plugin-port/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
