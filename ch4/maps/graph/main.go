// simple conceptualization of graph using maps
package main

import "fmt"

func main() {
	var graph = make(map[string]map[string]bool)

	addEdge := func(from, to string) {
		edges := graph[from]

		if edges == nil {
			edges := make(map[string]bool)
			graph[from] = edges
		}

		edges[to] = true
	}

	hasEdge := func(from, to string) bool {
		return graph[from][to]
	}

	addEdge("A", "B")
	fmt.Println(hasEdge("A", "B")) // true
}

