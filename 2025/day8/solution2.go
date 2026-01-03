package main

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
	"sort"
	"strings"
)

type junction_box struct{
	x,y,z int
}

type pair struct{
	i, j int
}

func in_circuits(circuits  map[int]map[int]bool, jb int) (int, bool){
	for k, v := range circuits{
		if v[jb]{
			return k, true
		}
	}

	return 0, false
}
//go:embed input.txt
var inputDay string

func part1(input string, nb_times int) int {
	var without_suffix = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(without_suffix, "\n")
	var junction_boxes []junction_box
	var current_jb junction_box
	for _, line := range lines{
		fmt.Sscanf(line, "%d,%d,%d", &current_jb.x, &current_jb.y, &current_jb.z)
		junction_boxes = append(junction_boxes, current_jb)
	}
	var nb_jb = len(junction_boxes)
	var distances = make([][]float64, nb_jb)
	var current_dist float64
	
	for i, jb1 := range junction_boxes{
		for _, jb2 := range junction_boxes{
			current_dist = math.Sqrt(math.Pow(float64(jb2.x-jb1.x), 2)+math.Pow(float64(jb2.y-jb1.y), 2)+math.Pow(float64(jb2.z-jb1.z), 2))
			distances[i] = append(distances[i], current_dist)
		}
	}

	var pair_list []pair

	for i := range nb_jb{
		for j := i+1; j<nb_jb; j++{
			pair_list = append(pair_list, pair{i, j})
		}
	}

	sort.SliceStable(pair_list, func(i, j int) bool {
		return distances[pair_list[i].i][pair_list[i].j] <= distances[pair_list[j].i][pair_list[j].j]
	})
	var circuits = map[int]map[int]bool{}
	var current_int = 1
	var jb1, jb2 int
	var jb1_in, jb2_in bool
	var jb1_pos, jb2_pos int 

	for i := range nb_times{
		jb1 = pair_list[i].i
		jb2 = pair_list[i].j
		jb1_pos, jb1_in = in_circuits(circuits, jb1)
		jb2_pos, jb2_in = in_circuits(circuits, jb2)

		if jb1_in && jb2_in && jb1_pos != jb2_pos{
			maps.Copy(circuits[jb2_pos], circuits[jb1_pos])
			delete(circuits, jb1_pos)
		} else if jb1_in && !jb2_in {
			circuits[jb1_pos][jb2] = true	
		} else if !jb1_in && jb2_in {
			circuits[jb2_pos][jb1] = true	
		} else if !jb1_in && !jb2_in{
			circuits[current_int] = map[int]bool{}
			circuits[current_int][jb1] = true
			circuits[current_int][jb2] = true
			current_int++
		}
	}
	var len_list []int 

	for _, circuit := range circuits{
		len_list = append(len_list, len(circuit))
	}

	sort.SliceStable(len_list, func(i, j int) bool {
		return len_list[i] >= len_list[j]
	})

	return len_list[0]*len_list[1]*len_list[2]
}

func part2(input string) int {
	var without_suffix = strings.TrimSuffix(input, "\n")
	var lines = strings.Split(without_suffix, "\n")
	var junction_boxes []junction_box
	var current_jb junction_box
	for _, line := range lines{
		fmt.Sscanf(line, "%d,%d,%d", &current_jb.x, &current_jb.y, &current_jb.z)
		junction_boxes = append(junction_boxes, current_jb)
	}
	var nb_jb = len(junction_boxes)
	var distances = make([][]float64, nb_jb)
	var current_dist float64
	
	for i, jb1 := range junction_boxes{
		for _, jb2 := range junction_boxes{
			current_dist = math.Sqrt(math.Pow(float64(jb2.x-jb1.x), 2)+math.Pow(float64(jb2.y-jb1.y), 2)+math.Pow(float64(jb2.z-jb1.z), 2))
			distances[i] = append(distances[i], current_dist)
		}
	}

	var pair_list []pair

	for i := range nb_jb{
		for j := i+1; j<nb_jb; j++{
			pair_list = append(pair_list, pair{i, j})
		}
	}

	sort.SliceStable(pair_list, func(i, j int) bool {
		return distances[pair_list[i].i][pair_list[i].j] <= distances[pair_list[j].i][pair_list[j].j]
	})
	var circuits = map[int]map[int]bool{}
	var current_int = 1
	var jb1, jb2 int
	var jb1_in, jb2_in bool
	var jb1_pos, jb2_pos int 
	var i = 0
	var len_pl = len(pair_list)
	var run = true

	for run{
		jb1 = pair_list[i].i
		jb2 = pair_list[i].j
		jb1_pos, jb1_in = in_circuits(circuits, jb1)
		jb2_pos, jb2_in = in_circuits(circuits, jb2)

		if jb1_in && jb2_in && jb1_pos != jb2_pos{
			maps.Copy(circuits[jb2_pos], circuits[jb1_pos])
			delete(circuits, jb1_pos)
		} else if jb1_in && !jb2_in {
			circuits[jb1_pos][jb2] = true	
		} else if !jb1_in && jb2_in {
			circuits[jb2_pos][jb1] = true	
		} else if !jb1_in && !jb2_in{
			circuits[current_int] = map[int]bool{}
			circuits[current_int][jb1] = true
			circuits[current_int][jb2] = true
			current_int++
		}
		if len(circuits)==1{
			for _, v := range circuits{
				if len(v) == nb_jb{
					run = false
				}
			}
		}
		i = (i+1)%len_pl
	}

	return junction_boxes[jb1].x * junction_boxes[jb2].x
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay, 1000))
}