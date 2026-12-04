package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func readGrid(path string) ([][]rune, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var grid [][]rune
	scanner := bufio.NewScanner(file)

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		row := []rune(scanner.Text())
		if len(row) == 0 {
			continue // skip empty lines
		}
		if len(grid) > 0 && len(row) != len(grid[0]) {
			return nil, fmt.Errorf("line %d: got %d characters, expected %d",
				lineNumber, len(row), len(grid[0]))
		}
		grid = append(grid, row)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return grid, nil
}

func part1(grid [][]rune) int {
	n_row := len(grid)
	n_col := len(grid[0])
	acc := 0

	for i := range n_row - 1 {
		for j := range n_col - 1 {
			if string(grid[i][j]) != "#" {
				continue
			}
			for n_j := j + 1; n_j < n_col && n_j-j < n_row-i; n_j++ {
				if string(grid[i][n_j]) == "#" {
					if string(grid[i+n_j-j][j]) == "#" && string(grid[i+n_j-j][n_j]) == "#" {
						acc += 1
					}
				}
			}
		}
	}
	return acc
}

func part2(grid [][]rune) int {

	n_row := len(grid)
	n_col := len(grid[0])

	acc := part1(grid)

	for x1 := range n_row - 1 {
		for y1 := range n_col - 1 {
			if string(grid[x1][y1]) != "#" {
				continue
			}
			for x2 := x1 + 1; x2 < n_row; x2++ {
				for y2 := y1 + 1; y2 < n_col; y2++ {
					if string(grid[x2][y2]) == "#" {
						dr := x2 - x1
						dc := y2 - y1

						if x2+dc < n_row && x1+dc < n_row && y2-dr >= 0 && y1-dr >= 0 {
							if string(grid[x2+dc][y2-dr]) == "#" && string(grid[x1+dc][y1-dr]) == "#" {
								acc++
							}
						}
					}
				}
			}
		}
	}

	return acc

}

func main() {
	grid, err := readGrid("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	if len(grid) == 0 {
		log.Fatal("the file is empty")
	}

	fmt.Println("Part1", part1(grid))
	fmt.Println("Part2", part2(grid))
}
