package tetris

import (
	"fmt"
	"strings"
	"time"
)

const xSize int = 10
const ySize int = 16

type Game struct {
	matrix        [ySize][xSize]bool
	Lost          bool
	FrameTicker   *time.Ticker
	FallTicker    *time.Ticker
	currentFigure Figure
	InputChan     chan byte
}

func StartGame() *Game {
	g := &Game{
		Lost:          false,
		FrameTicker:   time.NewTicker(200 * time.Millisecond),
		FallTicker:    time.NewTicker(500 * time.Millisecond),
		currentFigure: getNewFigure(),
	}

	g.addLowerLimit()

	g.InputChan = g.setupInputChan()

	return g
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

func (g *Game) GameOver() bool {
	if g.Lost {
		return true
	}
	return false
}
