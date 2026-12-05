package main

import (
	"bufio"
	"log"
	"os"
)

type point struct {
	x int
	y int
}

type details struct {
	LastRowIndex int
	lastColIndex int
	sequence     []point
	trees        map[point]bool
}

func getDetails(fileName string) details {
	sequence := []point{}
	trees := make(map[point]bool)

	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var y int
	var maxX int
	for scanner.Scan() {
		line := scanner.Text()
		for x, char := range line {
			if char == '#' {
				sequence = append(sequence, point{x: x, y: y})
				trees[point{x: x, y: y}] = true
			}
			maxX = max(maxX, x)
		}
		y++
	}
	y--

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return details{
		LastRowIndex: y,
		lastColIndex: maxX,
		sequence:     sequence,
		trees:        trees,
	}
}

func par1(fileName string) int {
	d := getDetails(fileName)
	var numSquares int
	for i, p := range d.sequence {
		for j := i + 1; j < len(d.sequence); j++ {
			p2 := d.sequence[j]
			if p.y != p2.y {
				//done with this row
				break
			}
			distance := p2.x - p.x
			if p.y+distance > d.LastRowIndex {
				// not enough rows for square
				break
			}
			p3 := point{x: p.x, y: p.y + distance}
			p4 := point{x: p2.x, y: p2.y + distance}
			if d.trees[p3] && d.trees[p4] {
				numSquares++
			}
		}
	}
	return numSquares
}

func par2(fileName string) int {
	d := getDetails(fileName)
	var numSquares int
	for i, p := range d.sequence {
		for j := i + 1; j < len(d.sequence); j++ {
			p2 := d.sequence[j]
			if p.x < p2.x {
				// we're only interested in points to the right of p
				continue
			}
			xDistance := p2.x - p.x
			yDistance := p2.y - p.y
			p3 := point{x: p.x - yDistance, y: p.y + xDistance}
			p4 := point{x: p2.x - yDistance, y: p2.y + xDistance}
			if d.trees[p3] && d.trees[p4] {
				numSquares++
			}
		}
	}
	return numSquares
}

func main() {
	// Your code here
	println(par1("sample.txt"))
	println(par1("input.txt"))
	println(par2("sample.txt"))
	println(par2("input.txt"))
}
