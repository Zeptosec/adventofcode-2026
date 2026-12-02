package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Entry struct {
	num   int
	count int
}

func main() {
	f, err := os.Open("cmd/task1/input.txt")
	if err != nil {
		fmt.Println("read error: ", err)
		os.Exit(1)
	}
	defer f.Close()

	numMap := make(map[int]int) // map number to count

	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			fmt.Printf("line %d: invalid number %q: %v\n", lineNum, line, err)
			os.Exit(1)
		}

		numMap[n]++
	}

	if err = scanner.Err(); err != nil {
		fmt.Println("Scan error: ", err)
		os.Exit(1)
	}

	// map to object array for sorting
	entries := make([]Entry, 0, len(numMap))
	for k, v := range numMap {
		entries = append(entries, Entry{num: k, count: v})
	}

	// sort the object array based on counts
	slices.SortFunc(entries, func(a, b Entry) int {
		if c := cmp.Compare(a.count, b.count); c != 0 {
			return c
		}
		return cmp.Compare(a.num, b.num)
	})

	// print the results
	limit := min(3, len(entries))
	result := 1
	for i := range limit {
		entry := entries[i]
		fmt.Printf("Top %d: %d = %d\n", i+1, entry.num, entry.count)
		result *= entry.num
	}
	fmt.Println("Result:", result)
}
