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

func removeDuplicateValues(intSlice []int) []int {
    keys := make(map[int]bool)
    list := []int{}

    for _, entry := range intSlice {
        if _, value := keys[entry]; !value {
            keys[entry] = true
            list = append(list, entry)
        }
    }
    return list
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

	for _, e := range link_sorted{
		graph_list[e.i] = append(graph_list[e.i], e.j)
		graph_list[e.j] = append(graph_list[e.j], e.i)
	}

	
	
	var total = 1
	return total
}

func part2(inputDay string) int{
	return 0
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay, 1000))
}