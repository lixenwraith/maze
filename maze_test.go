package maze

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"testing"
)

// shapes span the options at three sizes: braiding off and on, rooms explicit
// and random, borders kept and removed, start and end given and defaulted;
// then a start that is its end, clamped starts that carve nothing, and rooms
// that overlap, crowd or outgrow their maze
var shapes = []Config{
	{Width: 41, Height: 21},
	{Width: 41, Height: 21, Braiding: 0.5, RemoveBorders: true, StartPos: &Point{X: 3, Y: 5}, EndPos: &Point{X: 37, Y: 15}},
	{Width: 160, Height: 60, Braiding: 0.3, RoomCount: 4},
	{Width: 161, Height: 61, RemoveBorders: true, RoomCount: 5, Rooms: []RoomSpec{
		{CenterX: 81, CenterY: 31, Width: 21, Height: 11}, {Width: 9, Height: 7}, {CenterX: 20, CenterY: 15},
		{CenterX: 85, CenterY: 33, Width: 9, Height: 5},
	}},
	{Width: 401, Height: 121, Braiding: 0.5, RemoveBorders: true, RoomCount: 9, Rooms: []RoomSpec{
		{CenterX: 201, CenterY: 61, Width: 61, Height: 21}, {CenterX: 201, CenterY: 41, Width: 13, Height: 7},
		{CenterX: 101, CenterY: 31, Width: 13, Height: 7}, {CenterX: 301, CenterY: 91, Width: 13, Height: 7},
		{CenterX: 5, CenterY: 2, Width: 9, Height: 5}, {CenterX: 397, CenterY: 117, Width: 9, Height: 5},
	}},
	{Width: 401, Height: 121, Braiding: 1, RoomCount: 6, DefaultRoomWidth: 17, DefaultRoomHeight: 9,
		StartPos: &Point{X: 11, Y: 7}, EndPos: &Point{X: 200, Y: 60}},
	{Width: 3, Height: 3, Braiding: 1},
	{Width: 21, Height: 11, RemoveBorders: true, RoomCount: 1, StartPos: &Point{X: -4, Y: 500}, EndPos: &Point{X: 500, Y: -4}},
	{Width: 21, Height: 11, Braiding: 0.6, RoomCount: 1, StartPos: &Point{X: -4, Y: 500}, EndPos: &Point{X: 10, Y: 4}},
	{Width: 41, Height: 21, Braiding: 0.2, RemoveBorders: true, RoomCount: 9, Rooms: []RoomSpec{{Width: 37, Height: 15}, {Width: 25, Height: 9}}},
	{Width: 40, Height: 22, Braiding: 0.7, RoomCount: 1, Rooms: []RoomSpec{{CenterX: 9, CenterY: 9}, {CenterX: 29, CenterY: 9}}},
}

// The digest pins every field of each result and where the caller's stream
// stands after it, since the wall system keeps drawing from it: a change to
// either moves every recorded maze
func TestAMazeIsFixedByItsConfigAndSeed(t *testing.T) {
	h := fnv.New64a()
	for i, s := range shapes {
		h.Write(appendResult(nil, Generate(s)))
		for seed := range uint64(8) {
			src := rand.NewPCG(seed, uint64(i))
			s.Rng = rand.New(src)
			b := appendResult(nil, Generate(s))
			b, _ = src.AppendBinary(b)
			h.Write(b)
		}
	}
	if got, want := h.Sum64(), uint64(0xa9676ad364ecaf1f); got != want {
		t.Fatalf("maze digest %#x, want %#x", got, want)
	}
}

// Each op reseeds the stream, so it lays one maze in the wall system's shape
func BenchmarkGenerate(b *testing.B) {
	for _, size := range []Point{{X: 41, Y: 21}, {X: 161, Y: 61}, {X: 401, Y: 121}} {
		for _, rich := range []bool{false, true} {
			cfg := Config{Width: size.X, Height: size.Y, RemoveBorders: true}
			name := fmt.Sprintf("%dx%d/plain", size.X, size.Y)
			if rich {
				cfg.Braiding, cfg.RoomCount, cfg.DefaultRoomWidth, cfg.DefaultRoomHeight = 0.5, 4, 9, 5
				name = fmt.Sprintf("%dx%d/braided-rooms", size.X, size.Y)
			}
			b.Run(name, func(b *testing.B) {
				src := rand.NewPCG(1, 2)
				cfg.Rng = rand.New(src)
				for b.Loop() {
					src.Seed(1, 2)
					Generate(cfg)
				}
			})
		}
	}
}

