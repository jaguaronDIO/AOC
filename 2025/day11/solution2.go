package main

import (
	_ "embed"
	"fmt"
	"strings"
)

type state struct{
	current_device int 
	dac_visited, fft_visited bool
}

//go:embed input.txt
var inputDay string

func count_paths(device_graph [][]int, current_device int) int{
	if current_device == -1{
		return 1
	}

	var tot = 0
	for _, device := range device_graph[current_device]{
		tot += count_paths(device_graph, device)
	}

	return tot
}

func count_paths_visit(device_graph [][]int, current_device int, dac, fft int, dac_visited, fft_visited bool, mem map[state]int) int{
	if current_device == dac{
		dac_visited = true
	}
	if current_device == fft{
		fft_visited = true
	}
	var current_state = state{current_device: current_device, dac_visited: dac_visited, fft_visited: fft_visited}
	if v,ok := mem[current_state]; ok{
		return v
	}
	if current_device == -1{
		if dac_visited && fft_visited{
			return 1
		}
		return 0
	}

	var tot = 0
	for _, device := range device_graph[current_device]{
		tot += count_paths_visit(device_graph, device, dac, fft, dac_visited, fft_visited, mem)
	}

	mem[current_state] = tot
	return mem[current_state]
}


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var line_split []string
	var device_to_indice = map[string]int{"out":-1}
	var indice_to_device = map[int]string{-1:"out"}
	var len_lines = len(lines)
	for i, line := range lines{
		line_split = strings.Split(line, ":")
		device_to_indice[line_split[0]] = i 
		indice_to_device[i] = line_split[0]
	}

	var device_graph = make([][]int, len_lines)
	var outputs []string
	for i, line := range lines{
		line_split = strings.Split(line, ":")
		outputs = strings.Fields(line_split[1])
		for _, output := range outputs{
			device_graph[i] = append(device_graph[i], device_to_indice[output])
		}
	}


	return count_paths(device_graph, device_to_indice["you"])
}

func part2(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var line_split []string
	var device_to_indice = map[string]int{"out":-1}
	var indice_to_device = map[int]string{-1:"out"}
	var len_lines = len(lines)
	for i, line := range lines{
		line_split = strings.Split(line, ":")
		device_to_indice[line_split[0]] = i 
		indice_to_device[i] = line_split[0]
	}

	var device_graph = make([][]int, len_lines)
	var outputs []string
	for i, line := range lines{
		line_split = strings.Split(line, ":")
		outputs = strings.Fields(line_split[1])
		for _, output := range outputs{
			device_graph[i] = append(device_graph[i], device_to_indice[output])
		}
	}

	var mem = map[state]int{}
	return count_paths_visit(device_graph, device_to_indice["svr"], device_to_indice["dac"], device_to_indice["fft"], false, false, mem)
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}