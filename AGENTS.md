# plugin-port — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to the verb or its manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/port.cue`.
- `/charly-check:check` — before a check is written or run.

## What was not seen is an error

*Enforces: C3 (D-VERB-10, D-ROLE-5, D-VENUE-5).* **When:** you change how the verb looks at a port or an endpoint.
**Do:** ask core for `exec` or `forward`, because core knows the place the check runs in, and never look from the
process the plugin runs in. Answer an error when the list was not read or core refused, because a check with
`present: false` would pass without a look. **Done when:** `TestThePluginSeesWhichPortsAreListenedOn`,
`TestThePluginSeesAProgramAtAnEndpoint`, `TestAListThatWasNotReadIsNoResult` and
`TestThePluginAnswersAnErrorWhenNothingWasSeen` pass. *Detail:* `/charly-internals:plugin`.

## The schema is the one source of the input

*Enforces: C4 (D-SCH-3, D-VERB-3, D-VERB-9).* **When:** you change what a check may write under `port`.
**Do:** edit `#PortCheck` in `schema/port.cue`, and the type `input` in `plugin.go` with it: `#PortCheck` is one of two
forms, and the generator writes no usable Go type for that. `#PortCheck` describes the value under the word, never the
word as a key, and none of the check's own fields, such as `run_as`, `timeout` and `retry`: they are `spec`'s, the same
for every verb. **Done when:** `TestTheSchemaTakesAPortOrAnEndpoint` has a case for the change, and a test in
`server_test.go` sends the changed field to the running plugin. *Detail:* `/charly-internals:go`, `/charly-check:check`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the verb does and how a check uses it.
- `schema/port.cue` — the input the verb takes.
