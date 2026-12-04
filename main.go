package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const boardSize = 9

type Board [boardSize][boardSize]int

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string, output io.Writer) error {
	board, err := parseBoard(args)
	if err != nil {
		return err
	}

	solution, solutionCount := solve(board)
	if solutionCount != 1 {
		return errors.New("puzzle must have exactly one solution")
	}

	for row := 0; row < boardSize; row++ {
		for col := 0; col < boardSize; col++ {
			if col > 0 {
				fmt.Fprint(output, " ")
			}
			fmt.Fprint(output, solution[row][col])
		}
		fmt.Fprintln(output)
	}
	return nil
}

func parseBoard(rows []string) (Board, error) {
	var board Board
	if len(rows) != boardSize {
		return board, fmt.Errorf("expected %d rows, got %d", boardSize, len(rows))
	}

	for row, line := range rows {
		if len(line) != boardSize {
			return board, fmt.Errorf("row %d must contain exactly %d ASCII characters", row+1, boardSize)
		}

		for col := 0; col < boardSize; col++ {
			value := line[col]
			if value == '.' {
				continue
			}
			if value < '1' || value > '9' {
				return board, fmt.Errorf("invalid character %q at row %d, column %d", value, row+1, col+1)
			}

			number := int(value - '0')
			if !isSafe(board, row, col, number) {
				return board, fmt.Errorf("duplicate value %d at row %d, column %d", number, row+1, col+1)
			}
			board[row][col] = number
		}
	}
	return board, nil
}

func isSafe(board Board, row, col, number int) bool {
	if number < 1 || number > 9 {
		return false
	}

	for index := 0; index < boardSize; index++ {
		if board[row][index] == number || board[index][col] == number {
			return false
		}
	}

	startRow := (row / 3) * 3
	startCol := (col / 3) * 3
	for r := startRow; r < startRow+3; r++ {
		for c := startCol; c < startCol+3; c++ {
			if board[r][c] == number {
				return false
			}
		}
	}
	return true
}

// solve returns the first solution and counts solutions up to two.
// A count of two means the puzzle is not unique.
func solve(board Board) (Board, int) {
	var firstSolution Board
	solutionCount := 0
	search(board, &solutionCount, &firstSolution)
	return firstSolution, solutionCount
}

func search(board Board, solutionCount *int, firstSolution *Board) {
	if *solutionCount >= 2 {
		return
	}

	bestRow, bestCol := -1, -1
	var bestCandidates []int

	// Minimum-remaining-values heuristic: branch on the emptiest cell
	// with the fewest legal candidates to reduce the search space.
	for row := 0; row < boardSize; row++ {
		for col := 0; col < boardSize; col++ {
			if board[row][col] != 0 {
				continue
			}

			candidates := make([]int, 0, boardSize)
			for number := 1; number <= boardSize; number++ {
				if isSafe(board, row, col, number) {
					candidates = append(candidates, number)
				}
			}

			if len(candidates) == 0 {
				return
			}
			if bestRow == -1 || len(candidates) < len(bestCandidates) {
				bestRow, bestCol = row, col
				bestCandidates = candidates
				if len(bestCandidates) == 1 {
					break
				}
			}
		}
		if len(bestCandidates) == 1 {
			break
		}
	}

	if bestRow == -1 {
		*solutionCount++
		if *solutionCount == 1 {
			*firstSolution = board
		}
		return
	}

	for _, number := range bestCandidates {
		next := board
		next[bestRow][bestCol] = number
		search(next, solutionCount, firstSolution)
		if *solutionCount >= 2 {
			return
		}
	}
}
