package main

import (
	"fmt"
	"log"
	"strconv"
)

type Instruction int

const (
	APPEND Instruction = iota
	MULTIPLY
	DIVIDE
	CONVERT
	OCTAL
	BKSP
)

type Option struct {
	Instruction
	args []int
}

type Visitation struct {
	val     int
	presses int
}

func doVisit(opt Option, visit Visitation) Visitation {
	visitation := Visitation{
		presses: visit.presses + 1,
	}
	switch opt.Instruction {
	case APPEND:
		visitation.val = app(opt.args[0], visit.val)
	case MULTIPLY:
		visitation.val = multiply(opt.args[0], visit.val)
	case DIVIDE:
		visitation.val = divide(opt.args[0], visit.val)
	case CONVERT:
		visitation.val = convert(visit.val, opt.args[0], opt.args[1])
	case OCTAL:
		visitation.val = octal(visit.val)
	case BKSP:
		visitation.val = bksp(visit.val)
	default:
		log.Fatalf("unknown instruction %d", opt.Instruction)
	}
	return visitation
}

func explore(options []Option, visit Visitation, explored map[int]bool) []Visitation {
	explored[visit.val] = true
	if visit.presses >= 3 {
		return nil
	}
	visited := []Visitation{}
	for _, opt := range options {
		visitation := doVisit(opt, visit)
		if !explored[visitation.val] {
			visited = append(visited, visitation)
		}
	}
	return visited
}

func explore2(options []Option, visit Visitation, explored map[int]bool) []Visitation {
	explored[visit.val] = true
	visited := []Visitation{}
	for _, opt := range options {
		visitation := doVisit(opt, visit)
		if !explored[visitation.val] && visitation.val <= 9999 {
			visited = append(visited, visitation)
		}
	}
	return visited
}

func solver(input string, part1 bool) int {
	options := parse(input)
	explored := make(map[int]bool)
	visited := []Visitation{{
		val:     0,
		presses: 0,
	}}

	for len(visited) > 0 {
		//bfs
		curr := visited[0]
		visited = visited[1:]
		if part1 {
			visited = append(visited, explore(options, curr, explored)...)
		} else {
			visited = append(visited, explore2(options, curr, explored)...)
		}

	}

	count := 0
	for k := range explored {
		count += k
	}
	return count
}

func app(value int, display int) int {
	result, _ := strconv.Atoi(strconv.Itoa(display) + strconv.Itoa(value))
	return result
}

func multiply(value int, display int) int {
	return value * display
}

func divide(value int, display int) int {
	if display == 0 {
		return 0
	}
	return display / value
}

func convert(display int, a int, b int) int {
	ar := rune(strconv.Itoa(a)[0])
	br := rune(strconv.Itoa(b)[0])

	displaySlice := []rune(strconv.Itoa(display))
	for i, c := range displaySlice {
		if c == ar {
			displaySlice[i] = br
		}
	}
	result, _ := strconv.Atoi(string(displaySlice))
	return result
}

func octal(display int) int {
	octalStr := strconv.FormatInt(int64(display), 8)
	result, _ := strconv.Atoi(string(octalStr))
	return result
}

func bksp(display int) int {
	displayStr := strconv.Itoa(display)
	if len(displayStr) == 1 {
		return 0
	}
	result, _ := strconv.Atoi(string(displayStr[:len(displayStr)-1]))
	return result
}

func byteToInt(input byte) int {
	return int(input - '0')
}

func parse(input string) []Option {
	var options []Option
	end := len(input)
	i := 0

	for i < end {
		start := i
		i++
		if input[start] != '[' {
			continue
		}
		switch input[i] {
		case '*':
			val := byteToInt(input[i+1])
			options = append(options, Option{
				Instruction: MULTIPLY,
				args:        []int{val},
			})
			i += 4
		case '/':
			val := byteToInt(input[i+1])
			options = append(options, Option{
				Instruction: DIVIDE,
				args:        []int{val},
			})
			i += 4
		case 'o':
			options = append(options, Option{
				Instruction: OCTAL,
			})
			i += 5
		case 'b':
			options = append(options, Option{
				Instruction: BKSP,
			})
			i += 6
		default:
			opt := byteToInt(input[i])
			i++
			switch input[i] {
			case ']':
				options = append(options, Option{
					Instruction: APPEND,
					args:        []int{opt},
				})
				i++
			default:
				options = append(options, Option{
					Instruction: CONVERT,
					args:        []int{opt, byteToInt(input[i+2])},
				})
				i += 4
			}

		}
	}
	return options
}

func main() {
	fmt.Println(solver("[9] [*9] [/2] [1->9] [oct] [bksp]", true))
	fmt.Println(solver("[/3] [*5] [*8] [bksp] [9] [1->9] [2] [oct] [0->3]", true))
	fmt.Println(solver("[9] [*9] [/2] [1->9] [oct] [bksp]", false))
	fmt.Println(solver("[/3] [*5] [*8] [bksp] [9] [1->9] [2] [oct] [0->3]", false))
}
