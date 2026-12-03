package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	filename := "input.txt"
	rawMap := readInFile(filename)

	grid := strings.Fields(string(rawMap))
	squares := countSquares(grid)

	fmt.Printf("\nNumber of Squares: %d", squares)

	rotatedSquares := countRotatedSquares(grid)
	fmt.Printf("\nRotated Squares: %d", rotatedSquares)

	// maxDistance := calculateLongestDistance(rawProgramData, waypointPattern)
	// fmt.Printf("\nMax Distance is : %d", maxDistance)
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func readInFile(filename string) string {
	file, err := os.ReadFile(filename)
	check(err)
	return string(file)
}

func countSquares(grid []string) int {
	rows, cols := len(grid), len(grid[0])

	count := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if grid[row][col] != '#' {
				continue
			}
			for size := 1; row+size < rows && col+size < cols; size++ {
				if grid[row][col+size] == '#' &&
					grid[row+size][col] == '#' &&
					grid[row+size][col+size] == '#' {
					count++
				}
			}
		}
	}
	return count
}

func countRotatedSquares(grid []string) int {
	rows, cols := len(grid), len(grid[0])
	isTree := func(r, c int) bool {
		return r >= 0 && r < rows && c >= 0 && c < cols && grid[r][c] == '#'
	}

	count := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if grid[row][col] != '#' {
				continue
			}
			// The first side goes from this corner by (rowStep, colStep).
			// The second side is that turned 90°: (colStep, -rowStep).
			// Only trying rowStep >= 0 and colStep > 0 means each square is counted once.
			for rowStep := 0; rowStep < rows; rowStep++ {
				for colStep := 1; colStep < cols; colStep++ {
					secondRow, secondCol := row+rowStep, col+colStep
					thirdRow, thirdCol := row+rowStep+colStep, col+colStep-rowStep
					fourthRow, fourthCol := row+colStep, col-rowStep

					if isTree(secondRow, secondCol) &&
						isTree(thirdRow, thirdCol) &&
						isTree(fourthRow, fourthCol) {
						count++
					}
				}
			}
		}
	}
	return count
}