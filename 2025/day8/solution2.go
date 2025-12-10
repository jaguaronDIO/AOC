package main

import (
	"maps"
	_ "embed"
	"fmt"
	"math"
	"sort"
	"strings"
)

type set map[int]bool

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

func is_in_circuits(circuits map[int]set, i int) (bool, int){
	var is_in = false
	var set_number int
	for k,v := range circuits{
		if v[i]{
			is_in = true
			set_number = k
			break
		}
	}
	return is_in, set_number
}

func union_set(set1, set2 set){
	// set1 into set2
	maps.Copy(set2, set1)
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

	var circuits = make(map[int]set)

	var i_in,j_in bool
	var set_posi, set_posj int

	var current_set = 1


	for _, e := range link_sorted[:nb_connections]{
		i_in, set_posi = is_in_circuits(circuits, e.i)
		j_in, set_posj = is_in_circuits(circuits, e.j)

		if i_in && j_in && set_posi != set_posj{
			union_set(circuits[set_posi], circuits[set_posj])
			delete(circuits, set_posi)
		}else if i_in && !j_in{
			circuits[set_posi][e.j] = true
		} else if !i_in && j_in{
			circuits[set_posj][e.i] = true
		} else if !i_in && !j_in{
			circuits[current_set] = make(set)
			circuits[current_set][e.i] = true
			circuits[current_set][e.j] = true
			current_set++
		}
	}

	var sets_sorted []int

	for k :=range circuits{
		sets_sorted = append(sets_sorted, k)
	}

	sort.SliceStable(sets_sorted, func(i, j int) bool {
		return len(circuits[sets_sorted[i]]) > len(circuits[sets_sorted[j]])
	})
	
	var total = 1

	for i := range 3{
		total *= len(circuits[sets_sorted[i]])
	}
	return total
}

func part2(inputDay string) int{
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

	var visited = make(map[int]int) 

	var circuits = make(map[int]set)

	var i_in bool
	var j_in bool


	var current_set = 1

	var indice = 0

	var len_lines = len(lines)

	var len_links = len(link_sorted)

	var e Link

	var tmp int

	for !(len(circuits[current_set-1]) == len_lines && len(circuits) == 1){
		if indice == len_links{
			indice = 0
		}
		e = link_sorted[indice]
		i_in = false
		j_in = false
		if !(visited[e.i] != 0 && visited[e.i] == visited[e.j]){
			for k, v := range circuits{
				if i_in && j_in{
					break
				}
				if !i_in{
					if v[e.i]{
						i_in = true
						visited[e.i] = k
					}
				} 
				if !j_in{
					if v[e.j]{
						j_in = true
						visited[e.j] = k
					}
				}
			}
			if i_in && j_in{
				if visited[e.i] != visited[e.j]{
					tmp = visited[e.j]
					for k,v := range circuits[visited[e.j]]{
						circuits[visited[e.i]][k] = v
						visited[k] = visited[e.i]
					}
					delete(circuits, tmp)
				}
			}else if i_in && !j_in{
				circuits[visited[e.i]][e.j] = true
				visited[e.j] = visited[e.i]
			}else if !i_in && j_in{
				circuits[visited[e.j]][e.i] = true
				visited[e.i] = visited[e.j]
			} else{
				circuits[current_set]= make(set)
				circuits[current_set][e.i] = true
				circuits[current_set][e.j] = true
				visited[e.i] = current_set
				visited[e.j] = current_set
				current_set++
			}
		}
		indice++
		
	}

	return coord_tab[e.i].x * coord_tab[e.j].x
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay, 1000))
}