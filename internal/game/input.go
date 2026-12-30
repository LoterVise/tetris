package tetris

import (
	"log"
	"os"
)

const keyDown = byte(66)
const keyRight = byte(67)
const keyLeft = byte(68)
const keyRotate = byte(32)

func (g *Game) setupInputChan() chan byte {
	ch := make(chan byte)
	go func(ch chan byte) {
		buf := make([]byte, 3)
		for {
			_, err := os.Stdin.Read(buf)
			if err != nil {
				panic(err)
			}
			if buf[0] == 27 && buf[1] == 91 {
				switch buf[2] {
				case keyRight:
					ch <- keyRight
				case keyLeft:
					ch <- keyLeft
				case keyDown:
					ch <- keyDown
				}
			} else if buf[0] == 'q' || buf[0] == 'Q' {
				log.Println("The program has ended (the user pressed q)")
				g.Lost = true
				return
			} else if buf[0] == keyRotate {
				ch <- keyRotate
			}
		}
	}(ch)

	return ch
}

func (g *Game) ReadUserInput(key byte) {
	switch {
	case key == keyDown:
		g.Falling()
	case key == keyRight:
		g.Move(moveRight)
	case key == keyLeft:
		g.Move(moveLeft)
	case key == keyRotate:
		g.Rotate()
	}
}

func (g *Game) Rotate() {
	pivot := g.currentFigure.blocks[1]
	newBlocks := make([]Coordinate, len(g.currentFigure.blocks))

	for i, b := range g.currentFigure.blocks {
		dx := b.x - pivot.x
		dy := b.y - pivot.y

		newX := pivot.x - dy
		newY := pivot.y + dx

		if newX < 0 || newX >= xSize || newY < 0 || newY >= ySize || g.matrix[newY][newX] {
			return
		}

		newBlocks[i] = Coordinate{x: newX, y: newY}
	}

	g.currentFigure.blocks = newBlocks
}

func (g *Game) Move(direction Coordinate) {
	newBlocks := make([]Coordinate, 4)
	for i, b := range g.currentFigure.blocks {
		if b.x+direction.x < 0 || b.x+direction.x == xSize || g.matrix[b.y][b.x+direction.x] {
			return
		}
		newBlocks[i] = Coordinate{
			x: b.x + direction.x,
			y: b.y + direction.y,
		}
	}
	g.currentFigure.blocks = newBlocks
}
