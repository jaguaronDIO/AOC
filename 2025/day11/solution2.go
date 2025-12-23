package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var inputDay string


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


	return 0
}

func part2(inputDay string) int{
	return 0
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}