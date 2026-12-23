// Package maze lays thick-walled mazes on a grid of cells: passages one cell
// wide between walls one cell thick, with rooms, loops and the way from a start
// to an end. One generator lays a flat maze or a volume, where routed corridors
// can join the rooms instead. A result is fixed by its Config and its stream.
package maze

import (
	"math/rand/v2"
	"slices"
)

// mazeDefaultSeed keeps a caller-less Generate reproducible rather than
// clock-seeded; it restates vmath.Golden64, since this package imports only the
// standard library
const mazeDefaultSeed = 0x9E3779B97F4A7C15

// Cell types
const (
	Wall    = true
	Passage = false
)

// Up, down, left, right, then in and out: the draws among candidates, the
// forced openings, a room's faces and the solve's pick between equal paths all
// follow this order. A flat maze has the first four.
var ways = [6]struct{ axis, sign int }{{1, -1}, {1, 1}, {0, -1}, {0, 1}, {2, -1}, {2, 1}}

type Point struct {
	X, Y int
}

// RoomSpec is a room by its center and size; a zero center places it at random
type RoomSpec struct {
	CenterX int
	CenterY int
	Width   int
	Height  int
}

type RoomResult struct {
	Entries       []Point // the doors made for it; braiding may open its walls elsewhere
	X, Y          int     // its corner nearest the origin
	Width, Height int
}

type Config struct {
	Width, Height int // made odd, 3 at the least

	// Braiding is the chance that a dead end is joined to a passage beside it,
	// where that opens neither a 2x2 plaza nor a wall standing alone: 0 leaves
	// a perfect maze
	Braiding float64

	// RemoveBorders opens the outermost cells into a way round the maze
	RemoveBorders bool

	StartPos *Point // nil picks one
	EndPos   *Point // nil picks one

	// Rng is the caller's generator; nil uses a fixed deterministic stream
	Rng *rand.Rand

	// RoomCount rooms are placed: Rooms gives the first of them, the rest fall
	// at random at the default size, shrunk for good once one finds no place,
	// and a room that then fits nowhere is left out
	RoomCount         int
	Rooms             []RoomSpec
	DefaultRoomWidth  int // made odd, 3 at the least, as every room size is
	DefaultRoomHeight int
}

type Result struct {
	Grid         [][]bool // Grid[y][x]: rows of one array, each row's capacity ending at its length
	Start, End   Point
	SolutionPath []Point // nil when the end cannot be reached
	Rooms        []RoomResult
}

type Point3 struct {
	X, Y, Z int
}

// RoomSpec3 is a room by its center and size; a zero center places it at random
type RoomSpec3 struct {
	CenterX, CenterY, CenterZ int
	Width, Height, Depth      int
}

type RoomResult3 struct {
	Entries              []Point3 // the doors made for it; braiding may open its walls elsewhere
	X, Y, Z              int      // its corner nearest the origin
	Width, Height, Depth int
}

// Config3 is Config through a volume, its fields meaning what Config's do
type Config3 struct {
	Width, Height, Depth int // a Depth of 1 or less is one layer: the flat maze

	Braiding         float64
	RemoveBorders    bool
	StartPos, EndPos *Point3
	Rng              *rand.Rand

	RoomCount                                             int
	Rooms                                                 []RoomSpec3
	DefaultRoomWidth, DefaultRoomHeight, DefaultRoomDepth int

	// Corridors, when above zero, lays no maze: that many corridors are routed
	// between the rooms instead, the nearest rooms first, and Braiding is not
	// read. A nil StartPos is then the center of the first room, and a nil
	// EndPos the center of the room farthest from the start.
	Corridors int
	// Winding is how far a corridor strays from the shortest way, 0 to 1
	Winding float64
}

type Corridor3 struct {
	From, To int      // the rooms it joins, as indices into Result3.Rooms
	Cells    []Point3 // from the first room's entry to the second's, each a step from the last
}

type Result3 struct {
	Grid         [][][]bool // Grid[z][y][x]: layers of rows of one array, capacities ending at lengths
	Start, End   Point3
	SolutionPath []Point3 // nil when the end cannot be reached
	Rooms        []RoomResult3
	Corridors    []Corridor3 // nil unless Config3.Corridors asked for them
}

