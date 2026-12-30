package main

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

func main() {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		panic(err)
	}

	defer term.Restore(fd, oldState)

	g := StartGame()
	defer g.frameTicker.Stop()
	defer g.fallTicker.Stop()

	for !g.lost {
		select {
		case <-g.frameTicker.C:
			g.Draw()
			g.GameOver()
		case <-g.fallTicker.C:
			g.Falling()
		case key := <-g.inputChan:
			g.readUserInput(key)
		}
	}

	fmt.Println("You lost")
}
