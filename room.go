package maze

// room is a box of cells opened before any passage is laid; along an axis
// with borders its corner and size are odd, so its corners fall on passage nodes
type room struct {
	lo, size [3]int
	entries  []int // the wall cells opened into it, as indices
}

func (r *room) center() [3]int {
	return [3]int{r.lo[0] + r.size[0]/2, r.lo[1] + r.size[1]/2, r.lo[2] + r.size[2]/2}
}

func (r *room) holds(c [3]int) bool {
	for a := range c {
		if c[a] < r.lo[a] || c[a] >= r.lo[a]+r.size[a] {
			return false
		}
	}
	return true
}

// placeRooms places the rooms asked for: the given ones first, then random ones
// of the default size until the count is made, each given three tries and
// shrunk between them, the shrinking kept for the rooms after
func (v *volume) placeRooms(cfg Config3) {
	if cfg.RoomCount <= 0 {
		return
	}
	v.rooms = make([]room, 0, min(cfg.RoomCount, len(v.cells)))
	for _, s := range cfg.Rooms[:min(len(cfg.Rooms), cfg.RoomCount)] {
		size := v.roomSize(s.Width, s.Height, s.Depth)
		if center := [3]int{s.CenterX, s.CenterY, s.CenterZ}; center == [3]int{} {
			v.placeAtRandom(size)
		} else {
			v.placeAt(center, size)
		}
	}
	size := v.roomSize(cfg.DefaultRoomWidth, cfg.DefaultRoomHeight, cfg.DefaultRoomDepth)
	for range cfg.RoomCount - len(v.rooms) {
		for range 3 {
			if v.placeAtRandom(size) {
				break
			}
			for a := range v.axes {
				size[a] = ensureOdd(size[a] - 2)
			}
		}
	}
	entries := make([]int, 4*len(v.rooms))
	for i := range v.rooms {
		v.rooms[i].entries = entries[4*i : 4*i : 4*i+4]
	}
}

// roomSize is a size as asked, one cell along a flat axis whatever was asked
func (v *volume) roomSize(width, height, depth int) [3]int {
	size := [3]int{ensureOdd(width), ensureOdd(height), 1}
	if v.axes == 3 {
		size[2] = ensureOdd(depth)
	}
	return size
}

// placeAtRandom draws corners on the nodes, three cells clear of the borders,
// until one keeps the room apart from the others, and gives up after 100
func (v *volume) placeAtRandom(size [3]int) bool {
	var spots [3]int
	for a := range v.axes {
		last := v.size[a] - 3 - size[a]
		if last < 3 {
			return false
		}
		spots[a] = (last-3)/2 + 1
	}
	for range 100 {
		r := room{size: size}
		for a := range v.axes {
			r.lo[a] = 3 + v.rng.IntN(spots[a])*2
		}
		if !v.crowds(r) {
			v.rooms = append(v.rooms, r)
			return true
		}
	}
	return false
}

// placeAt centers a room on a cell: its corner moved onto a node and off the
// near borders, its size cut down to stop two cells short of the far ones. A
// room that still passes the far end of the grid is left out.
func (v *volume) placeAt(center, size [3]int) bool {
	r := room{size: size}
	for a := range v.axes {
		lo := center[a] - (size[a]-1)/2
		if lo%2 == 0 {
			lo--
		}
		// Each test keeps its sum on the grid's side, so no size or center overflows it.
		if lo = max(lo, 3); lo >= v.size[a] {
			return false
		}
		if size[a] > v.size[a]-2-lo {
			r.size[a] = ensureOdd(v.size[a] - 2 - lo)
		}
		if r.size[a] > v.size[a]-lo {
			return false
		}
		r.lo[a] = lo
	}
	if v.crowds(r) {
		return false
	}
	v.rooms = append(v.rooms, r)
	return true
}

