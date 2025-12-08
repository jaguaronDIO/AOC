package main

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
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

	var circuits = make([][]int, nb_connections)
	var current_circuit int
	var i_contains, j_contains bool

	for _, e :=range link_sorted[:nb_connections]{
		current_circuit = 0
		i_contains = slices.Contains(circuits[current_circuit], e.i)
		j_contains = slices.Contains(circuits[current_circuit], e.j)
		for !i_contains && !j_contains{
			if len(circuits[current_circuit]) == 0{
				circuits[current_circuit] = append(circuits[current_circuit], e.i)
				circuits[current_circuit] = append(circuits[current_circuit], e.j)
				break
			}
			current_circuit++
			i_contains = slices.Contains(circuits[current_circuit], e.i)
			j_contains = slices.Contains(circuits[current_circuit], e.j)
		}

		if i_contains && j_contains{
			continue
		}else if i_contains{
			circuits[current_circuit] = append(circuits[current_circuit], e.j)
		} else if j_contains{
			circuits[current_circuit] = append(circuits[current_circuit], e.i)
		}
	}

	for i, circuit := range circuits{
		for _, jb := range circuit{
			for j:=i+1; j<nb_connections; j++{
				if slices.Contains(circuits[j], jb){
					circuits[i] = append(circuit, circuits[j]...)
					circuits[i] = removeDuplicateValues(circuits[i])
					circuits[j] = circuits[j][:0]
				}
			}
		}
	}
	
	sort.SliceStable(circuits, func(i, j int) bool {
		return len(circuits[i]) > len(circuits[j])
	})

	var total = 1

	for i := range 3{
		if len(circuits[i]) == 0{
			continue
		} else{
			total *= len(circuits[i])
		}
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