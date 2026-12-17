package day11

import (
	"bufio"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func toInt(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return i
}

type instruction struct {
	addition           bool
	val                int
	accLeft            bool
	conditional        bool
	lt                 bool
	conditionalAccLeft bool
	conditionalVal     int
}

func parseInstruction(line string) instruction {
	response := instruction{}

	instructions := strings.Split(line, " ")
	numInstructions := len(instructions)
	if numInstructions == 9 {
		response.conditional = true
		response.lt = instructions[7] == "<"
		if instructions[6] == "acc" {
			response.conditionalAccLeft = true
			response.conditionalVal = toInt(instructions[8])
		} else {
			response.conditionalVal = toInt(instructions[6])
		}
	}
	response.addition = instructions[3] == "+"
	if instructions[2] == "acc" {
		response.accLeft = true
		response.val = toInt(instructions[4])
	} else {
		response.val = toInt(instructions[2])
	}
	return response
}

func (i *instruction) shouldAct(acc int) bool {
	if !i.conditional {
		return true
	}
	if i.lt {
		return acc < i.conditionalVal
	}
	return acc > i.conditionalVal
}

func (i *instruction) act(acc int) int {
	if !i.shouldAct(acc) {
		return acc
	}
	rh := acc
	lh := i.val
	if i.accLeft {
		lh = acc
		rh = i.val
	}
	if i.addition {
		return lh + rh
	}
	return lh - rh
}

func (i *instruction) addPrevs(result int, out map[int]bool) {
	if i.conditional && !i.shouldAct(result) {
		out[result] = true
	}

	var prev int
	if i.addition {
		prev = result - i.val
	} else if i.accLeft {
		prev = result + i.val
	} else {
		prev = i.val - result
	}

	if i.shouldAct(prev) {
		out[prev] = true
	}
}

func getMatches(instructions []instruction, target int) int {
	possible := map[int]bool{
		target: true,
	}
	nextPossible := make(map[int]bool)

	for _, ins := range slices.Backward(instructions) {
		clear(nextPossible)

		for acc := range possible {
			ins.addPrevs(acc, nextPossible)
		}

		possible, nextPossible = nextPossible, possible
	}

	return len(possible)
}

func loadInstructions(fileName string) []instruction {
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	instructions := []instruction{}
	for scanner.Scan() {
		instructions = append(instructions, parseInstruction(strings.TrimSpace(scanner.Text())))
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return instructions
}

func Part2(fileName string) int {
	return getMatches(loadInstructions(fileName), 2026)
}

func Run(fileName string) int {

	instructions := loadInstructions(fileName)
	acc := 2026
	for _, i := range instructions {
		acc = i.act(acc)
	}
	return acc
}

// Direct parsing logic
func shouldAct(acc int, lt bool, otherString string) bool {
	other := toInt(otherString)
	if lt {
		return acc < other
	}
	return acc > other
}

func handleInstruction(acc int, line string) int {
	instructions := strings.Split(line, " ")
	numInstructions := len(instructions)
	if numInstructions == 9 && !shouldAct(acc, instructions[7] == "<", instructions[8]) {
		return acc
	}

	left := acc
	if instructions[2] != "acc" {
		left = toInt(instructions[2])
	}
	right := acc
	if instructions[4] != "acc" {
		right = toInt(instructions[4])
	}
	if instructions[3] == "+" {
		return left + right
	}
	return left - right
}

func RunProgram(fileName string) int {
	acc := 2026
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	for scanner.Scan() {
		acc = handleInstruction(acc, strings.TrimSpace(scanner.Text()))
	}
	return acc
}
