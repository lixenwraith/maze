package maze

func (v *volume) fill(lo, size [3]int, wall bool) {
	for z := lo[2]; z < lo[2]+size[2]; z++ {
		for y := lo[1]; y < lo[1]+size[1]; y++ {
			row := v.cells[v.index([3]int{lo[0], y, z}):][:size[0]]
			for x := range row {
				row[x] = wall
			}
		}
	}
}

// shell sets the outermost cells: both faces of every axis with borders
func (v *volume) shell(wall bool) {
	for a := range v.axes {
		face := v.size
		face[a] = 1
		var far [3]int
		far[a] = v.size[a] - 1
		v.fill([3]int{}, face, wall)
		v.fill(far, face, wall)
	}
}

// backtrack carves the maze as one walk from the start: a jump of two cells to
// a wall within the borders, the cell between opened too, and where no jump is
// left a step back along the one that led here, which via keeps per cell. The
// shell stands open meanwhile: a jump past the borders from within them lands
// on it or off the array, so off the start a jump is tested by its cell alone.
func (v *volume) backtrack(via []uint8) {
	cells, steps := v.cells, v.step[:2*v.axes]
	var jumps [len(ways)]int
	var within [len(ways)]bool // whether a jump each way from the start lands within the borders
	for k, w := range ways[:len(steps)] {
		to := v.start
		to[w.axis] += 2 * w.sign
		within[k] = v.inside(to)
	}
	home := v.index(v.start)
	v.shell(Passage)
	cells[home] = Passage

	for i := home; ; {
		n := 0
		for k, s := range steps {
			if j := i + 2*s; (i != home || within[k]) && uint(j) < uint(len(cells)) {
				jumps[n] = k
				if cells[j] == Wall {
					n++
				}
			}
		}
		if n > 0 {
			k := jumps[v.rng.IntN(n)]
			cells[i+steps[k]] = Passage
			i += 2 * steps[k]
			cells[i] = Passage
			via[i] = uint8(k)
		} else if i == home {
			break
		} else {
			i -= 2 * steps[via[i]]
		}
	}
	v.shell(Wall)
	cells[home] = Passage
}

// braid makes loops: each dead end among the nodes, at the given chance, has
// one wall opened toward a passage two cells off, drawn from those that may go
func (v *volume) braid(chance float64) {
	cells, steps := v.cells, v.step[:2*v.axes]
	rim := v.axes - 2
	var walls [len(ways)]int
	for z := rim; z < v.size[2]-rim; z += 2 {
		for y := 1; y < v.size[1]-1; y += 2 {
			i := v.index([3]int{1, y, z})
			for x := 1; x < v.size[0]-1; x, i = x+2, i+2 {
				if cells[i] == Wall {
					continue
				}
				shut := 0
				for _, s := range steps {
					if cells[i+s] == Wall {
						shut++
					}
				}
				if shut != len(steps)-1 || v.rng.Float64() >= chance {
					continue
				}

				n := 0
				for k, w := range ways[:len(steps)] {
					wall := [3]int{x, y, z}
					wall[w.axis] += w.sign
					if far := wall[w.axis] + w.sign; far < 0 || far >= v.size[w.axis] {
						continue
					}
					j := i + steps[k]
					if cells[j+steps[k]] == Passage && cells[j] == Wall && v.removable(j, wall) {
						walls[n] = j
						n++
					}
				}
				if n > 0 {
					cells[walls[v.rng.IntN(n)]] = Passage
				}
			}
		}
	}
}

// removable reports whether the wall at i, a cell within the borders, may go:
// not if that opens a plaza, a 2x2 square of passages in any plane, nor if it
// leaves a wall beside it with no wall of its own beside. Only a second step
// the same way can leave the grid.
func (v *volume) removable(i int, c [3]int) bool {
	cells, steps := v.cells, v.step[:2*v.axes]
	for a, sa := range steps {
		for _, sb := range steps[(a|1)+1:] {
			if cells[i+sa] == Passage && cells[i+sb] == Passage && cells[i+sa+sb] == Passage {
				return false
			}
		}
	}
	for k, w := range ways[:len(steps)] {
		n := i + steps[k]
		if cells[n] == Passage {
			continue
		}
		far := c[w.axis] + 2*w.sign
		held := far >= 0 && far < v.size[w.axis] && cells[n+steps[k]] == Wall
		for k2 := 0; !held && k2 < len(steps); k2++ {
			held = k2/2 != k/2 && cells[n+steps[k2]] == Wall
		}
		if !held {
			return false
		}
	}
	return true
}
