package world

import (
	"math/rand"
	"time"

	"github.com/codinomello/terraterm-go/pkg/theme"
)

type Tile rune

const (
	Air   Tile = ' '
	Dirt  Tile = '#'
	Grass Tile = '"'
	Stone Tile = 'O'
)

const (
	MapWidth  = 40
	MapHeight = 20
)

var TileColors = map[Tile]string{
	Air:   theme.Reset,
	Dirt:  theme.Dirt,
	Grass: theme.Grass,
	Stone: theme.Stone,
}

type World struct {
	Width, Height int
	Grid          [][]Tile
}

func New() *World {
	rand.Seed(time.Now().UnixNano())

	grid := make([][]Tile, MapHeight)
	horizon := MapHeight / 3

	for y := 0; y < MapHeight; y++ {
		grid[y] = make([]Tile, MapWidth)
		for x := 0; x < MapWidth; x++ {
			grid[y][x] = generateTile(x, y, horizon)
		}
	}

	return &World{Width: MapWidth, Height: MapHeight, Grid: grid}
}

func generateTile(x, y, horizon int) Tile {
	if x == 0 || x == MapWidth-1 || y == MapHeight-1 {
		return Dirt
	}

	if y < horizon {
		return Air
	}
	if y == horizon {
		return Grass
	}

	chance := 0.1 + (float64(y) / float64(MapHeight) * 0.2)
	if rand.Float64() < chance {
		return Stone
	}
	return Dirt
}
