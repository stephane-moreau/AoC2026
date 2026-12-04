package day3

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type grid []string

func loadFile(fileName string) (grid, error) {
	f, err := os.OpenFile(fileName, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	content, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	readLines := strings.Split(string(content), "\r\n")
	return readLines, nil
}

var testCases = []struct {
	g            grid
	count        int
	withRotation bool
}{
	{
		g: grid{
			"#...#",
			".....",
			".....",
			".....",
			"#...#"},
		count: 1,
	},
	{
		g: grid{
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		},
		count: 1,
	},
	{
		g: grid{
			".....",
			".....",
			".##..",
			".##..",
			".....",
		},
		count: 1,
	},
	{
		g: grid{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		},
		count: 1,
	},
	{
		g: grid{
			"#..#",
			".##.",
			".##.",
			"#..#",
		},
		count: 2,
	},
	{
		g: grid{
			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		},
		count: 2,
	},
	{
		g: grid{
			"#...#..",
			".......",
			"..#...#",
			".......",
			"#...#..",
			".......",
			"..#...#",
		},
		count: 2,
	},
	{
		g: grid{
			".##..",
			".##.#",
			".....",
			"#.##.",
			"..##.",
		},
		count: 2,
	},
	{
		g: grid{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		},
		count: 5,
	},
	{
		g: grid{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		},
		count: 30,
	},

	{
		g: grid{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		},
		count:        1,
		withRotation: true,
	},
	{
		g: grid{
			".#...",
			"....#",
			".....",
			"#....",
			"...#.",
		},
		count:        1,
		withRotation: true,
	},
	{
		g: grid{
			"..#..",
			".....",
			"#...#",
			".....",
			"..#..",
		},
		count:        1,
		withRotation: true,
	},
	{
		g: grid{
			"....#..",
			".......",
			"#......",
			".......",
			"......#",
			".......",
			"..#....",
		},
		count:        1,
		withRotation: true,
	},
	{
		g: grid{
			"#..#..#",
			".......",
			".......",
			"#..#..#",
			".......",
			".......",
			"#..#..#",
		},
		count:        6,
		withRotation: true,
	},
	{
		g: grid{
			"..#....",
			"....#..",
			".#....#",
			"...#...",
			"#....#.",
			"..#....",
			"....#..",
		},
		count:        6,
		withRotation: true,
	},
	{
		g: grid{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		},
		count:        5,
		withRotation: true,
	},
	{
		g: grid{
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
		},
		count:        196,
		withRotation: true,
	},
}

func countSquare(g grid, canRotate bool) int {
	count := 0
	for x := 0; x < len(g[0]); x++ {
		for y := 0; y < len(g); y++ {
			if g[y][x] != '#' {
				continue
			}
			for sX := 1; sX < len(g[0])-x; sX++ {
				if !canRotate {
					if ((x + sX) < len(g[0])) && g[y][x+sX] == '#' &&
						((y + sX) < len(g)) && g[y+sX][x] == '#' &&
						g[y+sX][x+sX] == '#' {
						count++
					}
					continue
				}
				for sY := 0; sY < len(g)-y; sY++ {
					if ((x+sX) < len(g[0]) && (y+sY) < len(g)) && g[y+sY][x+sX] == '#' &&
						((x-sY) >= 0 && (y+sX) < len(g)) && g[y+sX][x-sY] == '#' &&
						((x+sX-sY) >= 0 && (x+sX-sY) < len(g[0]) && (y+sY+sX) < len(g)) && g[y+sY+sX][x+sX-sY] == '#' {
						count++
					}
				}
			}
		}
	}
	return count
}

func TestCountSquares(t *testing.T) {
	for i, tc := range testCases {
		assert.Equal(t, tc.count, countSquare(tc.g, tc.withRotation), "failed at index %d", i)
	}
	g, err := loadFile("input.txt")
	require.NoError(t, err)
	assert.Equal(t, 394, countSquare(g, false))
	assert.Equal(t, 1968, countSquare(g, true))
}
