package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	filename := "input.txt"
	rawProgramData := readInFile(filename)

	waypointPattern := "roygbv"
	fmt.Printf("RawProgram: %s\n", rawProgramData)
	fmt.Printf("Waypoint Pattern: %s\n", waypointPattern)

	distance := runProgram(rawProgramData, waypointPattern)
	fmt.Printf("\nDistance: %d", distance)

	maxDistance := calculateLongestDistance(rawProgramData, waypointPattern)
	fmt.Printf("\nMax Distance is : %d", maxDistance)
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

func runProgram(rawProgramData string, waypointPattern string) int {
	distance := 0
	originalWayPointPattern := waypointPattern
	waypointPattern = waypointPattern[1:]
	for _, instruction := range rawProgramData {

		fmt.Printf("Searching for: %c in %s\n", instruction, waypointPattern)
		stepDistance := findNextInstruction(instruction, waypointPattern)
		fmt.Printf("stepDistance: %d \n", stepDistance)
		if stepDistance == 0 {
			waypointPattern = waypointPattern + originalWayPointPattern
			fmt.Printf("Searching again for: %c in %s\n", instruction, waypointPattern)
			stepDistance = findNextInstruction(instruction, waypointPattern)
			fmt.Printf("stepDistance: %d \n", stepDistance)
		}
		waypointPattern = string(waypointPattern[stepDistance:])
		distance += stepDistance
	}
	return distance
}

func findNextInstruction(instruction rune, waypointPattern string) int {
	for counter, waypoint := range waypointPattern {
		if waypoint == instruction {
			return counter + 1
		}
	}
	return 0
}

func calculateLongestDistance(rawProgramData string, waypointPattern string) int {

	numberOfRs := strings.Count(rawProgramData, string('r'))
	numberOfOs := strings.Count(rawProgramData, string('o'))
	numberOfYs := strings.Count(rawProgramData, string('y'))
	numberOfGs := strings.Count(rawProgramData, string('g'))
	numberOfBs := strings.Count(rawProgramData, string('b'))
	numberOfVs := strings.Count(rawProgramData, string('v'))

	fmt.Printf("\nNumber of Rs : %d", numberOfRs)
	fmt.Printf("\nNumber of Os : %d", numberOfOs)
	fmt.Printf("\nNumber of Ys : %d", numberOfYs)
	fmt.Printf("\nNumber of Gs : %d", numberOfGs)
	fmt.Printf("\nNumber of Bs : %d", numberOfBs)
	fmt.Printf("\nNumber of Vs : %d", numberOfVs)

	newProgram := ""
	newProgram += createString(string('r'), numberOfRs)
	newProgram += createString(string('v'), numberOfVs)
	newProgram += createString(string('b'), numberOfBs)
	newProgram += createString(string('g'), numberOfGs)
	newProgram += createString(string('y'), numberOfYs)
	newProgram += createString(string('o'), numberOfOs)

	fmt.Printf("\nOld Program was: %s", rawProgramData)
	fmt.Printf("\nNew Program is: %s", newProgram)

	return runProgram(newProgram, waypointPattern)

	// return 0
}

func createString(letter string, numberToRepeat int) string {
	newString := ""
	for i := 0; i < numberToRepeat; i++ {
		newString += letter
	}
	return newString
}
