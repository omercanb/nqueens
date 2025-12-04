package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime/pprof"
)

var (
	cpuprofile = flag.String("cpuprofile", "", "write cpu profile to file")
	memprofile = flag.String("memprofile", "", "write memory profile to this file")
)

type pos struct {
	x int
	y int
}

const boardSize = 12

func main() {
	flag.Parse()
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal(err)
		}
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}
	// fillBoardFastHelper()
	fillBoardPermute()
}

func fillBoardPermute() {
	A := []int{}
	for i := range boardSize {
		A = append(A, i)
	}
	solutionCount := 0
	permuteHIter(A, func(p []int) {
		if isValidPlacementPermutation(p) {
			solutionCount++
		}
	})
	fmt.Println(solutionCount)
}

func permuteHIter(A []int, fn func([]int)) {
	c := make([]int, len(A))

	// initialize c[i] = 0
	for i := range A {
		c[i] = 0
	}

	fn(A)

	i := 1
	for i < len(A) {
		if c[i] < i {

			if i%2 == 0 {
				// i even
				A[0], A[i] = A[i], A[0]
			} else {
				// i odd
				A[c[i]], A[i] = A[i], A[c[i]]
			}

			fn(A)

			c[i]++
			i = 1 // simulate recursive return to base case

		} else {
			c[i] = 0
			i++
		}
	}
}

func fillBoardFastHelper() {
	currPositions := []pos{}
	solutionCount := 0
	fillBoardFast(currPositions, &solutionCount)
	fmt.Println(solutionCount)
}

func fillBoardFast(currPositions []pos, solutionCount *int) {
	x := len(currPositions)
	y := 0
	for y < boardSize {

		testPos := pos{x, y}
		if isValidPlacement(currPositions, testPos) {
			newPositions := make([]pos, len(currPositions))
			copy(newPositions, currPositions)
			newPositions = append(newPositions, testPos)

			// fmt.Println(len(newPositions), newPositions)
			if len(newPositions) == boardSize {
				*solutionCount++
				return
			} else {
				fillBoardFast(newPositions, solutionCount)
			}
		}
		y += 1
	}
}

// Placement permutation is a permutation of 1..N for board size N
// The x position is the index and the number at the index is the y position
// Queens will not be on the same row or column in the input, because the input is a permutation of 1..N
func isValidPlacementPermutation(placementPermutation []int) bool {
	for i := range placementPermutation {
		for j := range placementPermutation {
			if i == j {
				continue
			}
			pos1x := i
			pos1y := placementPermutation[i]

			pos2x := j
			pos2y := placementPermutation[j]
			// Same row
			if pos1x-pos1y == pos2x-pos2y ||
				pos1x+pos1y == pos2x+pos2y {
				return false
			}
		}
	}
	return true
}

func isValidPlacement(currPositions []pos, newPos pos) bool {
	i := 0
	for i < len(currPositions) {
		pos1 := currPositions[i]
		pos2 := newPos
		// Same row
		if pos1.x == pos2.x ||
			// Same col
			pos1.y == pos2.y ||
			// Same diagonal
			pos1.x-pos1.y == pos2.x-pos2.y ||
			pos1.x+pos1.y == pos2.x+pos2.y {
			return false
		}
		i += 1

	}
	return true
}

func fillBoardBruteForce(currPositions []pos) []pos {
	x := 0
	for x < boardSize {
		y := 0
		for y < boardSize {
			testPos := pos{x, y}
			if isValidPlacement(currPositions, testPos) {
				newPositions := make([]pos, len(currPositions))
				copy(newPositions, currPositions)
				newPositions = append(newPositions, testPos)

				// fmt.Println(len(newPositions), newPositions)
				if len(newPositions) == boardSize {
					fmt.Println(newPositions)
					return newPositions
				} else {
					potentialSolution := fillBoardBruteForce(newPositions)
					if potentialSolution != nil {
						// return potentialSolution
					}
				}
			}
			y += 1
		}
		x += 1
	}
	return nil
}

func fillBoard(currPositions []pos, solutions *[][]pos) []pos {
	x := 0
	for x < boardSize {
		y := 0
		for y < boardSize {
			testPos := pos{x, y}
			if isValidPlacement(currPositions, testPos) {
				newPositions := make([]pos, len(currPositions))
				copy(newPositions, currPositions)
				newPositions = append(newPositions, testPos)

				// fmt.Println(len(newPositions), newPositions)
				if len(newPositions) == boardSize {
					solution := make([]pos, len(newPositions))
					copy(solution, newPositions)
					*solutions = append(*solutions, solution)
					return newPositions
				} else {
					fillBoard(newPositions, solutions)
				}
			}
			y += 1
		}
		x += 1
	}
	return nil
}
