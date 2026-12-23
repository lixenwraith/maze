package maze

import (
	"cmp"
	"math"
	"slices"
)

// router finds the cheapest way between two rooms over the nodes, the cells a
// maze's passages would meet at. Its maps are laid out over the nodes alone,
// and an infinite cost bars a room's nodes and the spare ones alike.
type router struct {
	layout
	cost  []float64 // of entering each node
	dist  []float64 // of the cheapest way found to each node
	from  []uint8   // the way that led to each node; len(ways) more, by the way out of its face, for a door of the first room
	goal  []uint8   // one more than the way out of the second room's face, for each node that is a door of it
	queue []reach
	trail []int
}

// reach is a node and the cost of a way to it. The queue hands the cheapest
// out first, the lower node of two equally cheap, so that a route is fixed.
type reach struct {
	cost float64
	node int
}

func (a reach) before(b reach) bool {
	return a.cost < b.cost || a.cost == b.cost && a.node < b.node
}

// route joins the rooms by corridors in a maze's place: count pairs of rooms,
// each dug along the cheapest way between a door of the one and a door of the
// other. A node costs 1, up to 8 more of the pair's own noise as winding
// rises, and a charge where an earlier corridor already runs.
func (v *volume) route(count int, winding float64) {
	pairs := v.plan(count)
	v.corridors = make([]Corridor3, 0, len(pairs))
	if len(pairs) == 0 {
		return
	}

	r := router{layout: newLayout(v.size[0]/2, v.size[1]/2, max(v.size[2]/2, 1))}
	costs, marks := make([]float64, 2*r.cells), make([]uint8, 2*r.cells)
	r.cost, r.dist, r.from, r.goal = costs[:r.cells], costs[r.cells:], marks[:r.cells], marks[r.cells:]
	inf := math.Inf(1)
	for i := range r.cost {
		r.cost[i] = inf
	}

	winding = min(max(winding, 0), 1)
	crossing := float64(4 * (v.size[0] + v.size[1] + v.size[2]))
	rim := v.axes - 2
	for n, pair := range pairs {
		for z := rim; z < v.size[2]-rim; z += 2 {
			for y := 1; y < v.size[1]-1; y += 2 {
				for x := 1; x < v.size[0]-1; x += 2 {
					cost := 1.0
					if winding > 0 {
						// The conversion keeps the product from fusing with the sum, which rounds apart on some machines
						cost += float64(winding * 8 * v.rng.Float64())
					}
					node := r.at([3]int{x / 2, y / 2, z / 2})
					if open := v.cells[v.index([3]int{x, y, z})] == Passage; open && (n == 0 || r.cost[node] == inf) {
						cost = inf // open before any corridor was dug: a room's node, barred for good
					} else if open {
						cost += crossing
					}
					r.cost[node] = cost
				}
			}
		}
		if node, ok := r.find(v, &v.rooms[pair[0]], &v.rooms[pair[1]]); ok {
			v.dig(&r, node, pair)
		}
	}
}

// plan lists the pairs of rooms to join, count at most: a tree over the rooms
// first, grown from room 0 by the room nearest to it each time, then the pairs
// left over, nearest first. Distance is between centers, and of two pairs
// equally near the one with the lower rooms comes first.
func (v *volume) plan(count int) [][2]int {
	rooms := len(v.rooms)
	if rooms < 2 {
		return nil
	}
	apart := func(a, b int) int {
		d := 0
		for i := range 3 {
			// Twice each center, so that no half is lost
			side := 2*(v.rooms[a].lo[i]-v.rooms[b].lo[i]) + v.rooms[a].size[i] - v.rooms[b].size[i]
			d += side * side
		}
		return d
	}

	pairs := make([][2]int, 0, min(count, rooms*(rooms-1)/2))
	near := make([]int, rooms) // the room in the tree nearest to each; once joined, the room it was joined to
	joined := make([]bool, rooms)
	joined[0] = true
	for len(pairs) < min(count, rooms-1) {
		next := -1
		for r := range rooms {
			if !joined[r] && (next < 0 || apart(near[r], r) < apart(near[next], next)) {
				next = r
			}
		}
		pairs = append(pairs, [2]int{near[next], next})
		joined[next] = true
		for r := range rooms {
			if joined[r] {
				continue
			}
			if d, held := apart(next, r), apart(near[r], r); d < held || d == held && next < near[r] {
				near[r] = next
			}
		}
	}
	if count <= len(pairs) {
		return pairs
	}

	type span struct{ apart, a, b int }
	rest := make([]span, 0, rooms*(rooms-1)/2-len(pairs))
	for a := range rooms {
		for b := a + 1; b < rooms; b++ {
			if near[a] != b && near[b] != a {
				rest = append(rest, span{apart(a, b), a, b})
			}
		}
	}
	slices.SortStableFunc(rest, func(x, y span) int { return cmp.Compare(x.apart, y.apart) })
	for _, s := range rest[:min(len(rest), count-len(pairs))] {
		pairs = append(pairs, [2]int{s.a, s.b})
	}
	return pairs
}

