package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
)

const path = "roygbv"

var ErrFromNotFound = errors.New("from character not found in path")
var ErrToNotFound = errors.New("to character not found in path")
var ErrRearrangeNext = errors.New("fail to find next letter on iteration")

// move only forward
func move(path string, from byte, to byte) (int, error) {
	startIdx := strings.IndexByte(path, from)
	if startIdx == -1 {
		return 0, fmt.Errorf("%w: %q", ErrFromNotFound, from)
	}
	endIdx := strings.IndexByte(path, to)
	if endIdx == -1 {
		return 0, fmt.Errorf("%w: %q", ErrToNotFound, to)
	}

	diff := endIdx - startIdx
	if diff <= 0 {
		// loop around
		diff += len(path)
	}

	// return amount moved
	return diff, nil
}

func rearrangeProgram(path string, program string) (string, error) {
	letterMap := make(map[byte]int, len(path))
	// build map
	for i := range program {
		letterMap[program[i]]++
	}

	startByte := path[0]
	var b strings.Builder

	for i := range len(letterMap) {
		var largestKey byte
		var largestDistance int
		for key := range letterMap {
			diff, err := move(path, startByte, key)
			if err != nil {
				log.Fatal(err)
			}

			if largestDistance < diff {
				largestDistance = diff
				largestKey = key
			}
		}

		if largestDistance == 0 {
			return "", fmt.Errorf("%w: %d", ErrRearrangeNext, i)
		}

		b.WriteString(strings.Repeat(string(largestKey), letterMap[largestKey]))
		delete(letterMap, largestKey)
	}

	return b.String(), nil
}

func main() {
	data, err := os.ReadFile("./cmd/task2/input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "read file:", err)
		os.Exit(1)
	}

	text := strings.TrimSpace(string(data))
	fmt.Println("Path:", path)
	fmt.Println("Program:", text)

	rearrangedProgram, err := rearrangeProgram(path, text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Rearranged", text, "to", rearrangedProgram)

	startByte := path[0]
	traveled := 0

	for i := range rearrangedProgram {
		endByte := rearrangedProgram[i]
		diff, err := move(path, startByte, endByte)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("start %q end %q distance %d\n", startByte, endByte, diff)
		traveled += diff
		startByte = endByte
	}

	fmt.Println("Traveled", traveled)
}
