package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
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

func matchAndFill(pattern, chunk []rune) bool {
	for i, c := range pattern {
		if c == '?' && chunk[i] == '?' {
			continue
		} else if c == '?' {
			pattern[i] = chunk[i]
		} else if chunk[i] != '?' && c != chunk[i] {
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

func minCountStack(input []rune) int {
	for i := 1; i <= len(input); i++ {
		// Allocate a separate backing array for the candidate pattern
		sub := make([]rune, i)
		copy(sub, input[:i])

		count := len(sub)
		maxRight := i
		found := true
		for j := i; j < len(input); j += maxRight {
			right := min(j+maxRight, len(input))
			next := input[j:right]
			sub := sub[:len(next)]
			found = matchAndFill(sub, next)
			if !found {
				break
			}
		}
		if found {
			return count
		}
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
		count := minCountStack([]rune(line))
		sum += count
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return sum
}

func part2(fileName string) int {
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var builder strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		builder.WriteString(line)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	longString := builder.String()

	return minCountStack([]rune(longString))
}

func main() {
	fmt.Println(part1("sample.txt"))
	fmt.Println(part1("input.txt"))
	fmt.Println(part2("sample.txt"))
	fmt.Println(part2("input.txt"))
}
