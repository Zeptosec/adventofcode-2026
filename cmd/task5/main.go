package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Operation interface {
	Apply(value int) (int, error)
	String() string
}

type Append struct{ value int }

func (a Append) Apply(value int) (int, error) {
	return value*10 + a.value, nil
}
func (a Append) String() string {
	return fmt.Sprintf("[%d]", a.value)
}

type Multiply struct{ value int }

func (m Multiply) Apply(value int) (int, error) {
	return value * m.value, nil
}

func (m Multiply) String() string {
	return fmt.Sprintf("[*%d]", m.value)
}

type Divide struct{ value int }

func (d Divide) Apply(value int) (int, error) {
	return value / d.value, nil
}

func (d Divide) String() string {
	return fmt.Sprintf("[/%d]", d.value)
}

type Replace struct{ from, to byte }

func (r Replace) Apply(value int) (int, error) {
	strValue := []byte(strconv.Itoa(value))
	for i := range strValue {
		if strValue[i] == r.from {
			strValue[i] = r.to
		}
	}
	return strconv.Atoi(string(strValue))
}

func (r Replace) String() string {
	return fmt.Sprintf("[%q->%q]", r.from, r.to)
}

type Octal struct{}

func (Octal) Apply(value int) (int, error) {
	result := strconv.FormatInt(int64(value), 8)
	return strconv.Atoi(result)
}

func (Octal) String() string {
	return "[oct]"
}

type Backspace struct{}

func (Backspace) Apply(value int) (int, error) {
	return value / 10, nil
}

func (Backspace) String() string {
	return "[bksp]"
}

var arrowRegex = regexp.MustCompile(`^(\d)->(\d)$`)

func getOperations(fields []string) ([]Operation, error) {
	var operations []Operation
	for i, f := range fields {
		if f[0] != '[' && f[len(f)-1] != ']' {
			fmt.Printf("Field %q at index %d is not a correct field\n", f, i)
		}

		s := f[1 : len(f)-1]
		fmt.Println("Processing field", f, s)
		if len(s) == 1 {
			value, err := strconv.Atoi(s)
			if err != nil {
				return nil, fmt.Errorf("Incorrect string for append struct %v: %w\n", s, err)
			}
			operations = append(operations, Append{value})
		} else if s[0] == '*' {
			v := s[1:]
			value, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("Incorrect string for multiply struct %v: %w\n", v, err)
			}
			operations = append(operations, Multiply{value})
		} else if s[0] == '/' {
			v := s[1:]
			value, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("Incorrect string for divide struct %v: %w\n", v, err)
			}
			operations = append(operations, Divide{value})
		} else if m := arrowRegex.FindStringSubmatch(s); m != nil {
			operations = append(operations, Replace{from: m[1][0], to: m[2][0]})
		} else if s == "oct" {
			operations = append(operations, Octal{})
		} else if s == "bksp" {
			operations = append(operations, Backspace{})
		} else {
			fmt.Printf("Unknown command %q\n", s)
		}
	}
	return operations, nil
}

func readFields(name string) ([]string, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}

	var ops []string
	for line := range strings.SplitSeq(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		ops = slices.Concat(ops, fields)
	}

	return ops, nil
}

func main() {
	fields, err := readFields("./cmd/task5/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	operations, err := getOperations(fields)
	if err != nil {
		log.Fatal(err)
	}

	var appendOps []Append
	for _, op := range operations {
		if a, ok := op.(Append); ok {
			appendOps = append(appendOps, a)
		}
	}

	resultMap := make(map[int][]Operation)

	// recursive function pick every possible operation variation
	// var recursiveFunc func(value int, ops []Operation, currOps []Operation)
	// recursiveFunc = func(value int, ops []Operation, currOps []Operation) {
	// 	for i := range ops {
	// 		op := ops[i]
	// 		// apply operation
	// 		newVal, err := op.Apply(value)

	// 		if err != nil {
	// 			log.Fatal(err)
	// 		}

	// 		// stop branching further if value already exists
	// 		// if _, ok := resultMap[newVal]; ok {
	// 		// 	continue
	// 		// }

	// 		// store operations that have been applied to get the value
	// 		appliedOps := append(currOps, op)
	// 		resultMap[newVal] = appliedOps

	// 		// if 3 ops have been applied then stop
	// 		if len(appliedOps) >= 3 {
	// 			continue
	// 		} else {
	// 			recursiveFunc(newVal, ops, appliedOps)
	// 		}
	// 	}
	// }

	// part 2 allow 4 digits on the screen
	var recursiveFunc func(value int, ops []Operation, currOps []Operation)
	recursiveFunc = func(value int, ops []Operation, currOps []Operation) {
		for i := range ops {
			op := ops[i]
			// apply operation
			newVal, err := op.Apply(value)

			if err != nil {
				log.Fatal(err)
			}

			if newVal > 9999 {
				continue
			}

			if _, ok := resultMap[newVal]; ok {
				continue
			}

			// store operations that have been applied to get the value
			appliedOps := append(currOps, op)
			resultMap[newVal] = appliedOps

			recursiveFunc(newVal, ops, appliedOps)
		}
	}

	recursiveFunc(0, operations, []Operation{})

	sum := 0
	// keys := make([]int, 0, len(resultMap))
	// for k := range resultMap {
	// 	keys = append(keys, k)
	// }
	// slices.Sort(keys)

	for k := range resultMap {
		sum += k
		// 	fmt.Printf("%d: ", k)
		// 	for _, op := range resultMap[k] {
		// 		fmt.Print(op)
		// 	}
		// 	fmt.Print("\n")
	}
	fmt.Println("Total sum: ", sum)

	// ops := []Operation{operations[0], operations[4], operations[5]}

	// currentValue := 0
	// for i, op := range ops {
	// 	fmt.Printf("%d: Applying operation %+v to %d", i, op, currentValue)
	// 	currentValue, err = op.Apply(currentValue)
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// 	fmt.Printf(" = %d\n", currentValue)
	// }
	// fmt.Printf("Result: %d\n", currentValue)
}
