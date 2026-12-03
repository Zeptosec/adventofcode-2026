package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func readTreeGrid(name string) ([][]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}
	defer f.Close()

	var grid [][]byte
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		row := make([]byte, len(scanner.Bytes()))
		copy(row, scanner.Bytes())
		grid = append(grid, row)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}

	return grid, nil
}

func findSquares(grid [][]byte) int {
	squares := 0
	for i := range len(grid) {
		for j := range len(grid[i]) {
			// if its not a tree continue
			if grid[i][j] == '.' {
				continue
			}

			// found a tree find another further down the row
			for k := j + 1; k < len(grid[i]); k++ {
				if grid[i][k] == '.' {
					continue
				}

				// found another tree in the same row
				// now find the distance between trees
				dist := k - j

				// check if there are trees the same distance
				// below the found trees
				// first check if we are not out of bounds of our grid
				newI := i + dist
				if newI >= len(grid) {
					continue
				}

				if grid[newI][j] == '#' && grid[newI][k] == '#' {
					fmt.Printf("Found square (%d, %d), (%d, %d) dist: %d\n", j, i, k, i, dist)
					squares++
				}
			}
		}
	}
	return squares
}

func findRotatedSquares(grid [][]byte) int {
	squares := 0
	for i := range len(grid) {
		for j := range len(grid[i]) {
			if grid[i][j] == '.' {
				continue
			}
			// Found a tree
			// Now we have to search from this corner right and down
			for krow := j + 1; krow < len(grid[i]); krow++ {
				for kcol := i; kcol < len(grid); kcol++ {
					if grid[kcol][krow] == '.' {
						continue
					}

					// Found another tree!
					// Now check the distances
					distX := krow - j
					distY := kcol - i

					// Now use distX to check in y direction
					// and distY to check in x direction
					// We check down so we need to add to I
					newI := i + distX
					if newI >= len(grid) {
						continue
					}
					// We check back so we need to subtract from j
					newJ := j - distY
					if newJ < 0 {
						continue
					}

					if grid[newI][newJ] == '.' {
						continue
					}

					newKRow := krow - distY
					if newKRow < 0 {
						continue
					}

					newKCol := kcol + distX
					if newKCol >= len(grid) {
						continue
					}

					if grid[newKCol][newKRow] == '.' {
						continue
					}
					fmt.Printf("Found square (%d, %d), (%d, %d) x: %d, y: %d\n", j, i, krow, kcol, distX, distY)
					// Rotated square found!
					squares++
				}
			}
		}
	}
	return squares
}

func main() {
	grid, err := readTreeGrid("./cmd/task3/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	// squares := findSquares(grid)
	squares := findRotatedSquares(grid)

	fmt.Println("Total squares:", squares)
}
