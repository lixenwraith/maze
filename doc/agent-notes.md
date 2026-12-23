# Agent notes

What working on this repository taught that neither the rules nor the documents
state. Delete a note that proves wrong or whose trap is gone.

## Changing the generator without changing a maze

- The two digest tests are the gate. To find WHICH cell a change moved, compare
  against the last release in a scratch module outside the tree: the old package
  copied in under another name, random configurations drawn (sizes from negative
  to large, rooms given and random, starts on borders and outside), every field
  and the stream's state after compared. A few hundred thousand rounds take
  half a minute.
- vif's original panicked on a given room past the grid's far end; this package
  leaves the room out. A comparison against it must let the old one panic.
- A cost a route sums in floats is written `1 + float64(a*b)`: without the
  conversion arm64 fuses the multiply into the add, and a cave differs by
  processor. `GOARCH=arm64 go build -gcflags=-S .` shows an `FMADD` if one is
  left.
- A room's doors (`Entries`) are capped slices of one array: a caller that
  appends to one gets a copy, never its neighbor's cells.

## Measuring

- On a shared machine a single benchmark run moves by a tenth: compare medians
  of six, the old and the new measured in turn.
- One function's exact instruction count: `GODEBUG=asyncpreemptoff=1 GOGC=off
  GOMAXPROCS=1 valgrind --tool=callgrind --collect-atstart=no
  --toggle-collect=<func> ./maze.test -test.run '^$' -test.bench <name>`. Without
  the `GODEBUG` setting callgrind stops on Go's preemption signals.