// appendResult appends every field of r, a nil slice apart from an empty one
func appendResult(b []byte, r Result) []byte {
	ints := func(v ...int) {
		for _, n := range v {
			b = binary.AppendVarint(b, int64(n))
		}
	}
	points := func(ps []Point) {
		if ps == nil {
			ints(-1)
			return
		}
		ints(len(ps))
		for _, p := range ps {
			ints(p.X, p.Y)
		}
	}
	ints(len(r.Grid))
	for _, row := range r.Grid {
		ints(len(row))
		for _, wall := range row {
			if wall {
				b = append(b, 1)
			} else {
				b = append(b, 0)
			}
		}
	}
	ints(r.Start.X, r.Start.Y, r.End.X, r.End.Y)
	points(r.SolutionPath)
	if r.Rooms == nil {
		ints(-1)
	}
	ints(len(r.Rooms))
	for _, room := range r.Rooms {
		ints(room.X, room.Y, room.Width, room.Height)
		points(room.Entries)
	}
	return b
}

// TestDistancesCountTheStepsAlongThePassages: a passage's distance is its steps from
// the cell along passages, round a wall, and a wall or a cell cut off is -1.
func TestDistancesCountTheStepsAlongThePassages(t *testing.T) {
	grid := [][]bool{
		{Passage, Wall, Passage, Wall},
		{Passage, Wall, Passage, Wall},
		{Passage, Passage, Passage, Wall},
		{Wall, Wall, Wall, Passage},
	}
	got := Distances(grid, Point{0, 0})
	want := []int{0, -1, 6, -1, 1, -1, 5, -1, 2, 3, 4, -1, -1, -1, -1, -1}
	if !slices.Equal(got, want) {
		t.Fatalf("distances %v, want %v", got, want)
	}
}

// lift is a flat config as a volume's, its depth left unset
func lift(c Config) Config3 {
	deep := Config3{
		Width: c.Width, Height: c.Height, Braiding: c.Braiding, RemoveBorders: c.RemoveBorders, Rng: c.Rng,
		RoomCount: c.RoomCount, DefaultRoomWidth: c.DefaultRoomWidth, DefaultRoomHeight: c.DefaultRoomHeight,
	}
	if c.StartPos != nil {
		deep.StartPos = &Point3{X: c.StartPos.X, Y: c.StartPos.Y}
	}
	if c.EndPos != nil {
		deep.EndPos = &Point3{X: c.EndPos.X, Y: c.EndPos.Y}
	}
	for _, r := range c.Rooms {
		deep.Rooms = append(deep.Rooms, RoomSpec3{CenterX: r.CenterX, CenterY: r.CenterY, Width: r.Width, Height: r.Height})
	}
	return deep
}

// lifted is a flat result as the result of a volume one layer deep
func lifted(r Result) Result3 {
	deep := func(ps []Point) []Point3 {
		if ps == nil {
			return nil
		}
		out := make([]Point3, len(ps))
		for i, p := range ps {
			out[i] = Point3{X: p.X, Y: p.Y}
		}
		return out
	}
	v := Result3{Grid: [][][]bool{r.Grid}, SolutionPath: deep(r.SolutionPath), Rooms: []RoomResult3{}}
	v.Start, v.End = Point3{X: r.Start.X, Y: r.Start.Y}, Point3{X: r.End.X, Y: r.End.Y}
	for _, room := range r.Rooms {
		v.Rooms = append(v.Rooms, RoomResult3{Entries: deep(room.Entries), X: room.X, Y: room.Y, Width: room.Width, Height: room.Height, Depth: 1})
	}
	return v
}

// appendResult3 appends every field of r, a nil slice apart from an empty one
func appendResult3(b []byte, r Result3) []byte {
	ints := func(v ...int) {
		for _, n := range v {
			b = binary.AppendVarint(b, int64(n))
		}
	}
	points := func(ps []Point3) {
		if ps == nil {
			ints(-1)
			return
		}
		ints(len(ps))
		for _, p := range ps {
			ints(p.X, p.Y, p.Z)
		}
	}
	ints(len(r.Grid))
	for _, layer := range r.Grid {
		ints(len(layer))
		for _, row := range layer {
			ints(len(row))
			for _, wall := range row {
				if wall {
					b = append(b, 1)
				} else {
					b = append(b, 0)
				}
			}
		}
	}
	ints(r.Start.X, r.Start.Y, r.Start.Z, r.End.X, r.End.Y, r.End.Z)
	points(r.SolutionPath)
	if r.Rooms == nil {
		ints(-1)
	}
	ints(len(r.Rooms))
	for _, room := range r.Rooms {
		ints(room.X, room.Y, room.Z, room.Width, room.Height, room.Depth)
		points(room.Entries)
	}
	if r.Corridors == nil {
		ints(-1)
	}
	ints(len(r.Corridors))
	for _, c := range r.Corridors {
		ints(c.From, c.To)
		points(c.Cells)
	}
	return b
}

