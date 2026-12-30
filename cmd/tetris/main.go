package main

import (
	"fmt"
	"os"
	tetris "tetris/internal/game"

	"golang.org/x/term"
)

func main() {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		panic(err)
	}

	defer term.Restore(fd, oldState)

	g := tetris.StartGame()
	defer g.FrameTicker.Stop()
	defer g.FallTicker.Stop()

	for !g.Lost {
		select {
		case <-g.FrameTicker.C:
			g.Draw()
			g.GameOver()
		case <-g.FallTicker.C:
			g.Falling()
		case key := <-g.InputChan:
			g.ReadUserInput(key)
		}
	}

	fmt.Println("You lost")
}
