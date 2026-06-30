package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"
)

func main() {
	rows, cols, err := parseSize(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, "usage: unique-matrix [rows cols]")
		os.Exit(1)
	}

	matrix := uniqueMatrix(rows, cols)
	printMatrix(matrix)
}

func parseSize(args []string) (int, int, error) {
	if len(args) == 0 {
		return 5, 5, nil
	}
	if len(args) != 2 {
		return 0, 0, fmt.Errorf("expected either no arguments or two arguments")
	}

	rows, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid rows value: %w", err)
	}

	cols, err := strconv.Atoi(args[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid cols value: %w", err)
	}

	if rows <= 0 || cols <= 0 {
		return 0, 0, fmt.Errorf("rows and cols must be positive")
	}

	return rows, cols, nil
}

func uniqueMatrix(rows int, cols int) [][]int {
	total := rows * cols
	values := make([]int, total)
	for i := range values {
		values[i] = i + 1
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rng.Shuffle(len(values), func(i int, j int) {
		values[i], values[j] = values[j], values[i]
	})

	matrix := make([][]int, rows)
	for row := 0; row < rows; row++ {
		matrix[row] = make([]int, cols)
		copy(matrix[row], values[row*cols:(row+1)*cols])
	}

	return matrix
}

func printMatrix(matrix [][]int) {
	for _, row := range matrix {
		for col, value := range row {
			if col > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%3d", value)
		}
		fmt.Println()
	}
}