// Each shape and stream of the flat digest is laid flat and as a volume with no
// depth: the two results and the two streams after are the same, so a volume
// one layer deep takes every step and every draw of the flat maze
func TestAVolumeOneLayerDeepIsTheFlatMaze(t *testing.T) {
	for i, s := range shapes {
		if got, want := appendResult3(nil, Generate3(lift(s))), appendResult3(nil, lifted(Generate(s))); !slices.Equal(got, want) {
			t.Errorf("shape %d on the fixed stream: the volume one layer deep is not the flat maze", i)
		}
		for seed := range uint64(8) {
			flat, deep := rand.NewPCG(seed, uint64(i)), rand.NewPCG(seed, uint64(i))
			s.Rng = rand.New(flat)
			want := appendResult3(nil, lifted(Generate(s)))
			s.Rng = rand.New(deep)
			got := appendResult3(nil, Generate3(lift(s)))
			want, _ = flat.AppendBinary(want)
			got, _ = deep.AppendBinary(got)
			if !slices.Equal(got, want) {
				t.Errorf("shape %d seed %d: the volume one layer deep is not the flat maze", i, seed)
			}
		}
	}
}

// volumes span both ways of laying one: a maze plain, braided round rooms,
// with its borders removed round given rooms, one over the start, and from a
// clamped start that carves nothing; then corridors straight and winding,
// through a volume and across one layer, more of them than pairs, and with the
// start or the end given, in a room or in rock
var volumes = []Config3{
	{Width: 13, Height: 9, Depth: 7},
	{Width: 25, Height: 17, Depth: 13, Braiding: 0.4, RoomCount: 4, DefaultRoomWidth: 5, DefaultRoomHeight: 5, DefaultRoomDepth: 3},
	{Width: 21, Height: 21, Depth: 11, Braiding: 1, RemoveBorders: true, RoomCount: 3, Rooms: []RoomSpec3{
		{CenterX: 11, CenterY: 11, CenterZ: 5, Width: 7, Height: 5, Depth: 3}, {Width: 3, Height: 3, Depth: 3}, {CenterX: 19, CenterY: 3, CenterZ: 9},
	}, StartPos: &Point3{X: 11, Y: 11, Z: 5}, EndPos: &Point3{X: 20, Y: 19, Z: 9}},
	{Width: 21, Height: 11, Depth: 9, Braiding: 0.6, RoomCount: 1, StartPos: &Point3{X: -4, Y: 500, Z: 3}, EndPos: &Point3{X: 10, Y: 4, Z: 4}},
	{Width: 25, Height: 17, Depth: 25, RoomCount: 6, DefaultRoomWidth: 5, DefaultRoomHeight: 5, DefaultRoomDepth: 5, Corridors: 10},
	{Width: 25, Height: 17, Depth: 25, RoomCount: 6, DefaultRoomWidth: 5, DefaultRoomHeight: 5, DefaultRoomDepth: 5, Corridors: 10, Winding: 0.6},
	{Width: 61, Height: 31, RemoveBorders: true, RoomCount: 5, DefaultRoomWidth: 9, DefaultRoomHeight: 5, Corridors: 30, Winding: 1},
	{Width: 21, Height: 13, Depth: 15, RoomCount: 3, Rooms: []RoomSpec3{
		{CenterX: 7, CenterY: 5, CenterZ: 5, Width: 5, Height: 3, Depth: 5}, {CenterX: 15, CenterY: 7, CenterZ: 11, Width: 3, Height: 3, Depth: 3},
	}, Corridors: 2, Winding: 0.3, EndPos: &Point3{X: 14, Y: 6, Z: 10}},
	{Width: 21, Height: 13, Depth: 15, RemoveBorders: true, RoomCount: 4, Rooms: []RoomSpec3{
		{CenterX: 7, CenterY: 5, CenterZ: 5, Width: 5, Height: 3, Depth: 5}, {CenterX: 15, CenterY: 7, CenterZ: 11, Width: 3, Height: 3, Depth: 3},
	}, Corridors: 4, StartPos: &Point3{X: 14, Y: 6, Z: 10}},
	{Width: 15, Height: 11, Depth: 9, RoomCount: 2, Corridors: 1, StartPos: &Point3{X: 1, Y: 1, Z: 1}, EndPos: &Point3{X: 13, Y: 9, Z: 8}},
}

