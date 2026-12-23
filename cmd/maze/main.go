// Command maze prints a maze as text, a flat one or a volume layer beside
// layer: walls as █, passages as spaces, room cells as ·, the start as S and
// the end as E. Its flags are the generator's options, and the same flags and
// seed print the same maze.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/lixenwraith/maze"
)

func main() {
	var cfg maze.Config3
	flag.IntVar(&cfg.Width, "w", 41, "width in cells")
	flag.IntVar(&cfg.Height, "h", 21, "height in cells")
	flag.IntVar(&cfg.Depth, "d", 1, "depth in layers; 1 is a flat maze")
	flag.IntVar(&cfg.RoomCount, "rooms", 0, "rooms to place")
	room := flag.String("room", "", "size of a room as WxH or WxHxD; 3 along each axis left out")
	flag.IntVar(&cfg.Corridors, "corridors", 0, "corridors to route between the rooms, in place of a maze")
	flag.Float64Var(&cfg.Winding, "winding", 0, "how far a corridor strays from the shortest way, 0 to 1")
	flag.Float64Var(&cfg.Braiding, "braid", 0, "chance that a dead end is joined into a loop, 0 to 1")
	flag.BoolVar(&cfg.RemoveBorders, "open", false, "open the outermost cells")
	seed := flag.Uint64("seed", 1, "seed of the maze")
	flag.Parse()
	if n, _ := fmt.Sscanf(*room, "%dx%dx%d", &cfg.DefaultRoomWidth, &cfg.DefaultRoomHeight, &cfg.DefaultRoomDepth); n == 0 && *room != "" {
		fmt.Fprintln(os.Stderr, "maze: -room takes a size as WxH or WxHxD")
		os.Exit(2)
	}
	cfg.Rng = rand.New(rand.NewPCG(*seed, 0))

	r := maze.Generate3(cfg)
	layers, rows, cols := len(r.Grid), len(r.Grid[0]), len(r.Grid[0][0])
	glyphs := make([][][]rune, layers)
	for z, layer := range r.Grid {
		glyphs[z] = make([][]rune, rows)
		for y, row := range layer {
			glyphs[z][y] = []rune(strings.Repeat(" ", cols))
			for x, wall := range row {
				if wall {
					glyphs[z][y][x] = '█'
				}
			}
		}
	}
	for _, o := range r.Rooms {
		for z := o.Z; z < o.Z+o.Depth; z++ {
			for y := o.Y; y < o.Y+o.Height; y++ {
				for x := o.X; x < o.X+o.Width; x++ {
					glyphs[z][y][x] = '·'
				}
			}
		}
	}
	glyphs[r.Start.Z][r.Start.Y][r.Start.X] = 'S'
	glyphs[r.End.Z][r.End.Y][r.End.X] = 'E'

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	way := "none"
	if r.SolutionPath != nil {
		way = fmt.Sprint(len(r.SolutionPath)-1, " steps")
	}
	fmt.Fprintf(out, "%dx%dx%d seed %d: rooms %d, corridors %d, way from S to E %s\n", cols, rows, layers, *seed, len(r.Rooms), len(r.Corridors), way)
	// As many layers beside each other as a wide terminal holds, then the next band below
	beside := max(120/(cols+2), 1)
	for first := 0; first < layers; first += beside {
		band := glyphs[first:min(first+beside, layers)]
		if layers > 1 {
			var names strings.Builder
			for z := range band {
				fmt.Fprintf(&names, "%-*s", cols+2, fmt.Sprint("z=", first+z))
			}
			fmt.Fprintln(out, strings.TrimRight(names.String(), " "))
		}
		for y := range rows {
			for z, layer := range band {
				fmt.Fprint(out, strings.Repeat("  ", min(z, 1)), string(layer[y]))
			}
			fmt.Fprintln(out)
		}
	}
}
