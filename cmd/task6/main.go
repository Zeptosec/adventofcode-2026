package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

type Node struct {
	value    string
	children []*Node
	x int
	y int
}

func (n *Node) Has(other *Node) bool {
	for _, c := range n.children {
		if c.value == other.value {
			return true
		}
	}
	return false
}

func (n *Node) String() string {
	var b strings.Builder
	b.WriteString(n.value)
	if len(n.children) > 0 {
		b.WriteString("-")
		for i, c := range n.children {
			b.WriteString(c.value)
			if i != len(n.children)-1 {
				b.WriteString(",")
			}
		}
	}
	return b.String()
}

func readGrid(name string) (map[string]*Node, error) {
	f, err := os.Open(name)

	if err != nil {
		return nil, fmt.Errorf("Open %v: %w", name, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	nodeMap := make(map[string]*Node)

	get := func(name string) *Node {
		if n, ok := nodeMap[name]; ok {
			return n
		}
		n := &Node{value: name}
		nodeMap[name] = n
		return n
	}

	for scanner.Scan() {
		text := scanner.Text()
		parts := strings.Split(text, "-")

		if len(parts) != 2 {
			return nil, fmt.Errorf("line %q has more than one dash!", text)
		}

		mainNode := get(parts[0])
		for cp := range strings.SplitSeq(parts[1], ",") {
			cpNode := get(cp)

			if !mainNode.Has(cpNode) {
				mainNode.children = append(mainNode.children, cpNode)
			}

			if !cpNode.Has(mainNode) {
				cpNode.children = append(cpNode.children, mainNode)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %v: %w", name, err)
	}

	return nodeMap, nil
}

func printNodes(nodes []*Node) {
	for _, n := range nodes {
		fmt.Println(n)
	}
}

func main() {
	nodeMap, err := readGrid("./cmd/task6/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	var nodes []*Node
	for _, v := range nodeMap {
		nodes = append(nodes, v)
	}

	// op := 1
	// for len(nodes) > 1 {
	// 	// find all nodes which has less than 4 children
	// 	var edgeNodes []*Node
	// 	for _, n := range nodes {
	// 		if len(n.children) < 4 {
	// 			edgeNodes = append(edgeNodes, n)
	// 		}
	// 	}
	// 	fmt.Println("Edge nodes")
	// 	printNodes(edgeNodes)

	// 	// remove the edges
	// 	for _, en := range edgeNodes {
	// 		// remove children
	// 		for _, c := range en.children {
	// 			// remove edge element from each of its children
	// 			c.children = slices.DeleteFunc(c.children, func(ch *Node) bool {
	// 				return ch.value == en.value
	// 			})
	// 		}

	// 		// remove from nodes
	// 		nodes = slices.DeleteFunc(nodes, func(n *Node) bool {
	// 			return n.value == en.value
	// 		})
	// 	}

	// 	fmt.Println("Nodes after operation", op)
	// 	printNodes(nodes)
	// 	op++
	// }

	// // there should be one node?
	// fmt.Println("Left nodes", len(nodes))
	// printNodes(nodes)

	// part 2
	node1, ok := nodeMap["1"]
	if !ok {
		log.Fatal("Node 1 not found!")
	}

	node1.x = 47
	node1.y = 30
}
