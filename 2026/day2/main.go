package main

import (
	"fmt"
	"log"
	"os"
	"sort"
)

func getContent(file string) string {
	content, err := os.ReadFile(file)
	if err != nil {
		log.Fatal(err)
	}
	return string(content)
}

func part1(file string) int {
	content := getContent(file)
	return solver(content)
}

func getIndexes() map[rune]int {
	return map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}
}

func solver(input string) int {
	indexes := getIndexes()
	numIndexes := len(indexes)
	count := 0
	cur := 'r'
	index := indexes[cur]

	for _, char := range input {
		next := char
		nextIndex, ok := indexes[rune(next)]
		if !ok {
			log.Fatalf("Invalid char %q\n", next)
		}

		travel := 0

		if nextIndex <= index {
			travel += numIndexes - index
			index = 0 // at the end
		}
		travel += nextIndex - index
		cur = next
		index = nextIndex

		count += travel
	}
	return count
}

func rearrange(input string) string {
	inputSlice := []rune(input)
	indexes := getIndexes()
	indexes['r'] = 100 // make 'r' the highest index
	sort.Slice(inputSlice, func(i, j int) bool {
		return indexes[inputSlice[i]] > indexes[inputSlice[j]]
	})
	return string(inputSlice)
}

func part2(file string) int {
	content := getContent(file)
	//fs a better way to do this, but I don't want to spend too much time on it
	rearranged := rearrange(content)
	return solver(rearranged)
}

func main() {
	fmt.Println(part1("input.txt"))
	fmt.Println(part2("input.txt"))
}
