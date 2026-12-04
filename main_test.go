package main

import (
	"bytes"
	"strings"
	"testing"
)

var solvablePuzzle = []string{
	"53..7....",
	"6..195...",
	".98....6.",
	"8...6...3",
	"4..8.3..1",
	"7...2...6",
	".6....28.",
	"...419..5",
	"....8..79",
}

var solvedPuzzle = []string{
	"5 3 4 6 7 8 9 1 2",
	"6 7 2 1 9 5 3 4 8",
	"1 9 8 3 4 2 5 6 7",
	"8 5 9 7 6 1 4 2 3",
	"4 2 6 8 5 3 7 9 1",
	"7 1 3 9 2 4 8 5 6",
	"9 6 1 5 3 7 2 8 4",
	"2 8 7 4 1 9 6 3 5",
	"3 4 5 2 8 6 1 7 9",
}

func TestParseBoard(t *testing.T) {
	board, err := parseBoard(solvablePuzzle)
	if err != nil {
		t.Fatalf("parseBoard returned error: %v", err)
	}
	if board[0][0] != 5 || board[0][2] != 0 {
		t.Fatalf("unexpected parsed board values: %v", board[0])
	}
}

func TestParseBoardRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		rows []string
	}{
		{name: "too few rows", rows: solvablePuzzle[:8]},
		{name: "short row", rows: []string{"53..7....", "6..195...", ".98....6.", "8...6...3", "4..8.3..1", "7...2...6", ".6....28.", "...419..5", "...8..79"}},
		{name: "invalid character", rows: []string{"53..7....", "6..195...", ".98....6.", "8...6...3", "4..8.3..1", "7...2...6", ".6....28.", "...419..5", "....8..7x"}},
		{name: "duplicate in row", rows: []string{"553.7....", "6..195...", ".98....6.", "8...6...3", "4..8.3..1", "7...2...6", ".6....28.", "...419..5", "....8..79"}},
		{name: "duplicate in column", rows: []string{"53..7....", "6..195...", "598....6.", "8...6...3", "4..8.3..1", "7...2...6", ".6....28.", "...419..5", "....8..79"}},
		{name: "non ASCII digit", rows: []string{"５3..7....", "6..195...", ".98....6.", "8...6...3", "4..8.3..1", "7...2...6", ".6....28.", "...419..5", "....8..79"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseBoard(test.rows); err == nil {
				t.Fatal("expected invalid board to return an error")
			}
		})
	}
}

func TestSolveFindsUniqueSolution(t *testing.T) {
	board, err := parseBoard(solvablePuzzle)
	if err != nil {
		t.Fatal(err)
	}
	solution, count := solve(board)
	if count != 1 {
		t.Fatalf("solve() found %d solutions, want 1", count)
	}
	for row, want := range solvedPuzzle {
		var got strings.Builder
		for col, value := range solution[row] {
			if col > 0 {
				got.WriteByte(' ')
			}
			got.WriteByte(byte('0' + value))
		}
		if got.String() != want {
			t.Fatalf("row %d = %q, want %q", row+1, got.String(), want)
		}
	}
}

func TestSolveDetectsMultipleSolutions(t *testing.T) {
	_, count := solve(Board{})
	if count != 2 {
		t.Fatalf("solve() found %d solutions, want capped count 2", count)
	}
}

func TestRunPrintsSolvedBoard(t *testing.T) {
	var output bytes.Buffer
	if err := run(solvablePuzzle, &output); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 9 {
		t.Fatalf("got %d output rows, want 9", len(lines))
	}
	if lines[0] != solvedPuzzle[0] {
		t.Fatalf("first output row = %q, want %q", lines[0], solvedPuzzle[0])
	}
}

func TestRunRejectsInvalidAndNonUniquePuzzles(t *testing.T) {
	var output bytes.Buffer
	if err := run(solvablePuzzle[:8], &output); err == nil {
		t.Fatal("run should reject a puzzle with fewer than nine rows")
	}
	if err := run([]string{".........", ".........", ".........", ".........", ".........", ".........", ".........", ".........", "........."}, &output); err == nil {
		t.Fatal("run should reject a puzzle with multiple solutions")
	}
}
