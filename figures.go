package main

import (
	"math/rand/v2"
)

type Figure struct {
	blocks []Coordinate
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
