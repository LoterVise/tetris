package main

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
