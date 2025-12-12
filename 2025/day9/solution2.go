package main

import (
	_ "embed"
	"fmt"
	"strings"
	"math"
)

type tile struct{
	line int 
	column int
}

//go:embed input.txt
var inputDay string


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var red_list []tile
	var current_tile tile

	for _, line := range lines{
		fmt.Sscanf(line, "%d,%d", &current_tile.line, &current_tile.column)
		red_list = append(red_list, current_tile)
	}

	var len_rl = len(red_list)
	var max_surface, current_surface int 
	for i := range len_rl{
		for j := i+1; j <len_rl; j++{
			current_surface = (int(math.Abs(float64(red_list[j].line - red_list[i].line)))+1) * (int(math.Abs(float64(red_list[j].column - red_list[i].column)))+1)
			if current_surface > max_surface{
				max_surface = current_surface
			}
		}
	}
	

	return max_surface
}

func part2(inputDay string) int{
	return 0
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}