// crowds reports whether r lies within three cells of a room already placed
func (v *volume) crowds(r room) bool {
	const gap = 3
	for _, o := range v.rooms {
		apart := false
		for a := range v.axes {
			apart = apart || r.lo[a] >= o.lo[a]+o.size[a]+gap || o.lo[a] >= r.lo[a]+r.size[a]+gap
		}
		if !apart {
			return true
		}
	}
	return false
}

// clearOfRooms moves a start that lies in a room onto a node below it, above it
// where the grid ends too soon below, else onto the first node of the grid
func (v *volume) clearOfRooms(start [3]int) [3]int {
	for _, r := range v.rooms {
		if !r.holds(start) {
			continue
		}
		var node [3]int
		for a := range v.axes {
			node[a] = 1
			start[a] |= 1
		}
		if below := r.lo[1] + r.size[1]; below|1 < v.size[1]-1 {
			start[1] = below | 1
		} else if above := r.lo[1] - 2; above > 0 {
			start[1] = above | 1
		} else {
			return node
		}
		return start
	}
	return start
}

// faces visits the wall cells against each face of r, with the way out through
// them: the faces in the order of the ways, the cells of one in the order of
// their indices, every stride-th along each axis. A face is skipped when the
// grid ends at its wall.
func (v *volume) faces(r *room, stride int, visit func(way, wall int)) {
	for k, w := range ways[:2*v.axes] {
		lo, size := r.lo, r.size
		lo[w.axis]--
		if w.sign > 0 {
			lo[w.axis] += size[w.axis] + 1
		}
		size[w.axis] = 1
		if beyond := lo[w.axis] + w.sign; beyond < 0 || beyond >= v.size[w.axis] {
			continue
		}
		for z := lo[2]; z < lo[2]+size[2]; z += stride {
			for y := lo[1]; y < lo[1]+size[1]; y += stride {
				i := v.index([3]int{lo[0], y, z})
				for x := 0; x < size[0]; x += stride {
					visit(k, i+x)
				}
			}
		}
	}
}

// connectRooms opens each room into the maze: one to four, shuffled, of its
// walls that have a passage on the far side, or the forced entry when none has
func (v *volume) connectRooms() {
	most := 0
	for _, r := range v.rooms {
		cells := 0
		for a := range v.axes {
			cells += 2 * r.size[0] * r.size[1] * r.size[2] / r.size[a]
		}
		most = max(most, cells)
	}
	doors := make([]int, 0, most)
	for i := range v.rooms {
		r := &v.rooms[i]
		doors = doors[:0]
		v.faces(r, 1, func(k, wall int) {
			if v.cells[wall] == Wall && v.cells[wall+v.step[k]] == Passage {
				doors = append(doors, wall)
			}
		})
		if len(doors) > 0 {
			v.rng.Shuffle(len(doors), func(a, b int) { doors[a], doors[b] = doors[b], doors[a] })
			for _, wall := range doors[:1+v.rng.IntN(min(len(doors), 4))] {
				v.cells[wall] = Passage
				r.entries = append(r.entries, wall)
			}
		} else if wall := v.forceEntry(r); wall >= 0 {
			r.entries = append(r.entries, wall)
		}
	}
}

// forceEntry digs straight out from the middle of each face in turn, 20 cells
// at most, until a dig meets a passage: its first cell is the entry, and -1
// says none met one. A dig that meets none stays dug, through a border too.
func (v *volume) forceEntry(r *room) int {
	for k, w := range ways[:2*v.axes] {
		c := r.center()
		c[w.axis] = r.lo[w.axis] - 1
		if w.sign > 0 {
			c[w.axis] = r.lo[w.axis] + r.size[w.axis]
		}
		entry := v.index(c)
		for n := 0; n < 20 && c[w.axis] >= 0 && c[w.axis] < v.size[w.axis]; n++ {
			if v.cells[entry+n*v.step[k]] == Passage {
				return entry
			}
			v.cells[entry+n*v.step[k]] = Passage
			c[w.axis] += w.sign
		}
	}
	return -1
}
