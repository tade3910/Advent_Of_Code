package main

import (
	"fmt"
	"rest/day12"
)

func main() {
	// board := day9.NewBoard("day9/sample.txt")
	// fmt.Println(board.GetPrintTime())

	// l := day10.NewLabyrinth("day10/input.txt")
	// fmt.Println(l.MoveRobots(false))
	// fmt.Println(l.MoveRobots(true))
	// fmt.Println(day11.Run("day11/sample.txt"))
	// fmt.Println(day11.Run("day11/input.txt"))
	// fmt.Println(day11.Part2("day11/sample.txt"))
	// fmt.Println(day11.Part2("day11/input.txt"))

	rooms := day12.GetRooms("day12/sample.txt")
	fmt.Println(day12.SolveLeftToRight(rooms, 8))
}
