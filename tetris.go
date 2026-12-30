package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

const xSize int = 10
const ySize int = 16

type Game struct {
	matrix        [ySize][xSize]bool
	lost          bool
	frameTicker   *time.Ticker
	fallTicker    *time.Ticker
	currentFigure Figure
	inputChan     chan byte
}

const keyDown = byte(66)
const keyRight = byte(67)
const keyLeft = byte(68)
const keyRotate = byte(32)

func StartGame() *Game {
	g := &Game{
		lost:          false,
		frameTicker:   time.NewTicker(200 * time.Millisecond),
		fallTicker:    time.NewTicker(500 * time.Millisecond),
		currentFigure: getNewFigure(),
	}

	g.addLowerLimit()

	g.inputChan = g.setupInputChan()

	return g
}

func (g *Game) addToMat(f Figure) {
	for _, v := range f.blocks {
		g.matrix[v.y][v.x] = true
	}
}

func (g *Game) addLowerLimit() {
	lowerLimit := Figure{}
	lowerBlocks := make([]Coordinate, xSize)
	for i := 0; i < xSize; i++ {
		lowerBlocks[i] = Coordinate{
			x: i,
			y: ySize - 1,
		}
	}

	lowerLimit.blocks = lowerBlocks

	g.addToMat(lowerLimit)
}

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
				g.lost = true
				return
			} else if buf[0] == keyRotate {
				ch <- keyRotate
			}
		}
	}(ch)

	return ch
}

func (g *Game) Draw() {
	var sb strings.Builder
	sb.WriteString("\033[H")
	for i, v := range g.matrix {
		if i == ySize-1 {
			break
		}
		for j := range v {
			if !g.matrix[i][j] && !g.isCurrentFigure(Coordinate{x: j, y: i}) {
				sb.WriteString("⬛")
			} else {
				sb.WriteString("🟧")
			}
		}
		sb.WriteString("\n")
	}
	fmt.Print(sb.String())
}

func (g *Game) Falling() {
	newBlocks := make([]Coordinate, 4)
	for i, b := range g.currentFigure.blocks {
		newBlocks[i] = Coordinate{
			x: b.x,
			y: b.y + 1,
		}
		if g.matrix[b.y+1][b.x] == true {
			g.addToMat(g.currentFigure)
			g.checkDestruction()
			g.spawnFigure()
			return
		}
	}
	g.currentFigure.blocks = newBlocks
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

func (g *Game) readUserInput(key byte) {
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

func (g *Game) isCurrentFigure(c Coordinate) bool {
	for _, v := range g.currentFigure.blocks {
		if v.x == c.x && v.y == c.y {
			return true
		}
	}

	return false
}

func (g *Game) checkDestruction() {
	for row := 0; row < ySize-1; row++ {
		whole := true
		for col := 0; col < xSize; col++ {
			if g.matrix[row][col] == false {
				whole = false
				break
			} else {
				whole = true
			}
		}

		if whole == true {
			for r := row; r > 0; r-- {
				g.matrix[r] = g.matrix[r-1]
			}
			g.matrix[0] = [xSize]bool{}
		}
	}
}

func (g *Game) spawnFigure() {
	f := getNewFigure()
	for _, v := range f.blocks {
		if g.matrix[v.y][v.x] == true {
			g.lost = true
		}
	}

	g.currentFigure = f
}

func (g *Game) GameOver() bool {
	if g.lost {
		return true
	}
	return false
}
