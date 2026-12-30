package tetris

import (
	"math/rand/v2"
)

type Figure struct {
	blocks []Coordinate
}

type Coordinate struct {
	x int
	y int
}

var moveLeft = Coordinate{
	x: -1,
	y: 0,
}

var moveRight = Coordinate{
	x: 1,
	y: 0,
}

var figuresList = []*Figure{
	I, L, O, S, Z, J, T,
}

var I = &Figure{
	blocks: []Coordinate{
		{
			x: 5,
			y: 0,
		},
		{
			x: 5,
			y: 1,
		},
		{
			x: 5,
			y: 2,
		},
		{
			x: 5,
			y: 3,
		},
	},
}

var L = &Figure{
	blocks: []Coordinate{
		{
			x: 4,
			y: 0,
		},
		{
			x: 4,
			y: 1,
		},
		{
			x: 4,
			y: 2,
		},
		{
			x: 5,
			y: 2,
		},
	},
}

var O = &Figure{
	blocks: []Coordinate{
		{
			x: 4,
			y: 0,
		},
		{
			x: 4,
			y: 1,
		},
		{
			x: 5,
			y: 0,
		},
		{
			x: 5,
			y: 1,
		},
	},
}

var S = &Figure{
	blocks: []Coordinate{
		{
			x: 4,
			y: 1,
		},
		{
			x: 5,
			y: 0,
		},
		{
			x: 5,
			y: 1,
		},
		{
			x: 6,
			y: 0,
		},
	},
}

var Z = &Figure{
	blocks: []Coordinate{
		{
			x: 4,
			y: 0,
		},
		{
			x: 5,
			y: 0,
		},
		{
			x: 5,
			y: 1,
		},
		{
			x: 6,
			y: 1,
		},
	},
}

var J = &Figure{
	blocks: []Coordinate{
		{
			x: 5,
			y: 0,
		},
		{
			x: 5,
			y: 1,
		},
		{
			x: 5,
			y: 2,
		},
		{
			x: 4,
			y: 2,
		},
	},
}

var T = &Figure{
	blocks: []Coordinate{
		{
			x: 4,
			y: 0,
		},
		{
			x: 5,
			y: 0,
		},
		{
			x: 6,
			y: 0,
		},
		{
			x: 5,
			y: 1,
		},
	},
}

func getNewFigure() Figure {
	i := rand.Int32N(7)
	return *figuresList[i]
}

func (g *Game) isCurrentFigure(c Coordinate) bool {
	for _, v := range g.currentFigure.blocks {
		if v.x == c.x && v.y == c.y {
			return true
		}
	}

	return false
}

func (g *Game) spawnFigure() {
	f := getNewFigure()
	for _, v := range f.blocks {
		if g.matrix[v.y][v.x] == true {
			g.Lost = true
		}
	}

	g.currentFigure = f
}