// The digest pins every field of each result and where the caller's stream
// stands after it, as the flat one does: from here on a seed names a cave, and
// a change to either moves every cave recorded
func TestAVolumeIsFixedByItsConfigAndSeed(t *testing.T) {
	h := fnv.New64a()
	for i, s := range volumes {
		h.Write(appendResult3(nil, Generate3(s)))
		for seed := range uint64(8) {
			src := rand.NewPCG(seed, uint64(i))
			s.Rng = rand.New(src)
			b := appendResult3(nil, Generate3(s))
			b, _ = src.AppendBinary(b)
			h.Write(b)
		}
	}
	if got, want := h.Sum64(), uint64(0x1297927191a18ab6); got != want {
		t.Fatalf("volume digest %#x, want %#x", got, want)
	}
}

// With no rooms and no braiding the passages are a tree over the nodes: every
// node open, every passage reached from the start, and one passage fewer than
// twice the nodes, since each node but the first came with the link to it
func TestAPerfectMazeReachesEveryNodeOneWay(t *testing.T) {
	const cols, rows, layers = 13, 9, 7
	for seed := range uint64(16) {
		r := Generate3(Config3{Width: cols, Height: rows, Depth: layers, Rng: rand.New(rand.NewPCG(seed, 1))})
		nodes, passages := 0, 0
		for i, d := range Distances3(r.Grid, r.Start) {
			x, y, z := i%cols, i/cols%rows, i/(cols*rows)
			wall := r.Grid[z][y][x]
			if x%2 == 1 && y%2 == 1 && z%2 == 1 {
				nodes++
				if wall {
					t.Fatalf("seed %d: the node %d,%d,%d is a wall", seed, x, y, z)
				}
			}
			if !wall {
				passages++
				if d < 0 {
					t.Fatalf("seed %d: the passage %d,%d,%d is cut off from the start", seed, x, y, z)
				}
			}
		}
		if passages != 2*nodes-1 {
			t.Fatalf("seed %d: %d passages over %d nodes, want %d", seed, passages, nodes, 2*nodes-1)
		}
	}
}

// However the rooms fall, none is left cut off, by a maze round them or by
// corridors enough to span them: every cell of every room placed is reached
// from the start
func TestEveryRoomIsReached(t *testing.T) {
	modes := []Config3{
		{Width: 25, Height: 17, Depth: 13, RoomCount: 5, DefaultRoomWidth: 5, DefaultRoomHeight: 5, DefaultRoomDepth: 3},
		{Width: 25, Height: 17, Depth: 13, Braiding: 0.5, RemoveBorders: true, RoomCount: 5, DefaultRoomWidth: 7, DefaultRoomHeight: 3, DefaultRoomDepth: 5},
		{Width: 25, Height: 17, Depth: 25, RoomCount: 6, DefaultRoomWidth: 5, DefaultRoomHeight: 5, DefaultRoomDepth: 5, Corridors: 5},
		{Width: 25, Height: 17, Depth: 25, RemoveBorders: true, RoomCount: 6, DefaultRoomWidth: 5, DefaultRoomHeight: 5, DefaultRoomDepth: 5, Corridors: 10, Winding: 1},
		{Width: 61, Height: 31, RoomCount: 6, DefaultRoomWidth: 9, DefaultRoomHeight: 5, Corridors: 8, Winding: 0.5},
	}
	for m, cfg := range modes {
		rooms := 0
		for seed := range uint64(64) {
			cfg.Rng = rand.New(rand.NewPCG(seed, uint64(m)))
			r := Generate3(cfg)
			rows, cols := len(r.Grid[0]), len(r.Grid[0][0])
			dist := Distances3(r.Grid, r.Start)
			for i, room := range r.Rooms {
				for z := room.Z; z < room.Z+room.Depth; z++ {
					for y := room.Y; y < room.Y+room.Height; y++ {
						for x := room.X; x < room.X+room.Width; x++ {
							if dist[(z*rows+y)*cols+x] < 0 {
								t.Fatalf("mode %d seed %d: room %d is cut off from the start at %d,%d,%d", m, seed, i, x, y, z)
							}
						}
					}
				}
			}
			rooms += len(r.Rooms)
		}
		if rooms == 0 {
			t.Fatalf("mode %d placed no room in any seed", m)
		}
	}
}

