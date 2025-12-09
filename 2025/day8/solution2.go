package main

import (
	_ "embed"
	"fmt"
	"math"
	"sort"
	"strings"
)

type Coord struct{
	x int
	y int
	z int
}

type Link struct{
	i int 
	j int
}

//go:embed input.txt
var inputDay string

func get_random_key(dic map[int]bool) int{
	for k:=range dic{
		return k;
	}
	return -1
}

func part1(inputDay string, nb_connections int) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var coord_tab []Coord
	var current_coord Coord

	for _, e := range lines{
		fmt.Sscanf(e, "%d,%d,%d", &current_coord.x, &current_coord.y, &current_coord.z)
		coord_tab = append(coord_tab, current_coord)
	}

	distance_map := make(map[Link]float64) 
	var current_link Link 

	for i, jb1:=range coord_tab{
		for j, jb2 := range coord_tab{
			current_link.i = j 
			current_link.j = i
			if i != j && distance_map[current_link] == 0{
				current_link.i = i 
				current_link.j = j 
				distance_map[current_link] = math.Sqrt(math.Pow(float64(jb1.x - jb2.x), 2) + math.Pow(float64(jb1.y - jb2.y), 2) + math.Pow(float64(jb1.z - jb2.z), 2))
			}
		}
	}

	var link_sorted []Link

	for link := range distance_map{
		link_sorted = append(link_sorted, link)
	}

	sort.SliceStable(link_sorted, func(i, j int) bool {
		return distance_map[link_sorted[i]] < distance_map[link_sorted[j]]
	})

	var len_lines = len(lines)
	var graph_list = make([][]int, len_lines)

	var not_visited = make(map[int]bool) 

	for _, e := range link_sorted[:nb_connections]{
		not_visited[e.i] = true
		not_visited[e.j] = true
		graph_list[e.i] = append(graph_list[e.i], e.j)
		graph_list[e.j] = append(graph_list[e.j], e.i)
	}

	var circuits = make([][]int, len_lines)

	var file []int 

	var current_node int

	var current_circuit = 0



	for len(not_visited) != 0{
		file = append(file, get_random_key(not_visited))
		for len(file) != 0{
			current_node = file[0]
			if not_visited[current_node]{
				delete(not_visited, current_node)
				circuits[current_circuit] = append(circuits[current_circuit], current_node)
				file = append(file, graph_list[current_node]...)
			} 
			file = file[1:]
		}

		current_circuit++
	}

	sort.SliceStable(circuits, func(i, j int) bool {
		return len(circuits[i]) > len(circuits[j])
	})

	
	
	var total = 1

	for i := range 3{
		total *= len(circuits[i])
	}
	return total
}

func part2(inputDay string) int{
	return 0
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay, 1000))
}