// Generate lays a flat maze: the volume one layer deep
func Generate(cfg Config) Result {
	deep := Config3{
		Width: cfg.Width, Height: cfg.Height, Depth: 1,
		Braiding: cfg.Braiding, RemoveBorders: cfg.RemoveBorders, Rng: cfg.Rng,
		RoomCount: cfg.RoomCount, DefaultRoomWidth: cfg.DefaultRoomWidth, DefaultRoomHeight: cfg.DefaultRoomHeight,
	}
	if p := cfg.StartPos; p != nil {
		deep.StartPos = &Point3{X: p.X, Y: p.Y}
	}
	if p := cfg.EndPos; p != nil {
		deep.EndPos = &Point3{X: p.X, Y: p.Y}
	}
	if n := min(len(cfg.Rooms), cfg.RoomCount); n > 0 {
		deep.Rooms = make([]RoomSpec3, n)
		for i, r := range cfg.Rooms[:n] {
			deep.Rooms[i] = RoomSpec3{CenterX: r.CenterX, CenterY: r.CenterY, Width: r.Width, Height: r.Height}
		}
	}
	var v volume
	v.lay(deep)

	flat := func(c [3]int) Point { return Point{c[0], c[1]} }
	res := Result{Grid: v.rows(), Start: flat(v.start), End: flat(v.end)}
	res.SolutionPath, res.Rooms = shape(&v, flat, func(r *room, entries []Point) RoomResult {
		return RoomResult{Entries: entries, X: r.lo[0], Y: r.lo[1], Width: r.size[0], Height: r.size[1]}
	})
	return res
}

// Generate3 lays a maze through a volume, or routes corridors between its rooms
func Generate3(cfg Config3) Result3 {
	var v volume
	v.lay(cfg)

	rows, deep := v.rows(), func(c [3]int) Point3 { return Point3{c[0], c[1], c[2]} }
	res := Result3{Grid: make([][][]bool, v.size[2]), Start: deep(v.start), End: deep(v.end), Corridors: v.corridors}
	for z := range res.Grid {
		res.Grid[z] = rows[z*v.size[1] : (z+1)*v.size[1] : (z+1)*v.size[1]]
	}
	res.SolutionPath, res.Rooms = shape(&v, deep, func(r *room, entries []Point3) RoomResult3 {
		return RoomResult3{
			Entries: entries,
			X:       r.lo[0], Y: r.lo[1], Z: r.lo[2], Width: r.size[0], Height: r.size[1], Depth: r.size[2],
		}
	})
	return res
}

// shape hands the way found and the rooms over in the caller's types: the way
// nil when the search never reached the end, every room's entries views of one
// array, capped at their lengths
func shape[P, R any](v *volume, point func([3]int) P, box func(*room, []P) R) (way []P, rooms []R) {
	if v.steps >= 0 {
		way = make([]P, v.steps+1)
		way[0] = point(v.start)
		for n, c := range v.search.trail(v.end, v.steps) {
			way[n] = point(c)
		}
	}
	entries := make([]P, 0, v.doors())
	rooms = make([]R, len(v.rooms))
	for i := range v.rooms {
		r, n := &v.rooms[i], len(entries)
		for _, e := range r.entries {
			entries = append(entries, point(v.at(e)))
		}
		rooms[i] = box(r, entries[n:len(entries):len(entries)])
	}
	return way, rooms
}

// volume is the grid every step works on: cols x rows x layers cells in one
// array, x running fastest. One layer deep it is the flat maze: z then has no
// border and no parity, and nothing steps along it.
type volume struct {
	cells      []bool
	size       [3]int // cells along x, y and z
	step       [6]int // the index distance of one cell each way
	axes       int    // 2 one layer deep, else 3
	rng        *rand.Rand
	rooms      []room
	start, end [3]int
	search     flood
	steps      int // from the start to the end along the passages, -1 when there is no way
	corridors  []Corridor3
}

