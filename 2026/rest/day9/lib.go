package day9

import (
	"bufio"
	"log"
	"os"
)

type Tile rune

const (
	OBSTRUCTION Tile = '#'
	DAMAGED     Tile = '.'
	VERTICAL    Tile = '|'
	HORIZONTAL  Tile = '-'
	BELOWRIGHT  Tile = 'F'
	BELOWLEFT   Tile = '7'
	ABOVERIGHT  Tile = 'L'
	ABOVELEFT   Tile = 'J'
)

type Directon int

const (
	UP Directon = iota
	DOWN
	LEFT
	RIGHT
)

func (t *Tile) getTimeToPrint() int {
	switch *t {
	case VERTICAL:
		return 2
	case HORIZONTAL:
		return 3
	case BELOWRIGHT:
		return 5
	case BELOWLEFT:
		return 7
	case ABOVERIGHT:
		return 11
	case ABOVELEFT:
		return 13
	default:
		return 0
	}
}

type Board struct {
	tiles [][]Tile
	rows  int
	cols  int
}

func NewBoard(fileName string) Board {
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	tiles := [][]Tile{}
	for scanner.Scan() {
		line := scanner.Text()
		curRow := make([]Tile, len(line))
		for col, char := range line {
			t := Tile(char)
			curRow[col] = t
		}
		tiles = append(tiles, curRow)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return Board{tiles: tiles, rows: len(tiles), cols: len(tiles[0])}
}

// d is what direction we go to get to t
func (t *Tile) isConfirmedConnection(d Directon) bool {
	if t == nil {
		return false
	}
	switch *t {
	case VERTICAL:
		return d == UP || d == DOWN
	case HORIZONTAL:
		return d == LEFT || d == RIGHT
	case BELOWRIGHT:
		return d == UP || d == LEFT
	case BELOWLEFT:
		return d == UP || d == RIGHT
	case ABOVELEFT:
		return d == DOWN || d == RIGHT
	case ABOVERIGHT:
		return d == DOWN || d == LEFT
	default:
		// Damaged has no confirmed connections
		return false
	}
}

// can connect with board boundary checking
func (b *Board) canConnect(r, c int, dirFromCur Directon) bool {
	if r < 0 || r >= b.rows || c < 0 || c >= b.cols {
		return false
	}
	nt := b.tiles[r][c]
	if nt == DAMAGED {
		// Damaged can possibly connect to anything
		return true
	}
	return nt.isConfirmedConnection(dirFromCur)
}

func (b *Board) recover() {
	for {
		changed := false

		for r := 0; r < b.rows; r++ {
			for c := 0; c < b.cols; c++ {
				if b.tiles[r][c] != DAMAGED {
					continue
				}

				// 1. Confirmed connections from neighbors
				upConn := r > 0 && b.tiles[r-1][c].isConfirmedConnection(UP)
				downConn := r < b.rows-1 && b.tiles[r+1][c].isConfirmedConnection(DOWN)
				leftConn := c > 0 && b.tiles[r][c-1].isConfirmedConnection(LEFT)
				rightConn := c < b.cols-1 && b.tiles[r][c+1].isConfirmedConnection(RIGHT)

				var resolved Tile
				switch {
				case upConn && downConn && !leftConn && !rightConn:
					resolved = VERTICAL
				case leftConn && rightConn && !upConn && !downConn:
					resolved = HORIZONTAL
				case downConn && rightConn && !upConn && !leftConn:
					resolved = BELOWRIGHT
				case downConn && leftConn && !upConn && !rightConn:
					resolved = BELOWLEFT
				case upConn && rightConn && !downConn && !leftConn:
					resolved = ABOVERIGHT
				case upConn && leftConn && !downConn && !rightConn:
					resolved = ABOVELEFT
				default:
					// 2. If only 2 directions are even possible, those 2 must be used
					upPoss := b.canConnect(r-1, c, UP)
					downPoss := b.canConnect(r+1, c, DOWN)
					leftPoss := b.canConnect(r, c-1, LEFT)
					rightPoss := b.canConnect(r, c+1, RIGHT)

					possCount := 0
					for _, ok := range []bool{upPoss, downPoss, leftPoss, rightPoss} {
						if ok {
							possCount++
						}
					}
					if possCount == 2 {
						switch {
						case upPoss && downPoss:
							resolved = VERTICAL
						case leftPoss && rightPoss:
							resolved = HORIZONTAL
						case downPoss && rightPoss:
							resolved = BELOWRIGHT
						case downPoss && leftPoss:
							resolved = BELOWLEFT
						case upPoss && rightPoss:
							resolved = ABOVERIGHT
						case upPoss && leftPoss:
							resolved = ABOVELEFT
						}
					}
				}

				if resolved != 0 {
					b.tiles[r][c] = resolved
					changed = true
				}
			}
		}

		if !changed {
			break
		}
	}
}

func (b *Board) GetPrintTime() int {
	b.recover()
	var printTime int
	for row, tiles := range b.tiles {
		for col, tile := range tiles {
			factor := 1 + row + (col * 1000)
			printTime += factor * tile.getTimeToPrint()
		}
	}
	return printTime
}