// node is the place in the router's maps of the node at a cell, and cell the
// other way round
func (r *router) node(v *volume, cell int) int {
	c := v.at(cell)
	return r.at([3]int{c[0] / 2, c[1] / 2, c[2] / 2})
}

func (r *router) cell(v *volume, node int) int {
	node -= r.lead
	return v.index([3]int{2*(node%r.width) + 1, 2*(node%r.slab/r.width) + 1, 2*(node/r.slab) + v.axes - 2})
}

// find searches from every door of a for the cheapest way to a door of b, and
// returns the door node of b it ends at. A door is a node two cells out from a
// node of a face; the gap kept between rooms leaves none inside another room.
func (r *router) find(v *volume, a, b *room) (int, bool) {
	inf := math.Inf(1)
	for i := range r.dist {
		r.dist[i] = inf
	}
	clear(r.goal)
	v.faces(b, 2, func(k, wall int) {
		r.goal[r.node(v, wall+v.step[k])] = uint8(k) + 1
	})
	r.queue = r.queue[:0]
	v.faces(a, 2, func(k, wall int) {
		node := r.node(v, wall+v.step[k])
		r.dist[node], r.from[node] = r.cost[node], uint8(len(ways)+k)
		r.push(reach{r.cost[node], node})
	})

	for len(r.queue) > 0 {
		at := r.pop()
		if at.cost > r.dist[at.node] {
			continue
		}
		if r.goal[at.node] != 0 {
			return at.node, true
		}
		for k, move := range r.move[:r.ways] {
			if cost := at.cost + r.cost[at.node+move]; cost < r.dist[at.node+move] {
				r.dist[at.node+move], r.from[at.node+move] = cost, uint8(k)
				r.push(reach{cost, at.node + move})
			}
		}
	}
	return 0, false
}

func (r *router) push(n reach) {
	r.queue = append(r.queue, n)
	for i := len(r.queue) - 1; i > 0 && n.before(r.queue[(i-1)/2]); i = (i - 1) / 2 {
		r.queue[i], r.queue[(i-1)/2] = r.queue[(i-1)/2], n
	}
}

func (r *router) pop() reach {
	top, last := r.queue[0], r.queue[len(r.queue)-1]
	r.queue = r.queue[:len(r.queue)-1]
	i := 0
	for {
		child := 2*i + 1
		if child+1 < len(r.queue) && r.queue[child+1].before(r.queue[child]) {
			child++
		}
		if child >= len(r.queue) || !r.queue[child].before(last) {
			break
		}
		r.queue[i] = r.queue[child]
		i = child
	}
	if len(r.queue) > 0 {
		r.queue[i] = last
	}
	return top
}

// dig opens the corridor the search found, back from the door node of the
// second room it ended at: each room's wall before its door, the nodes, and
// the walls between them. A wall already open is that room's entry already.
func (v *volume) dig(r *router, node int, pair [2]int) {
	cell := r.cell(v, node)
	r.trail = append(r.trail[:0], cell-v.step[r.goal[node]-1])
	for {
		k := int(r.from[node])
		if k >= len(ways) {
			r.trail = append(r.trail, cell, cell-v.step[k-len(ways)])
			break
		}
		r.trail = append(r.trail, cell, cell-v.step[k])
		cell -= 2 * v.step[k]
		node -= r.move[k]
	}

	last := len(r.trail) - 1
	for i, wall := range [2]int{r.trail[last], r.trail[0]} {
		if room := &v.rooms[pair[i]]; v.cells[wall] == Wall {
			room.entries = append(room.entries, wall)
		}
	}
	cells := make([]Point3, len(r.trail))
	for i, cell := range r.trail {
		v.cells[cell] = Passage
		c := v.at(cell)
		cells[last-i] = Point3{c[0], c[1], c[2]}
	}
	v.corridors = append(v.corridors, Corridor3{From: pair[0], To: pair[1], Cells: cells})
}
