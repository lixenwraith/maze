# What a maze costs to lay

`BenchmarkGenerate` is vif's own, moved here unchanged: each run reseeds the
stream, so it lays one maze in the shape vif's wall system asks for. The first
columns are vif's `pkg/maze` as it stood when the generator moved; the second are
this package at v0.2.0, with the same mazes, cell for cell and draw for draw.

Medians of six runs of `go test -run '^$' -bench BenchmarkGenerate -benchmem
-count 6`, on four shared cores of a Xeon at 2.1 GHz, the two measured in turn:

```text
                          vif pkg/maze                maze v0.2.0
sub-benchmark             ns/op     B/op  allocs      ns/op     B/op  allocs   time
41x21/plain               12558     5408      12      10578     3712       4   0.84
41x21/braided-rooms       20950    14560      43      16098     4176       9   0.77
161x61/plain             174610    43680      14     104825    31488       4   0.60
161x61/braided-rooms     297972    47584      45     151554    25792       9   0.51
401x121/plain            760524   168864      14     461264   125952       4   0.61
401x121/braided-rooms   1604104   175456      47     723696   118768       9   0.45
```

Where the time went:

- The cells are one array walked by strides: no row of rows, no points in a loop.
- The walk tests a jump by one guarded load, the grid's shell standing open as a
  sentinel while it runs, and borrows the search's map for its way back.
- The search reads a padded map of bytes, so it tests no bounds, and keeps its
  front on the stack until a level outgrows it.
- A room's candidate doors share one list, and every room's doors one array.

`Distances` on the 401 by 121 maze: 1,673,101 ns and 566 allocations in vif,
493,530 ns and 2 here.

`BenchmarkGenerate3`, a volume of 25 by 17 by 25 cells:

```text
sub-benchmark               ns/op    B/op  allocs
maze                        94310   57088       5
rooms-corridors            220209   78880      38
```

Routed corridors are mostly their noise, a draw a node a corridor, and the search
over it.
