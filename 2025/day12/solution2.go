package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var inputDay string


func part1(inputDay string) int{
	var input = strings.TrimSuffix(inputDay, "\n")
	var lines = strings.Split(input, "\n")
	var line_split []string
	var	presents []string
	var width, length, surface int 

	var total_surf_presents, tmp int 

	var total = 0

	for _, line := range lines[:31]{
		line_split = strings.Split(line, ":")
		fmt.Sscanf(line_split[0], "%dx%d", &width, &length)
		surface = width*length
		presents = strings.Fields(line_split[1])
		total_surf_presents = 0
		for _, present := range presents{
			tmp, _ = strconv.Atoi(present)
			total_surf_presents += 9*tmp
		}
		if total_surf_presents <= surface{
			total++
		}

	}

	return total
}

func part2(inputDay string) int{
	return 0
}

func main(){
	fmt.Println(part2(inputDay))
	fmt.Println(part1(inputDay))
}