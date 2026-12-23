This is a contract, not a suggestion.

This file holds what agents need to know of maze alone. The rules every
lixenwraith repository shares are in [AGENTS-COMMON.md](AGENTS-COMMON.md), and
they bind every repository in the task: read them before this file. Line 1 of each
copy is its version; `head -n1 ../*/AGENTS-COMMON.md` lists the copies in the
task's checkouts, and where another lixenwraith repository's copy is higher than
this one's, read that copy first. Where this file and AGENTS-COMMON.md disagree,
this file holds for maze.

# maze

Mazes of thick walls on a grid of cells, flat or through a volume, with rooms,
and rooms joined by routed corridors in a maze's place. [README.md](README.md)
maps the API and the steps a maze is laid in.

## Scope

- The package imports only the standard library; `cmd/maze` only it and the
  package.
- The module is at v0: a change may break the API and takes the next minor
  version; never hold or narrow a fix for backward compatibility.

## Results

- A result is its callers' recorded state: a game replays a maze from its seed,
  and goes on drawing from the stream it handed over. A refactor keeps every
  cell, every point and the stream's state after, bit for bit, which the two
  digest tests hold; a change that moves one takes the next minor version, and its
  PR body names what moves.
- A function reads its arguments alone: randomness comes in as a `*rand.Rand`,
  and with none a fixed stream stands in. Nothing reads a clock or a map's order.
- There is one generator: the flat maze is the volume one layer deep, and a step
  is never written twice. A form through a volume, held to one layer, answers as
  its flat form does, stream included, which a test holds.

## Docs

- The README names every export under its area: a change that adds, renames or
  removes one changes its line in the same commit.

## Gates

`go build ./...`, `go vet ./...`, the toolchain's gofmt
(`"$(go env GOROOT)/bin/gofmt" -l`) on changed files and `go test ./...`.
- A change to the generator runs the fuzz target a minute
  (`go test -run '^$' -fuzz '^FuzzGenerate3$' -fuzztime=1m`).
- A change made for speed gives `BenchmarkGenerate` and `BenchmarkGenerate3`
  before and after.
- The cross builds: `GOOS=freebsd GOARCH=amd64`, `GOOS=js GOARCH=wasm` and
  `GOARCH=386` `go build ./...`.
- The repository has no CI: the gates are the only check.