// Between corridors every open cell is a room's or a corridor's. A corridor is
// a chain of single steps through no room, from a wall of the room it leaves
// to a wall of the room it reaches, and each end is listed once among its
// room's entries. There are as many as were asked for while pairs last.
func TestCorridorsJoinTheirRoomsAndNothingElse(t *testing.T) {
	modes := []Config3{
		{Width: 25, Height: 17, Depth: 25, RoomCount: 6, DefaultRoomWidth: 5, DefaultRoomHeight: 5, DefaultRoomDepth: 5, Corridors: 10},
		{Width: 25, Height: 17, Depth: 25, RoomCount: 4, DefaultRoomWidth: 3, DefaultRoomHeight: 5, DefaultRoomDepth: 7, Corridors: 40, Winding: 1},
		{Width: 61, Height: 31, RoomCount: 6, DefaultRoomWidth: 9, DefaultRoomHeight: 5, Corridors: 3, Winding: 0.5},
	}
	for m, cfg := range modes {
		for seed := range uint64(32) {
			cfg.Rng = rand.New(rand.NewPCG(seed, uint64(m)))
			r := Generate3(cfg)
			room := func(p Point3) int {
				return slices.IndexFunc(r.Rooms, func(o RoomResult3) bool {
					return p.X >= o.X && p.X < o.X+o.Width && p.Y >= o.Y && p.Y < o.Y+o.Height && p.Z >= o.Z && p.Z < o.Z+o.Depth
				})
			}
			beside := func(p Point3, of int) bool {
				return slices.ContainsFunc([]Point3{{p.X - 1, p.Y, p.Z}, {p.X + 1, p.Y, p.Z}, {p.X, p.Y - 1, p.Z}, {p.X, p.Y + 1, p.Z}, {p.X, p.Y, p.Z - 1}, {p.X, p.Y, p.Z + 1}},
					func(n Point3) bool { return room(n) == of })
			}

			dug := map[Point3]bool{}
			entries := make([][]Point3, len(r.Rooms))
			for i, c := range r.Corridors {
				for n, p := range c.Cells {
					dx, dy, dz := p.X-c.Cells[max(n-1, 0)].X, p.Y-c.Cells[max(n-1, 0)].Y, p.Z-c.Cells[max(n-1, 0)].Z
					if r.Grid[p.Z][p.Y][p.X] || room(p) >= 0 || dx*dx+dy*dy+dz*dz != min(n, 1) {
						t.Fatalf("mode %d seed %d: corridor %d breaks at its cell %d, %v", m, seed, i, n, p)
					}
					dug[p] = true
				}
				for end, p := range map[int]Point3{c.From: c.Cells[0], c.To: c.Cells[len(c.Cells)-1]} {
					if !beside(p, end) {
						t.Fatalf("mode %d seed %d: corridor %d ends at %v, away from its room %d", m, seed, i, p, end)
					}
					if !slices.Contains(entries[end], p) {
						entries[end] = append(entries[end], p)
					}
				}
			}
			for i, o := range r.Rooms {
				if !slices.Equal(o.Entries, entries[i]) {
					t.Fatalf("mode %d seed %d: room %d lists the entries %v, its corridors end at %v", m, seed, i, o.Entries, entries[i])
				}
			}
			for z, layer := range r.Grid {
				for y, row := range layer {
					for x, wall := range row {
						if p := (Point3{x, y, z}); !wall && room(p) < 0 && !dug[p] {
							t.Fatalf("mode %d seed %d: %v is open, and no room's or corridor's", m, seed, p)
						}
					}
				}
			}
			if pairs := len(r.Rooms) * (len(r.Rooms) - 1) / 2; len(r.Corridors) != min(cfg.Corridors, pairs) {
				t.Fatalf("mode %d seed %d: %d corridors between %d rooms, want %d", m, seed, len(r.Corridors), len(r.Rooms), min(cfg.Corridors, pairs))
			}
		}
	}
}

