package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

func readCodes(name string) ([]string, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}
	defer f.Close()

	var codes []string
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		codes = append(codes, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}

	return codes, nil
}

func uniqueChars(s string) []byte {
	seen := make(map[byte]struct{}, len(s))
	chars := make([]byte, 0, len(s))

	for i := range s {
		char := s[i]
		// ignore question marks
		if char == '?' {
			continue
		}

		_, ok := seen[char]
		if ok {
			continue
		}
		seen[char] = struct{}{}
		chars = append(chars, char)
	}
	return chars
}

var incompatibleTemplateError = errors.New("current template size is incompatible")

func updateTemplate(template []byte, segment string) ([]byte, error) {
	updatedTemplate := slices.Clone(template)
	for i := range min(len(updatedTemplate), len(segment)) {
		if updatedTemplate[i] == segment[i] {
			// ? - ?, v - v, a - a -> same character no need for update
			continue
		}

		// if they are different chars
		// then if template has '?' then update template
		if updatedTemplate[i] == '?' {
			updatedTemplate[i] = segment[i]
			// fmt.Printf("Updated template from %s -> %s at index %d\n", string(template), string(updatedTemplate), i)
			continue
		}

		if segment[i] == '?' {
			// if segment has '?' then do nothing
			continue
		}

		// now letters are different a - b.
		// We need to increase template size
		return nil, fmt.Errorf("%w: checking segment %s with template %s at index %d", incompatibleTemplateError, segment, string(template), i)
	}

	return updatedTemplate, nil
}

func ceilIntDiv(a, b int) int {
	return (a + b - 1) / b
}

func processCode(code string) (string, error) {
	chars := uniqueChars(code)
	size := len(chars)
	// if there are no unique chars
	// like if the whole string is "???"
	// then the code can be anything return r
	if size == 0 {
		return "r", nil
	}

	template := []byte(code[0:size])
	fmt.Println("Using template:", string(template))
	applyTimes := ceilIntDiv(len(code), size)
	for i := 1; i < applyTimes; i++ {
		startIdx := i * size
		endIdx := min((i+1)*size, len(code))

		segment := code[startIdx:endIdx]
		// fmt.Printf("Comparing template %s -> %s segment (%d, %d) i = %d, applyTimes = %d\n", string(template), segment, startIdx, endIdx, i, applyTimes)
		updatedTemplate, err := updateTemplate(template, segment)

		if err != nil {
			if errors.Is(err, incompatibleTemplateError) {
				// template is incompatible
				// we need to increase its size and reset
				size++
				applyTimes = ceilIntDiv(len(code), size)
				i = 0
				template = []byte(code[0:size])
				fmt.Println("Template with size", len(template), "too small")
				fmt.Println("Using template:", string(template))
				continue
			} else {
				return "", err
			}
		}

		template = updatedTemplate
	}

	return string(template), nil
}

func main2() {
	codes, err := readCodes("./cmd/task4/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	var cost int
	for i := range codes {
		code := codes[i]

		fmt.Printf("Running code %s at index %d\n", code, i)
		template, err := processCode(code)

		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("Code:", code, "template:", template)
		cost += len(template)
	}

	fmt.Println("Total cost:", cost)
}

func main() {
	codes, err := readCodes("./cmd/task4/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	code := strings.Join(codes, "")
	template, err := processCode(code)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Code:", code, "template:", template)
	fmt.Println("Total cost:", len(template))
}
