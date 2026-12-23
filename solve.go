package maze

import (
	"iter"
	"slices"
)

// layout places a grid in an array with a spare cell after every row, a spare
// row after every layer, and as much again before the first cell and after the
// last. A search keeps there what stops it, so none of its steps is tested
// against the bounds of the grid.
type layout struct {
	width int    // a row and its spare cell
	slab  int    // a layer and its spare row
	lead  int    // the spare cells before the first cell
	cells int    // the length of the array
	move  [6]int // one cell each way
	ways  int    // 4 over one layer, else 6
}

func newLayout(cols, rows, layers int) layout {
	l := layout{width: cols + 1, ways: 4}
	l.slab, l.lead = l.width*rows, l.width
	if layers > 1 {
		l.ways = 6
		l.slab += l.width
		l.lead = l.slab
	}
	l.cells = 2*l.lead + layers*l.slab
	l.move = [6]int{-l.width, l.width, -1, 1, -l.slab, l.slab}
	return l
}

func (l *layout) at(c [3]int) int {
	return l.lead + c[2]*l.slab + c[1]*l.width + c[0]
}

// flood is the map a search spreads over the passages: a byte a cell, zero
// where the search cannot go
type flood struct {
	layout
	mark []uint8
}

// What a cell's mark says, when it is not the zero of a wall
const (
	unreached = 1 + iota
	origin    // the search began here
	reached   // reached+k: the search came by way k
)

func newFlood(cols, rows, layers int) flood {
	f := flood{layout: newLayout(cols, rows, layers)}
	f.mark = make([]uint8, f.cells)
	return f
}

// admit opens the passages of one row to the search
func (f *flood) admit(y, z int, row []bool) {
	marks := f.mark[f.at([3]int{0, y, z}):][:f.width-1]
	for x, wall := range row[:min(len(row), len(marks))] {
		var mark uint8
		if !wall {
			mark = unreached
		}
		marks[x] = mark
	}
}

// spread searches out from a cell, level by level, marking each passage with
// the way that first reached it, until it comes to the mark goal: it returns
// the steps to there, or -1. With a dist, each mark reached gets its level
// there. A level is written out with no branch on what a neighbor is, a wall
// or a passage.
func (f *flood) spread(from [3]int, goal int, dist []int) int {
	at := f.at(from)
	if f.mark[at] != unreached {
		return -1
	}
	f.mark[at] = origin
	if dist != nil {
		dist[at] = 0
	}
	mark, move := f.mark, f.move[:f.ways]
	level, next := make([]int, 1, 512), make([]int, 512)
	level[0] = at
	for d := 0; len(level) > 0; d++ {
		n := 0
		for _, at := range level {
			if at == goal {
				return d
			}
			if len(next)-n < len(move) {
				next = slices.Grow(next[:n], len(move))
				next = next[:cap(next)]
			}
			for k, m := range move {
				m += at
				var hit uint8
				if mark[m] == unreached {
					hit = 1
				}
				mark[m] += hit * (reached - unreached + uint8(k))
				next[n] = m
				n += int(hit)
			}
		}
		if dist != nil {
			for _, m := range next[:n] {
				dist[m] = d + 1
			}
		}
		level, next = next[:n], level[:cap(level)]
	}
	return -1
}

// steps counts the way from c back to where the search began: -1 when the
// search never reached c
func (f *flood) steps(c [3]int) int {
	at := f.at(c)
	if f.mark[at] < origin {
		return -1
	}
	n := 0
	for ; f.mark[at] != origin; n++ {
		at -= f.move[f.mark[at]-reached]
	}
	return n
}

// trail yields the cells of the way the search found to c, from c back to the
// cell after its origin, each with its count of steps
func (f *flood) trail(c [3]int, steps int) iter.Seq2[int, [3]int] {
	return func(yield func(int, [3]int) bool) {
		for at := f.at(c); steps > 0 && yield(steps, c); steps-- {
			k := f.mark[at] - reached
			at -= f.move[k]
			c[ways[k].axis] -= ways[k].sign
		}
	}
}

// chart readies the search for the volume's cells as they stand
func (v *volume) chart() {
	clear(v.search.mark)
	for i := 0; i < len(v.cells); i += v.size[0] {
		c := v.at(i)
		v.search.admit(c[1], c[2], v.cells[i:i+v.size[0]])
	}
}

// farthestRoom is the center of the room farthest from the start along the
// passages, the first of those equally far; a room out of reach counts as
// nearer than any within it
func (v *volume) farthestRoom() [3]int {
	v.chart()
	v.search.spread(v.start, -1, nil)
	far, steps := 0, -1
	for i := range v.rooms {
		if n := v.search.steps(v.rooms[i].center()); n > steps {
			far, steps = i, n
		}
	}
	return v.rooms[far].center()
}

// Distances is each cell's steps from from along the grid's passages, row after
// row, -1 for a wall and for a passage from never reaches
func Distances(grid [][]bool, from Point) []int {
	return Distances3([][][]bool{grid}, Point3{X: from.X, Y: from.Y})
}

// Distances3 is Distances through a volume, layer after layer: the cell at
// x, y, z is at (z*rows + y)*cols + x
func Distances3(grid [][][]bool, from Point3) []int {
	layers, rows, cols := len(grid), 0, 0
	if layers > 0 {
		rows = len(grid[0])
	}
	if rows > 0 {
		cols = len(grid[0][0])
	}
	cells := layers * rows * cols
	if from.X < 0 || from.Y < 0 || from.Z < 0 || from.X >= cols || from.Y >= rows || from.Z >= layers {
		return slices.Repeat([]int{-1}, cells)
	}
	f := newFlood(cols, rows, layers)
	for z, layer := range grid {
		for y, row := range layer[:min(len(layer), rows)] {
			f.admit(y, z, row)
		}
	}
	// The search writes a distance where the mark is, so the rows are closed up after it
	dist := slices.Repeat([]int{-1}, f.cells)
	f.spread([3]int{from.X, from.Y, from.Z}, -1, dist)
	for row := range layers * rows {
		copy(dist[row*cols:(row+1)*cols], dist[f.at([3]int{0, row % rows, row / rows}):])
	}
	return dist[:cells:cells]
}