// lay is the generator: rooms, a maze round them or corridors between them,
// the start and end opened, then the search that finds the way between the two
func (v *volume) lay(cfg Config3) {
	cols, rows, layers := ensureOdd(cfg.Width), ensureOdd(cfg.Height), 1
	v.axes = 2
	if cfg.Depth > 1 {
		layers, v.axes = ensureOdd(cfg.Depth), 3
	}
	v.size = [3]int{cols, rows, layers}
	v.step = [6]int{-cols, cols, -1, 1, -cols * rows, cols * rows}
	v.cells = slices.Repeat([]bool{Wall}, cols*rows*layers)
	v.rng = cfg.Rng
	if v.rng == nil {
		v.rng = rand.New(rand.NewPCG(mazeDefaultSeed, 0))
	}

	v.placeRooms(cfg)
	for _, r := range v.rooms {
		v.fill(r.lo, r.size, Passage)
	}

	var start, end [3]int
	for a := range v.axes {
		start[a], end[a] = 1, v.size[a]-2
		if cfg.RemoveBorders {
			start[a] = (v.size[a] / 2) | 1
			end[a] = start[a]
		}
	}
	if cfg.RemoveBorders {
		end[0] = cols - 1
	}
	routed := cfg.Corridors > 0
	if routed && len(v.rooms) > 0 {
		start = v.rooms[0].center()
	}
	v.start, v.end = v.clamp(cfg.StartPos, start), v.clamp(cfg.EndPos, end)

	v.search = newFlood(cols, rows, layers)
	if routed {
		v.route(cfg.Corridors, cfg.Winding)
		if cfg.RemoveBorders {
			v.shell(Passage)
		}
	} else {
		v.start = v.clearOfRooms(v.start)
		v.backtrack(v.search.mark)
		if cfg.RemoveBorders {
			v.shell(Passage)
		}
		if cfg.Braiding > 0 {
			v.braid(cfg.Braiding)
		}
		v.connectRooms()
	}

	v.unseal(v.start, !cfg.RemoveBorders)
	if routed && cfg.EndPos == nil && len(v.rooms) > 0 {
		v.end = v.farthestRoom()
	}
	v.unseal(v.end, !cfg.RemoveBorders)
	v.chart()
	v.steps = v.search.spread(v.start, v.search.at(v.end), nil)
}

func (v *volume) doors() int {
	n := 0
	for _, r := range v.rooms {
		n += len(r.entries)
	}
	return n
}

func ensureOdd(n int) int {
	if n < 3 {
		return 3
	}
	if n%2 == 0 {
		return n - 1
	}
	return n
}

func (v *volume) index(c [3]int) int {
	return (c[2]*v.size[1]+c[1])*v.size[0] + c[0]
}

func (v *volume) at(i int) [3]int {
	return [3]int{i % v.size[0], i / v.size[0] % v.size[1], i / (v.size[0] * v.size[1])}
}

// inside reports whether c lies within the borders; z has none one layer deep
func (v *volume) inside(c [3]int) bool {
	for a := range v.axes {
		if c[a] <= 0 || c[a] >= v.size[a]-1 {
			return false
		}
	}
	return true
}

// clamp is a caller's point brought into the grid, or the default for none
func (v *volume) clamp(p *Point3, c [3]int) [3]int {
	if p != nil {
		c = [3]int{p.X, p.Y, p.Z}
		for a := range c {
			c[a] = min(max(c[a], 0), v.size[a]-1)
		}
	}
	return c
}

// unseal opens c. Where the borders stand and no cell beside c is open, it
// also opens the first cell beside c within them, so c is no sealed pocket.
func (v *volume) unseal(c [3]int, borders bool) {
	i := v.index(c)
	v.cells[i] = Passage
	if !borders {
		return
	}
	first := -1
	for k, w := range ways[:2*v.axes] {
		n := c
		n[w.axis] += w.sign
		if n[w.axis] < 0 || n[w.axis] >= v.size[w.axis] {
			continue
		}
		if v.cells[i+v.step[k]] == Passage {
			return
		}
		if first < 0 && v.inside(n) {
			first = i + v.step[k]
		}
	}
	if first >= 0 {
		v.cells[first] = Passage
	}
}

// rows is the grid as its rows, layer after layer: views of the one array, each
// capped at its length so an append to a row cannot spill into the next
func (v *volume) rows() [][]bool {
	cols := v.size[0]
	rows := make([][]bool, v.size[1]*v.size[2])
	for y := range rows {
		rows[y] = v.cells[y*cols : (y+1)*cols : (y+1)*cols]
	}
	return rows
}