// Whatever is asked for, small: no panic; the borders stand, but for a given
// end's own cell, unless they are removed or the start is given, which can
// leave a room to dig its own way out; and a way, where one is found, runs
// from the start to the end by single steps through passages
func FuzzGenerate3(f *testing.F) {
	f.Add(uint64(1), uint8(21), uint8(11), uint8(0), uint8(0), uint8(0), uint8(0), uint8(0), false, int64(0), int64(0), int64(0))
	f.Add(uint64(2), uint8(13), uint8(9), uint8(7), uint8(0x2a), uint8(0), uint8(120), uint8(0), true, int64(0), int64(0), int64(0))
	f.Add(uint64(3), uint8(25), uint8(17), uint8(11), uint8(0x2e), uint8(9), uint8(0), uint8(128), false, int64(0), int64(0), int64(0))
	f.Add(uint64(4), uint8(17), uint8(17), uint8(9), uint8(3), uint8(0), uint8(255), uint8(0), false, int64(0x050301), int64(0x7f7f7f), int64(0x0505050b0b0b))
	f.Add(uint64(5), uint8(21), uint8(13), uint8(9), uint8(0x13), uint8(0), uint8(100), uint8(0), false, int64(0), int64(0x7f007f), int64(0x03030507077f))
	f.Fuzz(func(t *testing.T, seed uint64, width, height, depth, rooms, corridors, braiding, winding uint8, open bool, start, end, room int64) {
		part := func(v int64, n int) int { return int(int8(v >> (8 * n))) }
		point := func(v int64) *Point3 {
			if v == 0 {
				return nil
			}
			return &Point3{X: part(v, 0), Y: part(v, 1), Z: part(v, 2)}
		}
		side := int(rooms >> 3 % 8)
		cfg := Config3{
			Width: int(width % 32), Height: int(height % 32), Depth: int(depth % 12),
			Braiding: float64(braiding) / 255, RemoveBorders: open, StartPos: point(start), EndPos: point(end),
			Rng:       rand.New(rand.NewPCG(seed, 0)),
			RoomCount: int(rooms % 8), DefaultRoomWidth: side, DefaultRoomHeight: side, DefaultRoomDepth: side,
			Corridors: int(corridors % 12), Winding: float64(winding) / 255,
		}
		if room != 0 {
			cfg.Rooms = []RoomSpec3{{
				CenterX: part(room, 0), CenterY: part(room, 1), CenterZ: part(room, 2),
				Width: part(room, 3), Height: part(room, 4), Depth: part(room, 5),
			}}
		}
		r := Generate3(cfg)

		layers, rows, cols := len(r.Grid), len(r.Grid[0]), len(r.Grid[0][0])
		for i, wall := range slices.Concat(slices.Concat(r.Grid...)...) {
			x, y, z := i%cols, i/cols%rows, i/(cols*rows)
			border := x == 0 || x == cols-1 || y == 0 || y == rows-1 || layers > 1 && (z == 0 || z == layers-1)
			if border && !wall && !open && start == 0 && (Point3{x, y, z}) != r.End {
				t.Fatalf("the border is open at %d,%d,%d", x, y, z)
			}
		}
		at := r.Start
		for i, p := range r.SolutionPath {
			dx, dy, dz := p.X-at.X, p.Y-at.Y, p.Z-at.Z
			if r.Grid[p.Z][p.Y][p.X] || dx*dx+dy*dy+dz*dz != min(i, 1) {
				t.Fatalf("the way breaks at its cell %d, %v after %v", i, p, at)
			}
			at = p
		}
		if r.SolutionPath != nil && at != r.End {
			t.Fatalf("the way stops at %v, short of the end %v", at, r.End)
		}
	})
}

// The volume a cave is cut from, laid once as a maze and once as rooms joined
// by winding corridors; each op reseeds the stream
func BenchmarkGenerate3(b *testing.B) {
	for _, mode := range []struct {
		name string
		cfg  Config3
	}{
		{"25x17x25/maze", Config3{Width: 25, Height: 17, Depth: 25}},
		{"25x17x25/rooms-corridors", Config3{
			Width: 25, Height: 17, Depth: 25, RoomCount: 6, DefaultRoomWidth: 5, DefaultRoomHeight: 5, DefaultRoomDepth: 5,
			Corridors: 10, Winding: 0.5,
		}},
	} {
		b.Run(mode.name, func(b *testing.B) {
			src := rand.NewPCG(1, 2)
			mode.cfg.Rng = rand.New(src)
			for b.Loop() {
				src.Seed(1, 2)
				Generate3(mode.cfg)
			}
		})
	}
}
