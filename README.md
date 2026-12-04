# Sudoku Solver

A command-line Sudoku solver written in Go. It accepts a 9×9 puzzle as nine row arguments, validates the given clues, searches for solutions, and prints the completed grid only when the puzzle has exactly one solution.

## Features

- Validates the number and length of input rows.
- Accepts digits `1`–`9` and `.` for empty cells.
- Rejects invalid characters and duplicate clues in rows, columns, and 3×3 boxes.
- Solves puzzles using recursive backtracking.
- Uses a minimum-remaining-values heuristic to choose the next cell.
- Counts solutions up to two to distinguish unique puzzles from ambiguous ones.
- Includes unit tests and automated Go CI.

## Requirements

- Go 1.22 or later.
- No third-party dependencies.

## Run

Pass exactly nine row strings:

```bash
go run . '53..7....' '6..195...' '.98....6.' '8...6...3' '4..8.3..1' '7...2...6' '.6....28.' '...419..5' '....8..79'
```

Each row must contain exactly nine ASCII characters. A dot represents an empty cell.

The program prints the solved board with spaces between values. It returns an error when the input is invalid, the puzzle has no solution, or more than one solution exists.

## Development checks

```bash
gofmt -w .
go vet ./...
go test -race ./...
go build ./...
```

The test suite covers board parsing, invalid rows and characters, duplicate clues, unique puzzle solving, ambiguous puzzles, and command-line output.

## Algorithm

The solver uses depth-first backtracking. At each step it selects an empty cell with the fewest legal candidates (minimum remaining values), tries each candidate, and stops once it has found two solutions. This avoids exploring the entire search tree when uniqueness has already been disproved.

## Project structure

```text
.
├── main.go
├── main_test.go
├── go.mod
└── README.md
```

## Author

Prince Ofuru Solomon — [GitHub](https://github.com/So-Prince)
