# maze

Mazes of thick walls on a grid of cells, flat or through a volume: passages a
cell wide between walls a cell thick, with rooms, loops, and the way from a start
to an end. In a maze's place, corridors routed from room to room. Pure Go on the
standard library alone, and fixed by its configuration and its random stream.

It was written for [vif](https://github.com/lixenwraith/vif), whose maze levels it
lays, and moved out of vif's `pkg/` with a third axis so other programs can use
it. A flat maze comes out as vif's did, cell for cell and draw for draw.

## Install

```
go get github.com/lixenwraith/maze
```

Go 1.27.5 or newer; no dependencies.

## Conventions

- A grid is cells that are `Wall` (true) or `Passage` (false). Its sizes are made
  odd, 3 at the least: passage nodes stand on the odd cells, the walls between
  two of them on the cells with one even coordinate.
- A flat grid is `Grid[y][x]`, a volume `Grid[z][y][x]`: rows, and layers of rows,
  over one array, each capped at its length so an append cannot spill. A caller
  may write through it.
- A volume one layer deep is the flat maze: its one layer has no border and no
  parity, nothing steps along it, and it draws nothing from the stream.
- Directions run up, down, left, right, then in and out. Every draw among
  candidates, every forced opening and the way's pick between equal paths follow
  that order.
- Randomness is the caller's `*rand.Rand` (`math/rand/v2`). With none, a fixed
  stream stands in, so a call with no generator lays the same maze each time.
  Nothing reads a clock.
- A room that fits nowhere is left out, and the result holds the rooms that
  stand: read them back. Each room asked for costs its tries, so a count far
  past what the grid holds is slow.

## The API

- Cells: `Wall`, `Passage`.
- Flat, as vif has it:
  - `Point`; `RoomSpec` (a room by its center and size, a zero center placing it
    at random); `RoomResult` (where it stands, and the wall cells opened into it).
  - `Config`: `Width`, `Height`; `Braiding`; `RemoveBorders`; `StartPos`,
    `EndPos`; `Rng`; `RoomCount`, `Rooms`, `DefaultRoomWidth`,
    `DefaultRoomHeight`.
  - `Result`: `Grid`, `Start`, `End`, `SolutionPath` (nil where the end is not
    reached), `Rooms`.
  - `Generate(Config) Result`.
  - `Distances(grid, from) []int`: each cell's steps from a cell along the
    passages, row after row, -1 for a wall and for a passage not reached.
- Through a volume, each the flat form's twin:
  - `Point3`, `RoomSpec3`, `RoomResult3`.
  - `Config3`: `Config`'s fields with a `Depth` and `DefaultRoomDepth`, and
    `Corridors` and `Winding`.
  - `Result3`: `Result`'s fields, and `Corridors`.
  - `Corridor3`: the two rooms a corridor joins, and its cells from the one's
    entry to the other's.
  - `Generate3(Config3) Result3`.
  - `Distances3(grid, from) []int`: layer after layer.

## How a maze is laid

1. Rooms: the given ones first, each clamped to the grid's margins and left out
   where it meets another, then the rest at random at the default size, a gap of
   three cells kept between any two.
2. A walk from the start over every node not in a room, carving as it goes and
   backing out when it is boxed in: a tree, so one way joins any two cells.
3. `RemoveBorders` opens the outermost cells into a way round the maze.
4. `Braiding` is the chance that a dead end is joined to a passage beside it,
   where that makes neither an open square of two cells by two nor a wall
   standing alone: loops.
5. Each room is opened into the maze by one to four doors, drawn among the walls
   that have a passage behind them.
6. The start and the end are opened, and the way between them found.

## Corridors in a maze's place

With `Config3.Corridors` above zero no maze is laid. The rooms are placed as
above, and that many corridors are routed between them:

- A tree first, each room joined to the nearest already joined, so every room is
  reached; then the nearest pairs not yet joined, until the count is met.
- A corridor is the cheapest route over the nodes from a door of the one room to
  a door of the other. `Winding`, from 0 to 1, draws a cost for every node that
  the route strays to avoid; a node an earlier corridor took costs dearly, so
  corridors keep apart where they can and cross where they must.
- With no start given it is the first room's middle, and with no end given, the
  middle of the room farthest from the start along the passages.

Six rooms and ten corridors through a volume of 35 by 23 by 35 cells is a cave.

## The viewer

```
go run ./cmd/maze -w 41 -h 21 -braid 0.3 -rooms 2 -room 7x5
go run ./cmd/maze -w 31 -h 17 -d 15 -rooms 4 -room 5x3x3 -corridors 5 -winding 0.8
```

It prints a maze as text, a volume layer by layer: walls, passages, rooms as
dots, `S` and `E`. `-open` removes the borders and `-seed` names the stream.

## Documents

- [AGENTS.md](AGENTS.md): the rules a change follows.
- [doc/bench.md](doc/bench.md): what a maze costs to lay, against vif's own.

## License

BSD 3-Clause: [LICENSE](LICENSE).
