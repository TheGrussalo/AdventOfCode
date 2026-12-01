package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"strconv"
	"strings"
	"slices"
)

func main() {
	filename := "input.txt"
	rawBoxesData := ReadInFile(filename)

	// slices.Sort(rawBoxesData)
	boxData := ProcessBoxes(rawBoxesData)

	highestBoxes := findCommonBoxes(boxData, 3, true)
	fmt.Println(multiplyBoxes(highestBoxes))

	lowestBoxes := findCommonBoxes(boxData, 3, false)
	fmt.Println(multiplyBoxes(lowestBoxes))
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func ReadInFile(filename string) string {
	file, err := os.ReadFile(filename)
	check(err)
	return string(file)
}

func ProcessBoxes(rawData string) []int {
	 var boxes []int

	scanner := bufio.NewScanner(strings.NewReader(rawData))

	for scanner.Scan() {
		row := scanner.Text()

		box, err := strconv.Atoi(row)
		check(err)

		boxes = append(boxes, box)
	}
	slices.Sort(boxes)
	return boxes
}

// findCommonBoxes returns the numberToFind box values with the highest counts
// when mostCommon is true, or the lowest counts when it is false.
func findCommonBoxes(boxData []int, numberToFind int, mostCommon bool) []int {
	dict := make(map[int]int)

	for _, box := range boxData {
		dict[box] = dict[box] + 1
	}

	keys := make([]int, 0, len(dict))
	for k := range dict {
		keys = append(keys, k)
	}

	// Sort keys by count (highest or lowest first), tie-breaking on the key value
	slices.SortFunc(keys, func(a, b int) int {
		c := cmp.Compare(dict[a], dict[b])
		if mostCommon {
			c = -c
		}
		if c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})

	if numberToFind > len(keys) {
		numberToFind = len(keys)
	}
	return keys[:numberToFind]
}

func multiplyBoxes(boxes []int) int {
	total := 1
	for _, box := range boxes {
		total *= box
	}
	return total
}