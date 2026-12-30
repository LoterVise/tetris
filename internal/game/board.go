package tetris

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
