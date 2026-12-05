package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func nextWords(word string, c rune) []string {
	additions := []rune{c}
	if c == '?' {
		additions = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	}
	next := []string{}
	for _, add := range additions {
		next = append(next, word+string(add))
	}
	return next
}

func sameBarCode(a, b string) bool {
	for i, c := range a {
		if c != '?' && c != rune(b[i]) {
			return false
		}
	}
	return true
}

func isValidSplit(input, sub string) bool {
	maxRight := len(sub)
	for i := 0; i < len(input); i += maxRight {
		right := min(i+maxRight, len(input))
		if !sameBarCode(input[i:right], sub[:right-i]) {
			return false
		}
	}
	return true
}

func minCount(input string) int {
	visited := nextWords("", rune(input[0]))
	explored := make(map[string]bool)
	i := 0
	for i < len(visited) {
		cur := visited[i]
		// check if valid split
		if isValidSplit(input, cur) {
			return len(cur)
		}
		explored[cur] = true

		// visit what's around it
		neighbors := nextWords(cur, rune(input[len(cur)]))
		for _, n := range neighbors {
			if !explored[n] {
				visited = append(visited, n)
			}
		}

		i++
	}

	return len(input)
}

func part1(fileName string) int {
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	sum := 0
	for scanner.Scan() {
		line := scanner.Text()
		count := minCount(line)
		// fmt.Println(count)
		sum += count
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return sum
}

func main() {
	fmt.Println(part1("sample.txt"))
	fmt.Println(part1("input.txt"))
}
