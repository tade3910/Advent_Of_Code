package util

import (
	"fmt"
	"log"
)

type Direction int

const (
	UP Direction = iota
	DOWN
	LEFT
	RIGHT
)

type Position struct {
	Col int
	Row int
}

func (p Position) String() string {
	return fmt.Sprintf("(%d,%d)", p.Row, p.Col)
}

func (pos *Position) IsValid(cols int, rows int) bool {
	return pos.Col >= 0 && pos.Col < cols && pos.Row >= 0 && pos.Row < rows
}

// Get position after moved by drection
func (p Position) Move(direction Direction) Position {
	col, row := p.Col, p.Row
	switch direction {
	case UP:
		row--
	case DOWN:
		row++
	case LEFT:
		col--
	case RIGHT:
		col++
	default:
		log.Fatalf("should be impossible to get direction %v\n", direction)
	}
	return Position{
		Col: col,
		Row: row,
	}
}
